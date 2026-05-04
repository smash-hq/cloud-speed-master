package service

import (
	"context"
	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"csm-common/enums"

	"github.com/cloud-speed/csm-service-billing/internal/dto"
	"github.com/cloud-speed/csm-service-billing/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 金额相关常量（单位：分）
const (
	// MaxAmount 最大金额限制（1000 万元）
	MaxAmount = 1_000_000_000
	// MinAmount 最小金额限制（1 分）
	MinAmount = 1
	// MaxBalance 最大余额限制（防止 int64 溢出，约 922 亿元）
	MaxBalance = int64(9_223_372_036_854_775_807 / 1000)
)

// validateAmountChange 验证金额变动是否会导致 int64 溢出
// 返回变动后的金额，如果会溢出则返回错误
func validateAmountChange(current, change int64) (int64, error) {
	result := current + change

	// 检查加法溢出：正数相加超过 int64 最大值
	if change > 0 && current > 0 && result < 0 {
		return 0, errorx.InvalidParam("amount overflow: %d + %d exceeds int64 max", current, change)
	}
	// 检查减法下溢：负数相加低于 int64 最小值
	if change < 0 && current < 0 && result > 0 {
		return 0, errorx.InvalidParam("amount underflow: %d + %d exceeds int64 min", current, change)
	}

	return result, nil
}

// ========== 用户 ID 获取和验证辅助函数 ==========

// getUserIDFromCtx 从 context 中获取用户 ID 并进行防御性验证
// 如果获取失败或用户 ID 无效，返回错误
func getUserIDFromCtx(ctx context.Context) (uuid.UUID, error) {
	userIDStr := csm_ctx.GetUserID(ctx)
	if userIDStr == "" {
		return uuid.Nil, errorx.ErrUnauthorized
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, errorx.Wrap(errorx.CodeInvalidParam, "invalid user_id format", err)
	}

	return userID, nil
}

// getOrCreateBalance 查询或创建用户余额（通用辅助函数）
// 在事务中执行，如果用户余额不存在则自动创建
func getOrCreateBalance(tx *gorm.DB, userID uuid.UUID) (*model.UserBalance, error) {
	var balance model.UserBalance
	err := tx.Where("user_id = ?", userID).First(&balance).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			balance = model.UserBalance{
				UserID:  userID,
				Balance: 0,
			}
			if err := tx.Create(&balance).Error; err != nil {
				return nil, errorx.DatabaseError(err)
			}
		} else {
			return nil, errorx.DatabaseError(err)
		}
	}
	return &balance, nil
}

// orderServiceImpl OrderService 接口实现
type orderServiceImpl struct{}

// NewOrderService 创建订单服务实例
func NewOrderService() OrderService {
	return &orderServiceImpl{}
}

// CreateOrder 创建订单
func (s *orderServiceImpl) CreateOrder(ctx context.Context, req *dto.CreateOrderRequest) (*model.UserOrder, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.Int64("amount", req.Amount),
		zap.String("order_type", req.OrderType.String()),
	)

	// 参数校验
	if err := s.validateCreateOrder(req); err != nil {
		logger.Warn("Invalid create order request", zap.Error(err))
		return nil, err
	}

	// 生成订单号
	orderNo := req.ExternalID
	if orderNo == "" {
		orderNo = s.GenerateOrderNo()
	} else {
		// 检查外部订单号是否已存在（幂等性）
		existingOrder, err := s.GetOrderByNo(ctx, orderNo)
		if err == nil && existingOrder != nil {
			logger.Info("Order already exists with external_id", zap.String("order_no", orderNo))
			return existingOrder, nil
		}
	}

	// 设置过期时间
	expiredAt := req.ExpiredAt
	if expiredAt.IsZero() {
		expiredAt = time.Now().Add(30 * time.Minute) // 默认 30 分钟过期
	}

	// 创建订单记录
	order := &model.UserOrder{
		UserID:      userID,
		OrderNo:     orderNo,
		Amount:      req.Amount,
		Status:      enums.OrderStatusPending,
		Description: req.Description,
		OrderType:   req.OrderType,
		ProductType: req.ProductType,
		ProductID:   req.ProductID,
		ExpiredAt:   expiredAt.Unix(),
	}

	if err := global.CSMDB.Create(order).Error; err != nil {
		logger.Error("Failed to create order", zap.Error(err))
		return nil, errorx.Wrap(errorx.CodeInternalError, "failed to create order", err)
	}

	logger.Info("Order created successfully", zap.String("order_no", orderNo))
	return order, nil
}

// PayOrder 支付/完成订单
func (s *orderServiceImpl) PayOrder(ctx context.Context, req *dto.PayOrderRequest) (*model.UserOrder, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.String("order_no", req.OrderNo),
		zap.String("payment_method", string(req.PaymentMethod)),
	)

	// 参数校验
	if req.OrderNo == "" {
		return nil, nil, errorx.ErrInvalidParam
	}

	var paidOrder *model.UserOrder
	var balance *model.UserBalance
	var balanceBefore int64 // 交易前余额
	var balanceAfter int64  // 交易后余额

	// 使用事务保证原子性
	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 1. 查询并验证订单
		order, err := s.queryAndValidateOrderForPayment(tx, req.OrderNo, userID)
		if err != nil {
			return err
		}

		// 2. 处理支付逻辑
		balance, err = getOrCreateBalance(tx, userID)
		if err != nil {
			return err
		}
		balanceBefore = balance.Balance

		balance, err = s.processPayment(tx, userID, order.Amount, req.PaymentMethod, req.TransactionNo, order.OrderType)
		if err != nil {
			return err
		}
		balanceAfter = balance.Balance

		// 3. 更新订单状态
		order.Status = enums.OrderStatusPaid
		now := time.Now().Unix()
		order.PaidAt = &now
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		paidOrder = order

		// 4. 创建交易流水
		transaction := s.buildTransaction(userID, order, req.PaymentMethod, balanceBefore, balanceAfter)
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		logger.Error("Pay order failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Order paid successfully", zap.String("order_no", req.OrderNo))
	return paidOrder, balance, nil
}

// queryAndValidateOrderForPayment 查询并验证订单（用于支付）
func (s *orderServiceImpl) queryAndValidateOrderForPayment(tx *gorm.DB, orderNo string, userID uuid.UUID) (*model.UserOrder, error) {
	var order model.UserOrder
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.NotFound("Order", orderNo)
		}
		return nil, errorx.DatabaseError(err)
	}

	// 检查订单所属用户
	if order.UserID != userID {
		return nil, errorx.ErrPermissionDenied
	}

	// 检查订单状态
	if order.Status != enums.OrderStatusPending {
		return nil, errorx.OrderStatusInvalid(string(order.Status), string(enums.OrderStatusPending))
	}

	// 检查订单是否过期
	if time.Now().Unix() > order.ExpiredAt {
		order.Status = enums.OrderStatusCancelled
		if err := tx.Save(&order).Error; err != nil {
			return nil, errorx.DatabaseError(err)
		}
		return nil, errorx.OrderExpired(orderNo)
	}

	return &order, nil
}

// processPayment 处理支付逻辑（根据支付方式）
func (s *orderServiceImpl) processPayment(tx *gorm.DB, userID uuid.UUID, amount int64, paymentMethod dto.PaymentMethod, transactionNo string, orderType enums.OrderType) (*model.UserBalance, error) {
	switch paymentMethod {
	case dto.PaymentMethodBalance:
		// 余额支付：扣减用户余额
		return s.processBalancePayment(tx, userID, amount)

	case dto.PaymentMethodAlipay, dto.PaymentMethodWechat, dto.PaymentMethodBankTransfer:
		// 第三方支付：需要验证交易号
		if transactionNo == "" {
			return nil, errorx.InvalidParam("transaction_no is required for third-party payment")
		}
		// 如果是充值订单，立即增加余额
		if orderType == enums.OrderTypeRecharge {
			return s.processRecharge(tx, userID, amount)
		}
		// 其他类型订单只记录交易号，实际支付在回调中处理
		return getOrCreateBalance(tx, userID)

	default:
		return nil, errorx.PaymentMethodInvalid(string(paymentMethod))
	}
}

// buildTransaction 构建交易流水对象
func (s *orderServiceImpl) buildTransaction(userID uuid.UUID, order *model.UserOrder, paymentMethod dto.PaymentMethod, balanceBefore, balanceAfter int64) *model.Transaction {
	if order.OrderType == enums.OrderTypeRecharge {
		// 充值订单：收入为正
		return &model.Transaction{
			UserID:        userID,
			Amount:        order.Amount, // 收入为正
			Type:          enums.TransactionTypeRecharge,
			BusinessType:  enums.TransactionBusinessTypeRecharge,
			OrderNo:       order.OrderNo,
			Description:   fmt.Sprintf("Recharge via %s", paymentMethod),
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Status:        1, // 成功
		}
	}
	// 商品/退款订单：支出为负
	return &model.Transaction{
		UserID:        userID,
		Amount:        -order.Amount, // 支出为负
		Type:          enums.TransactionTypeDeduction,
		BusinessType:  enums.TransactionBusinessType(order.ProductType),
		OrderNo:       order.OrderNo,
		Description:   order.Description,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		Status:        1, // 成功
	}
}

// CancelOrder 取消订单
func (s *orderServiceImpl) CancelOrder(ctx context.Context, req *dto.CancelOrderRequest) (*model.UserOrder, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.String("order_no", req.OrderNo),
	)

	var cancelledOrder *model.UserOrder

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询订单（加锁）
		var order model.UserOrder
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", req.OrderNo).First(&order).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("Order", req.OrderNo)
			}
			return errorx.DatabaseError(err)
		}

		// 检查订单所属用户
		if order.UserID != userID {
			return errorx.ErrPermissionDenied
		}

		// 检查订单状态（只有待支付订单可以取消）
		if order.Status != enums.OrderStatusPending {
			return errorx.OrderStatusInvalid(string(order.Status), string(enums.OrderStatusPending))
		}

		// 更新订单状态为已取消
		order.Status = enums.OrderStatusCancelled

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		cancelledOrder = &order
		return nil
	})

	if err != nil {
		logger.Error("Cancel order failed", zap.Error(err))
		return nil, err
	}

	logger.Info("Order cancelled successfully", zap.String("order_no", req.OrderNo))
	return cancelledOrder, nil
}

// RefundOrder 申请退款（用户发起退款申请，状态变为 refunding，等待管理员确认）
func (s *orderServiceImpl) RefundOrder(ctx context.Context, req *dto.RefundOrderRequest) (*model.UserOrder, *model.RefundRecord, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.String("order_no", req.OrderNo),
		zap.Int64("refund_amount", req.RefundAmount),
	)

	var refundingOrder *model.UserOrder
	var refundRecord *model.RefundRecord

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询原订单（加锁）
		var order model.UserOrder
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", req.OrderNo).First(&order).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("Order", req.OrderNo)
			}
			return errorx.DatabaseError(err)
		}

		// 检查订单所属用户
		if order.UserID != userID {
			return errorx.ErrPermissionDenied
		}

		// 检查订单状态（只有已支付订单可以申请退款）
		if order.Status != enums.OrderStatusPaid {
			return errorx.OrderStatusInvalid(string(order.Status), "paid")
		}

		// 检查订单类型（只有订阅订单和云产品订单可以退款）
		if order.OrderType != enums.OrderTypeSubscription && order.OrderType != enums.OrderTypeCloudProduct {
			return errorx.InvalidParam("only subscription and cloud_product orders can be refunded, current order type: %s", order.OrderType)
		}

		// 计算退款金额
		refundAmount := req.RefundAmount
		if refundAmount <= 0 {
			refundAmount = order.Amount // 默认全额退款
		}

		// 检查退款金额是否超过订单总金额
		if refundAmount > order.Amount {
			return errorx.RefundAmountExceeded(refundAmount, order.Amount)
		}

		// 检查该订单是否有待处理的退款申请（status = 0）
		var pendingRefundCount int64
		err = tx.Model(&model.RefundRecord{}).
			Where("order_id = ? AND status = 0", order.ID).
			Count(&pendingRefundCount).Error
		if err != nil {
			return err
		}
		if pendingRefundCount > 0 {
			return errorx.InvalidParam("order already has a pending refund application")
		}

		// 查询该订单的所有成功退款记录，计算已退款总额
		var totalRefunded int64
		err = tx.Model(&model.RefundRecord{}).
			Where("order_id = ? AND status = 1", order.ID).
			Select("COALESCE(SUM(refund_amount), 0)").
			Scan(&totalRefunded).Error
		if err != nil {
			return err
		}

		// 检查剩余可退金额
		remainingRefundable := order.Amount - totalRefunded
		if refundAmount > remainingRefundable {
			return errorx.RefundAmountExceeded(refundAmount, remainingRefundable)
		}

		// 创建退款申请记录（状态为待处理）
		refundRecord = &model.RefundRecord{
			UserID:       userID,
			OrderID:      order.ID,
			OrderNo:      order.OrderNo,
			RefundAmount: refundAmount,
			Description:  req.Description,
			Status:       0, // 待处理
		}

		if err := tx.Create(refundRecord).Error; err != nil {
			return err
		}

		// 更新订单状态为退款中
		order.Status = enums.OrderStatusRefunding

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		refundingOrder = &order

		return nil
	})

	if err != nil {
		logger.Error("Refund order apply failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Refund order applied successfully, waiting for admin confirmation",
		zap.String("order_no", req.OrderNo),
		zap.String("refund_record_id", refundRecord.ID.String()))

	return refundingOrder, refundRecord, nil
}

// ConfirmRefund 确认退款（管理员操作，执行真正的退款）
func (s *orderServiceImpl) ConfirmRefund(ctx context.Context, req *dto.ConfirmRefundRequest) (*model.UserOrder, *model.RefundRecord, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("refund_id", req.RefundID.String()),
	)

	// 参数校验
	if req.RefundID == uuid.Nil {
		return nil, nil, nil, errorx.ErrInvalidParam
	}

	var confirmedOrder *model.UserOrder
	var refundRecord *model.RefundRecord
	var balance *model.UserBalance

	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询退款记录（加锁）
		var record model.RefundRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", req.RefundID).First(&record).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("RefundRecord", req.RefundID.String())
			}
			return errorx.DatabaseError(err)
		}

		// 检查退款记录状态
		if record.Status != 0 {
			return errorx.InvalidParam("refund already processed, status: %d", record.Status)
		}

		// 查询原订单（加锁）
		var order model.UserOrder
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", record.OrderID).First(&order).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("Order", record.OrderNo)
			}
			return errorx.DatabaseError(err)
		}

		// 检查订单状态
		if order.Status != enums.OrderStatusRefunding {
			return errorx.OrderStatusInvalid(string(order.Status), string(enums.OrderStatusRefunding))
		}

		// 查询或创建用户余额
		balance, err = getOrCreateBalance(tx, order.UserID)
		if err != nil {
			return err
		}

		oldBalance := balance.Balance // 记录退款前的余额

		// 退款逻辑：使用统一余额增加函数（先减少信用负债，再退回余额）
		// addFunds 内部已做 Save，无需重复
		addResult, err := addFunds(tx, order.UserID, record.RefundAmount)
		if err != nil {
			return err
		}
		balance = addResult.Balance

		// 更新退款记录状态为已处理
		now := time.Now()
		record.Status = 1 // 已处理
		record.ProcessedAt = &now

		if err := tx.Save(&record).Error; err != nil {
			return err
		}

		refundRecord = &record

		// 检查是否还有待处理的退款记录
		var pendingCount int64
		tx.Model(&model.RefundRecord{}).
			Where("order_id = ? AND status = 0 AND id != ?", order.ID, record.ID).
			Count(&pendingCount)

		// 如果没有待处理的退款记录，更新订单状态
		if pendingCount == 0 {
			order.Status = enums.OrderStatusRefunded
		}

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		confirmedOrder = &order

		// 创建交易流水
		transaction := &model.Transaction{
			UserID:        order.UserID,
			Amount:        record.RefundAmount, // 收入为正（退款退回）
			Type:          enums.TransactionTypeRefund,
			BusinessType:  enums.TransactionBusinessTypeRefund,
			OrderNo:       order.OrderNo,
			Description:   record.Description,
			BalanceBefore: oldBalance,
			BalanceAfter:  balance.Balance,
			Status:        1, // 成功
		}

		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		logger.Info("Refund confirmed, balance increased",
			zap.Int64("balance_before", oldBalance),
			zap.Int64("balance_after", balance.Balance),
			zap.Int64("refund_amount", record.RefundAmount))

		return nil
	})

	if err != nil {
		logger.Error("Confirm refund failed", zap.Error(err))
		return nil, nil, nil, err
	}

	logger.Info("Refund confirmed successfully",
		zap.String("order_no", confirmedOrder.OrderNo),
		zap.Int64("refund_amount", refundRecord.RefundAmount))

	return confirmedOrder, refundRecord, balance, nil
}

// RejectRefund 拒绝退款（管理员操作）
func (s *orderServiceImpl) RejectRefund(ctx context.Context, req *dto.RejectRefundRequest) (*model.RefundRecord, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("refund_id", req.RefundID.String()),
	)

	// 参数校验
	if req.RefundID == uuid.Nil {
		return nil, errorx.ErrInvalidParam
	}

	var refundRecord *model.RefundRecord

	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询退款记录（加锁）
		var record model.RefundRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", req.RefundID).First(&record).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("RefundRecord", req.RefundID.String())
			}
			return errorx.DatabaseError(err)
		}

		// 检查退款记录状态
		if record.Status != 0 {
			return errorx.InvalidParam("refund already processed, status: %d", record.Status)
		}

		// 更新退款记录状态为已拒绝
		now := time.Now()
		record.Status = 2 // 已拒绝
		record.ProcessedAt = &now
		record.Description = fmt.Sprintf("%s [拒绝原因: %s]", record.Description, req.Reason)

		if err := tx.Save(&record).Error; err != nil {
			return err
		}

		refundRecord = &record

		// 检查是否还有待处理的退款记录，如果没有则恢复订单状态
		var pendingCount int64
		tx.Model(&model.RefundRecord{}).
			Where("order_id = ? AND status = 0 AND id != ?", record.OrderID, record.ID).
			Count(&pendingCount)

		if pendingCount == 0 {
			var order model.UserOrder
			if err := tx.Where("id = ?", record.OrderID).First(&order).Error; err == nil {
				if order.Status == enums.OrderStatusRefunding {
					order.Status = enums.OrderStatusPaid
					tx.Save(&order)
				}
			}
		}

		return nil
	})

	if err != nil {
		logger.Error("Reject refund failed", zap.Error(err))
		return nil, err
	}

	logger.Info("Refund rejected", zap.String("refund_id", req.RefundID.String()))

	return refundRecord, nil
}

// ListRefundRecords 查询退款记录列表（管理员操作）
func (s *orderServiceImpl) ListRefundRecords(ctx context.Context, req *dto.ListRefundRecordsRequest) ([]*model.RefundRecord, int64, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	var records []*model.RefundRecord
	var total int64

	query := global.CSMDB.Model(&model.RefundRecord{})

	// 按用户ID筛选（可选）
	if req.UserID != uuid.Nil {
		query = query.Where("user_id = ?", req.UserID)
	}

	// 按状态筛选（可选）
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	// 按时间范围筛选（可选）
	if !req.StartTime.IsZero() {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Count refund records failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&records).Error; err != nil {
		logger.Error("List refund records failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	logger.Info("List refund records successfully",
		zap.Int64("total", total),
		zap.Int("page", req.Page),
		zap.Int("pageSize", req.PageSize))

	return records, total, nil
}

// GetOrderByNo 根据订单号查询订单
func (s *orderServiceImpl) GetOrderByNo(ctx context.Context, orderNo string) (*model.UserOrder, error) {
	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var order model.UserOrder
	err = global.CSMDB.Where("user_id = ? AND order_no = ?", userID, orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetOrderByID 根据订单 ID 查询订单
func (s *orderServiceImpl) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*model.UserOrder, error) {
	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var order model.UserOrder
	err = global.CSMDB.Where("user_id = ? AND id = ?", userID, orderID).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// ListOrders 查询订单列表
func (s *orderServiceImpl) ListOrders(ctx context.Context, status *enums.OrderStatus, orderType *enums.OrderType,
	startTime, endTime *time.Time, page, pageSize int) ([]*model.UserOrder, int64, error) {

	// 从 context 获取用户 ID（防御性编程）
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := global.CSMDB.Where("user_id = ?", userID)

	// 状态筛选
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// 订单类型筛选
	if orderType != nil {
		query = query.Where("order_type = ?", *orderType)
	}

	// 时间范围筛选
	if startTime != nil {
		query = query.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", *endTime)
	}

	// 总数
	var total int64
	if err := query.Model(&model.UserOrder{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var orders []*model.UserOrder
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&orders).Error
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// CheckOrderExpired 检查并处理过期订单
func (s *orderServiceImpl) CheckOrderExpired(ctx context.Context, orderNo string) error {
	var order model.UserOrder
	err := global.CSMDB.Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return err
	}

	// 只有待支付订单才需要检查过期
	if order.Status != enums.OrderStatusPending {
		return nil
	}

	// 检查是否过期
	if time.Now().Unix() <= order.ExpiredAt {
		return nil // 未过期
	}

	// 更新订单状态为已取消
	order.Status = enums.OrderStatusCancelled
	return global.CSMDB.Save(&order).Error
}

// GenerateOrderNo 生成订单号（使用 UUID）
func (s *orderServiceImpl) GenerateOrderNo() string {
	return uuid.New().String()
}

// ========== 内部辅助方法 ==========

// validateCreateOrder 校验创建订单请求
func (s *orderServiceImpl) validateCreateOrder(req *dto.CreateOrderRequest) error {
	if req.Amount < MinAmount {
		return errorx.InvalidParam("amount must be greater than or equal to %d", MinAmount)
	}
	if req.Amount > MaxAmount {
		return errorx.InvalidParam("amount must be less than or equal to %d", MaxAmount)
	}
	// string 类型只需要判断是否为空字符串
	if req.OrderType == "" {
		return errorx.ErrInvalidParam
	}
	return nil
}

// processBalancePayment 处理余额支付（支持余额+信用额度）
func (s *orderServiceImpl) processBalancePayment(tx *gorm.DB, userID uuid.UUID, amount int64) (*model.UserBalance, error) {
	// 使用统一扣费函数：优先扣除余额，余额不足扣除信用额度
	deductResult, err := deductFunds(tx, userID, amount)
	if err != nil {
		return nil, err
	}

	return deductResult.Balance, nil
}

// processRecharge 处理充值（先填补信用额度，再充入余额）
func (s *orderServiceImpl) processRecharge(tx *gorm.DB, userID uuid.UUID, amount int64) (*model.UserBalance, error) {
	// 使用统一余额增加函数
	addResult, err := addFunds(tx, userID, amount)
	if err != nil {
		return nil, err
	}

	// 创建充值记录
	now := time.Now()
	recharge := &model.RechargeRecord{
		UserID:      userID,
		Amount:      amount,
		Channel:     "order",
		Status:      1, // 成功
		ProcessedAt: &now,
	}

	if err := tx.Create(recharge).Error; err != nil {
		return nil, err
	}

	return addResult.Balance, nil
}

// ========== BalanceService 实现 ==========

type balanceServiceImpl struct{}

// NewBalanceService 创建余额服务实例
func NewBalanceService() BalanceService {
	return &balanceServiceImpl{}
}

// GetBalance 查询用户余额
func (s *balanceServiceImpl) GetBalance(ctx context.Context, userID uuid.UUID) (*model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
	)

	var balance model.UserBalance
	err := global.CSMDB.Where("user_id = ?", userID).First(&balance).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 返回零余额
			return &model.UserBalance{
				UserID:        userID,
				Balance:       0,
				FrozenBalance: 0,
				Currency:      "CNY",
			}, nil
		}
		logger.Error("Failed to get balance", zap.Error(err))
		return nil, err
	}

	return &balance, nil
}

// InitUserBalance 初始化用户余额账户（用户注册时调用）
func (s *balanceServiceImpl) InitUserBalance(ctx context.Context, userID uuid.UUID, creditLimit, alertThreshold int64) (*model.UserBalance, error) {
	logger := log.GetLogger().With(
		zap.String("user_id", userID.String()),
		zap.Int64("credit_limit", creditLimit),
		zap.Int64("alert_threshold", alertThreshold),
	)

	// 检查是否已存在
	var existing model.UserBalance
	err := global.CSMDB.Where("user_id = ?", userID).First(&existing).Error
	if err == nil {
		logger.Warn("User balance already exists, returning existing")
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Error("Failed to check existing balance", zap.Error(err))
		return nil, err
	}

	// 创建新的余额记录
	balance := &model.UserBalance{
		UserID:         userID,
		Balance:        0,
		FrozenBalance:  0,
		CreditLimit:    creditLimit,
		ConsumedCredit: 0,
		AlertThreshold: alertThreshold,
		AccountStatus:  enums.BillingAccountStatusNormal,
		Currency:       "CNY",
	}

	if err := global.CSMDB.Create(balance).Error; err != nil {
		logger.Error("Failed to create user balance", zap.Error(err))
		return nil, err
	}

	logger.Info("User balance initialized successfully")
	return balance, nil
}

// calculateBillingAccountStatus 计算账户状态
// 根据可用资金和信用额度情况判断账户状态：
// - 欠费停机：可用资金 <= 0（余额 + 剩余信用额度 <= 0）
// - 信用警告：可用资金 > 0 但 <= 警戒线，或者信用额度已消耗超过 80%
// - 正常：其他情况
// 注意：不使用余额告警（BillingAccountStatusBalanceWarning）
func calculateBillingAccountStatus(balance *model.UserBalance) enums.BillingAccountStatus {
	// 计算可用资金
	availableFunds := balance.AvailableFunds()

	// 1. 欠费停机：可用资金 <= 0
	if availableFunds <= 0 {
		return enums.BillingAccountStatusOverdueSuspended
	}

	// 2. 信用警告：可用资金 <= 警戒线
	// 警戒线通常为负值，表示允许的最低可用资金
	if availableFunds <= balance.AlertThreshold {
		return enums.BillingAccountStatusCreditWarning
	}

	// 4. 正常状态
	return enums.BillingAccountStatusNormal
}

// GetBalanceDetail 查询余额详情（优化版：单次聚合查询）
func (s *balanceServiceImpl) GetBalanceDetail(ctx context.Context, userID uuid.UUID) (*dto.BalanceDetail, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
	)

	detail := &dto.BalanceDetail{}

	// 计算时间范围
	now := time.Now()
	todayStart := now.Truncate(24 * time.Hour)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// 单次聚合查询替代原来的 4 次查询
	err := global.CSMDB.Model(&model.Transaction{}).
		Where("user_id = ? AND status = 1", userID).
		Select(`
			COALESCE(SUM(CASE WHEN type = ? THEN amount ELSE 0 END), 0) AS total_recharge,
			COALESCE(SUM(CASE WHEN type = ? AND amount < 0 THEN ABS(amount) ELSE 0 END), 0) AS total_consumption,
			COALESCE(SUM(CASE WHEN type = ? AND amount < 0 AND created_at >= ? THEN ABS(amount) ELSE 0 END), 0) AS today_consumption,
			COALESCE(SUM(CASE WHEN type = ? AND amount < 0 AND created_at >= ? THEN ABS(amount) ELSE 0 END), 0) AS month_consumption
		`,
			enums.TransactionTypeRecharge,
			enums.TransactionTypeDeduction,
			enums.TransactionTypeDeduction, todayStart,
			enums.TransactionTypeDeduction, monthStart,
		).Scan(detail).Error

	if err != nil {
		logger.Error("Failed to query balance detail", zap.Error(err))
		return nil, err
	}

	return detail, nil
}

// ========== BalanceService 管理员方法实现 ==========

// AdminGetUserBalance 管理员查看任意用户余额
func (s *balanceServiceImpl) AdminGetUserBalance(ctx context.Context, req *dto.AdminGetUserBalanceRequest) (*model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("target_user_id", req.UserID.String()),
	)

	if req.UserID == uuid.Nil {
		logger.Warn("Invalid user_id in admin request")
		return nil, errorx.ErrInvalidParam
	}

	var balance model.UserBalance
	err := global.CSMDB.Where("user_id = ?", req.UserID).First(&balance).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 返回零余额
			return &model.UserBalance{
				UserID:        req.UserID,
				Balance:       0,
				FrozenBalance: 0,
				Currency:      "CNY",
			}, nil
		}
		logger.Error("Failed to get user balance", zap.Error(err))
		return nil, err
	}

	return &balance, nil
}

// AdminListBalance 管理员查看所有用户余额列表
func (s *balanceServiceImpl) AdminListBalance(ctx context.Context, req *dto.AdminListBalanceRequest) ([]*dto.UserBalanceInfo, int64, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	// 分页参数校验
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大分页
	}

	query := global.CSMDB.Model(&model.UserBalance{})

	// 按用户ID列表筛选（可选）
	if len(req.UserIDs) > 0 {
		userIDList := make([]uuid.UUID, 0, len(req.UserIDs))
		for _, uid := range req.UserIDs {
			userID, err := uuid.Parse(uid)
			if err != nil {
				logger.Warn("Invalid user ID format, skipping", zap.String("user_id", uid))
				continue
			}
			userIDList = append(userIDList, userID)
		}
		if len(userIDList) > 0 {
			query = query.Where("user_id IN ?", userIDList)
		}
	}

	// 筛选余额不足的用户（余额 <= 0）
	if req.InsufficientBalance {
		query = query.Where("balance <= 0")
	}

	// 总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Failed to count user balances", zap.Error(err))
		return nil, 0, err
	}

	offset := (page - 1) * pageSize

	var balances []*model.UserBalance
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&balances).Error
	if err != nil {
		logger.Error("Failed to query user balances", zap.Error(err))
		return nil, 0, err
	}

	// 转换为 UserBalanceInfo 格式
	result := make([]*dto.UserBalanceInfo, 0, len(balances))
	for _, b := range balances {
		result = append(result, &dto.UserBalanceInfo{
			UserID:         b.UserID,
			Balance:        b.Balance,
			FrozenBalance:  b.FrozenBalance,
			Currency:       b.Currency,
			CreditLimit:    b.CreditLimit,
			ConsumedCredit: b.ConsumedCredit,
			AlertThreshold: b.AlertThreshold,
			AvailableFunds: b.AvailableFunds(),
			AccountStatus:  int32(b.AccountStatus),
			CreatedAt:      b.CreatedAt.Unix(),
			UpdatedAt:      b.UpdatedAt.Unix(),
		})
	}

	return result, total, nil
}

// GetCreditInsufficientUsers 获取信用额度不足的用户列表
// 判断条件：credit_limit - consumed_credit < alert_threshold（可用信用额度小于用户个人的警戒线阈值）
func (s *balanceServiceImpl) GetCreditInsufficientUsers(ctx context.Context, page, pageSize int32) ([]*dto.CreditInsufficientUser, int64, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	// 分页参数校验
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 100 // 默认每页 100 条
	}
	if pageSize > 500 {
		pageSize = 500 // 限制最大每页数量
	}

	// 查询条件：available_credit = credit_limit - consumed_credit < alert_threshold
	// 即：credit_limit - consumed_credit < alert_threshold
	query := global.CSMDB.Model(&model.UserBalance{}).
		Where("credit_limit - consumed_credit < alert_threshold")

	// 统计总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Failed to count credit insufficient users", zap.Error(err))
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	var balances []*model.UserBalance
	err := query.
		Order("credit_limit - consumed_credit ASC"). // 按可用信用额度从少到多排序
		Offset(int(offset)).
		Limit(int(pageSize)).
		Find(&balances).Error

	if err != nil {
		logger.Error("Failed to query credit insufficient users", zap.Error(err))
		return nil, 0, err
	}

	// 转换为简化版结构
	result := make([]*dto.CreditInsufficientUser, 0, len(balances))
	for _, b := range balances {
		result = append(result, &dto.CreditInsufficientUser{
			UserID:         b.UserID,
			Balance:        b.Balance,
			AvailableFunds: b.AvailableFunds(),
			CreditLimit:    b.CreditLimit,
			ConsumedCredit: b.ConsumedCredit,
			AccountStatus:  int32(b.AccountStatus),
		})
	}

	logger.Info("Found credit insufficient users",
		zap.Int64("total", total),
		zap.Int("page", int(page)),
		zap.Int("pageSize", int(pageSize)),
		zap.Int("count", len(result)))

	return result, total, nil
}

// AdminAddBalance 管理员给用户加余额（系统充值，先填补信用额度，再充入余额）
func (s *balanceServiceImpl) AdminAddBalance(ctx context.Context, req *dto.AdminAddBalanceRequest) (*model.UserOrder, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("target_user_id", req.UserID.String()),
		zap.Int64("amount", req.Amount),
	)

	// 参数校验
	if req.UserID == uuid.Nil {
		logger.Warn("Invalid user_id in admin request")
		return nil, nil, errorx.ErrInvalidParam
	}
	if req.Amount < MinAmount {
		return nil, nil, errorx.InvalidParam("amount must be greater than or equal to %d", MinAmount)
	}
	if req.Amount > MaxAmount {
		return nil, nil, errorx.InvalidParam("amount must be less than or equal to %d", MaxAmount)
	}

	var order *model.UserOrder
	var balance *model.UserBalance
	var balanceBefore int64
	var balanceAfter int64
	var creditBefore int64
	var creditAfter int64
	var creditRestored int64

	// 使用事务保证原子性
	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询余额获取变更前的值
		balanceObj, err := getOrCreateBalance(tx, req.UserID)
		if err != nil {
			return err
		}
		balanceBefore = balanceObj.Balance
		creditBefore = balanceObj.ConsumedCredit

		// 使用统一余额增加函数
		addResult, err := addFunds(tx, req.UserID, req.Amount)
		if err != nil {
			return err
		}
		balanceAfter = addResult.Balance.Balance
		creditAfter = addResult.Balance.ConsumedCredit
		creditRestored = addResult.CreditRestored
		balance = addResult.Balance

		// 创建系统充值订单
		orderNo := req.ExternalID
		if orderNo == "" {
			orderNo = generateOrderNo()
		}

		now := time.Now()
		system := enums.OrderTypeRechargeSystem
		order = &model.UserOrder{
			UserID:      req.UserID,
			OrderNo:     orderNo,
			Amount:      req.Amount,
			Status:      enums.OrderStatusPaid,
			Description: req.Description,
			OrderType:   system,
			PaidAt:      new(now.Unix()),
		}

		if err := tx.Create(order).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水
		transaction := &model.Transaction{
			UserID:        req.UserID,
			Amount:        req.Amount, // 收入为正
			Type:          enums.TransactionTypeRecharge,
			BusinessType:  enums.TransactionBusinessTypeAdminRecharge,
			OrderNo:       orderNo,
			Description:   req.Description,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Status:        1, // 成功
		}

		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建充值记录
		recharge := &model.RechargeRecord{
			UserID:      req.UserID,
			Amount:      req.Amount,
			Channel:     "admin_system",
			Status:      1, // 成功
			ProcessedAt: &now,
		}

		if err := tx.Create(recharge).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Admin add balance failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Admin add balance success",
		zap.String("order_no", order.OrderNo),
		zap.Int64("balance_before", balanceBefore),
		zap.Int64("balance_after", balanceAfter),
		zap.Int64("credit_before", creditBefore),
		zap.Int64("credit_after", creditAfter),
		zap.Int64("credit_restored", creditRestored))

	return order, balance, nil
}

// AdminDeductBalance 管理员扣款（系统扣费）
func (s *balanceServiceImpl) AdminDeductBalance(ctx context.Context, req *dto.AdminDeductBalanceRequest) (*model.UserOrder, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("target_user_id", req.UserID.String()),
		zap.Int64("amount", req.Amount),
	)

	// 参数校验
	if req.UserID == uuid.Nil {
		logger.Warn("Invalid user_id in admin request")
		return nil, nil, errorx.ErrInvalidParam
	}
	if req.Amount < MinAmount {
		return nil, nil, errorx.InvalidParam("amount must be greater than or equal to %d", MinAmount)
	}
	if req.Amount > MaxAmount {
		return nil, nil, errorx.InvalidParam("amount must be less than or equal to %d", MaxAmount)
	}

	var order *model.UserOrder
	var balance *model.UserBalance
	var balanceBefore int64
	var balanceAfter int64
	var creditBefore int64
	var creditAfter int64

	// 使用事务保证原子性
	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询或创建用户余额
		balanceObj, err := getOrCreateBalance(tx, req.UserID)
		if err != nil {
			return err
		}
		balanceBefore = balanceObj.Balance
		creditBefore = balanceObj.ConsumedCredit

		// 使用统一扣费函数：优先扣除余额，余额不足扣除信用额度
		deductResult, err := deductFunds(tx, req.UserID, req.Amount)
		if err != nil {
			return err
		}
		balanceAfter = deductResult.Balance.Balance
		creditAfter = deductResult.Balance.ConsumedCredit
		balance = deductResult.Balance

		// 创建系统扣款订单
		orderNo := req.OrderNo
		if orderNo == "" {
			orderNo = generateOrderNo()
		}

		now := time.Now()
		order = &model.UserOrder{
			UserID:      req.UserID,
			OrderNo:     orderNo,
			Amount:      req.Amount,
			Status:      enums.OrderStatusPaid,
			Description: req.Description,
			OrderType:   enums.OrderTypeDeductionSystem,
			PaidAt:      new(now.Unix()),
		}

		if err := tx.Create(order).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水
		transaction := &model.Transaction{
			UserID:        req.UserID,
			Amount:        -req.Amount, // 支出为负
			Type:          enums.TransactionTypeDeduction,
			BusinessType:  enums.TransactionBusinessTypeAdminDeduct,
			OrderNo:       orderNo,
			Description:   req.Description,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Status:        1, // 成功
		}

		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建扣款记录
		deduction := &model.DeductionRecord{
			UserID:       req.UserID,
			Amount:       req.Amount,
			BusinessType: enums.TransactionBusinessTypeAdminDeduct,
			OrderNo:      orderNo,
			Description:  req.Description,
			Status:       1, // 成功
			FinishedAt:   &now,
		}

		if err := tx.Create(deduction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Admin deduct balance failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Admin deduct balance success",
		zap.String("order_no", order.OrderNo),
		zap.Int64("balance_before", balanceBefore),
		zap.Int64("balance_after", balanceAfter),
		zap.Int64("credit_before", creditBefore),
		zap.Int64("credit_after", creditAfter))

	return order, balance, nil
}

// AdminUpdateCreditConfig 管理员调整用户信用额度和告警阈值
func (s *balanceServiceImpl) AdminUpdateCreditConfig(ctx context.Context, req *dto.AdminUpdateCreditConfigRequest) (*model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("target_user_id", req.UserID.String()),
		zap.Int64("credit_limit", req.CreditLimit),
		zap.Int64("alert_threshold", req.AlertThreshold),
	)

	// 参数校验
	if req.UserID == uuid.Nil {
		logger.Warn("Invalid user_id in admin request")
		return nil, errorx.ErrInvalidParam
	}
	if req.CreditLimit == 0 && req.AlertThreshold == 0 {
		return nil, errorx.InvalidParam("credit_limit or alert_threshold must be provided")
	}
	if req.CreditLimit < 0 {
		return nil, errorx.InvalidParam("credit_limit must be greater than or equal to 0")
	}

	var balance *model.UserBalance

	// 使用事务保证原子性
	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询用户余额
		balanceObj, err := getOrCreateBalance(tx, req.UserID)
		if err != nil {
			return err
		}

		// 更新信用额度（如果提供）
		if req.CreditLimit > 0 {
			balanceObj.CreditLimit = req.CreditLimit
		}

		// 更新告警阈值（如果提供）
		if req.AlertThreshold != 0 {
			balanceObj.AlertThreshold = req.AlertThreshold
		}

		if err := tx.Save(balanceObj).Error; err != nil {
			return errorx.DatabaseError(err)
		}
		balance = balanceObj

		return nil
	})

	if err != nil {
		logger.Error("Admin update credit config failed", zap.Error(err))
		return nil, err
	}

	logger.Info("Admin update credit config success",
		zap.Int64("credit_limit", balance.CreditLimit),
		zap.Int64("alert_threshold", balance.AlertThreshold))

	return balance, nil
}

// 扣费结果
type DeductResult struct {
	Balance         *model.UserBalance // 扣费后的余额
	BalanceDeducted int64              // 从余额扣除的金额
	CreditDeducted  int64              // 从信用额度扣除的金额
}

// deductFunds 统一扣费函数：优先扣除余额，余额不足扣除信用额度（允许超额，可用额度可变为负数）
// 返回扣费结果和错误
func deductFunds(tx *gorm.DB, userID uuid.UUID, amount int64) (*DeductResult, error) {
	// 查询或创建用户余额
	balance, err := getOrCreateBalance(tx, userID)
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result := &DeductResult{
		Balance:         balance,
		BalanceDeducted: 0,
		CreditDeducted:  0,
	}

	remaining := amount

	// 1. 先扣除余额
	if balance.Balance > 0 {
		balanceDeduct := balance.Balance
		if balanceDeduct > remaining {
			balanceDeduct = remaining
		}

		newBalance, err := validateAmountChange(balance.Balance, -balanceDeduct)
		if err != nil {
			return nil, errorx.Wrap(errorx.CodeInvalidParam, "deduction amount overflow", err)
		}
		balance.Balance = newBalance
		remaining -= balanceDeduct
		result.BalanceDeducted = balanceDeduct
	}

	// 2. 余额不足，扣除信用额度（允许超额，可用额度可变为负数）
	if remaining > 0 {
		newConsumedCredit, err := validateAmountChange(balance.ConsumedCredit, remaining)
		if err != nil {
			return nil, errorx.Wrap(errorx.CodeInvalidParam, "credit deduction overflow", err)
		}
		balance.ConsumedCredit = newConsumedCredit
		result.CreditDeducted = remaining
	}

	// 更新账户状态：扣费后根据余额和信用额度判断
	balance.AccountStatus = calculateBillingAccountStatus(balance)

	// 保存余额变更
	if err := tx.Save(balance).Error; err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result.Balance = balance
	return result, nil
}

// AddResult 余额增加结果
type AddResult struct {
	Balance        *model.UserBalance // 更新后的余额
	CreditRestored int64              // 填补的信用额度
	BalanceAdded   int64              // 充入的余额
}

// addFunds 统一余额增加函数：先填补已消耗的信用额度，剩余充入余额
// 返回增加结果和错误
func addFunds(tx *gorm.DB, userID uuid.UUID, amount int64) (*AddResult, error) {
	// 查询或创建用户余额
	balance, err := getOrCreateBalance(tx, userID)
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result := &AddResult{
		Balance:        balance,
		CreditRestored: 0,
		BalanceAdded:   0,
	}

	remaining := amount

	// 1. 先填补已消耗的信用额度
	if balance.ConsumedCredit > 0 {
		creditRestore := balance.ConsumedCredit
		if creditRestore > remaining {
			creditRestore = remaining
		}
		balance.ConsumedCredit -= creditRestore
		remaining -= creditRestore
		result.CreditRestored = creditRestore
	}

	// 2. 剩余金额充入余额
	if remaining > 0 {
		newBalance, err := validateAmountChange(balance.Balance, remaining)
		if err != nil {
			return nil, errorx.Wrap(errorx.CodeInvalidParam, "add funds amount overflow", err)
		}
		balance.Balance = newBalance
		result.BalanceAdded = remaining
	}

	// 更新账户状态：充值后根据余额和信用额度判断
	balance.AccountStatus = calculateBillingAccountStatus(balance)

	// 保存余额变更
	if err := tx.Save(balance).Error; err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result.Balance = balance
	return result, nil
}

// generateOrderNo 生成订单号（内部辅助函数）
func generateOrderNo() string {
	return uuid.New().String()
}

// ========== DeductionService 实现 ==========

type deductionServiceImpl struct{}

// NewDeductionService 创建扣款服务实例
func NewDeductionService() DeductionService {
	return &deductionServiceImpl{}
}

// CreateDeduction 创建扣款记录并扣费
func (s *deductionServiceImpl) CreateDeduction(ctx context.Context, req *dto.CreateDeductionRequest) (*model.DeductionRecord, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.Int64("amount", req.Amount),
		zap.String("business_type", string(req.BusinessType)),
	)

	// 参数校验
	if err := s.validateDeduction(req); err != nil {
		logger.Warn("Invalid deduction request", zap.Error(err))
		return nil, nil, err
	}

	var deduction *model.DeductionRecord
	var balance *model.UserBalance
	var balanceBefore int64
	var balanceAfter int64
	var creditBefore int64
	var creditAfter int64

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询或创建用户余额
		balanceObj, err := getOrCreateBalance(tx, userID)
		if err != nil {
			return err
		}
		balanceBefore = balanceObj.Balance
		creditBefore = balanceObj.ConsumedCredit

		// 使用统一扣费函数：优先扣除余额，余额不足扣除信用额度
		deductResult, err := deductFunds(tx, userID, req.Amount)
		if err != nil {
			return err
		}
		balance = deductResult.Balance
		balanceAfter = balance.Balance
		creditAfter = balance.ConsumedCredit

		// 创建扣款记录
		deduction = &model.DeductionRecord{
			UserID:       userID,
			Amount:       req.Amount,
			BusinessType: req.BusinessType,
			ResourceID:   req.ResourceID,
			OrderNo:      req.OrderNo,
			Description:  req.Description,
			Status:       1, // 成功
			FinishedAt:   new(time.Now()),
		}
		if err := tx.Create(deduction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水
		transaction := &model.Transaction{
			UserID:        userID,
			Amount:        -req.Amount, // 支出为负
			Type:          enums.TransactionTypeDeduction,
			BusinessType:  req.BusinessType,
			OrderNo:       req.OrderNo,
			Description:   req.Description,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Status:        1, // 成功
		}
		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Create deduction failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Deduction created successfully",
		zap.String("deduction_id", deduction.ID.String()),
		zap.Int64("balance_deducted", balanceBefore-balanceAfter),
		zap.Int64("credit_deducted", creditAfter-creditBefore))
	return deduction, balance, nil
}

// GetDeductionByID 根据 ID 查询扣款记录
func (s *deductionServiceImpl) GetDeductionByID(ctx context.Context, deductionID uuid.UUID) (*model.DeductionRecord, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	var deduction model.DeductionRecord
	err = global.CSMDB.Where("id = ? AND user_id = ?", deductionID, userID).First(&deduction).Error
	if err != nil {
		return nil, err
	}
	return &deduction, nil
}

// ListDeductions 查询扣款记录列表
func (s *deductionServiceImpl) ListDeductions(ctx context.Context, businessType string, status *int32,
	startTime, endTime *time.Time, page, pageSize int) ([]*model.DeductionRecord, int64, error) {

	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := global.CSMDB.Where("user_id = ?", userID)

	// 业务类型筛选
	if businessType != "" {
		query = query.Where("business_type = ?", businessType)
	}

	// 状态筛选
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// 时间范围筛选
	if startTime != nil {
		query = query.Where("created_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", *endTime)
	}

	// 总数
	var total int64
	if err := query.Model(&model.DeductionRecord{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大分页
	}

	var deductions []*model.DeductionRecord
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&deductions).Error
	if err != nil {
		return nil, 0, err
	}

	return deductions, total, nil
}

// validateDeduction 校验扣款请求
func (s *deductionServiceImpl) validateDeduction(req *dto.CreateDeductionRequest) error {
	if req.Amount < MinAmount {
		return errorx.InvalidParam("amount must be greater than or equal to %d", MinAmount)
	}
	if req.Amount > MaxAmount {
		return errorx.InvalidParam("amount must be less than or equal to %d", MaxAmount)
	}
	if req.BusinessType == enums.TransactionBusinessType(0) || req.BusinessType == "" {
		return errorx.InvalidParam("business_type is required")
	}
	return nil
}

// ========== TransactionService 实现 ==========

type transactionServiceImpl struct{}

// NewTransactionService 创建交易流水服务实例
func NewTransactionService() TransactionService {
	return &transactionServiceImpl{}
}

// ListTransactions 查询交易流水列表
func (s *transactionServiceImpl) ListTransactions(ctx context.Context, req *dto.ListTransactionsRequest) ([]*model.Transaction, int64, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, 0, err
	}

	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
	)

	query := global.CSMDB.Where("user_id = ?", userID)

	// 交易类型筛选
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	// 状态筛选
	if req.Status != 0 {
		query = query.Where("status = ?", req.Status)
	}

	// 时间范围筛选
	if !req.StartTime.IsZero() {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 总数
	var total int64
	if err := query.Model(&model.Transaction{}).Count(&total).Error; err != nil {
		logger.Error("Failed to count transactions", zap.Error(err))
		return nil, 0, err
	}

	// 分页参数校验
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大分页
	}

	offset := (page - 1) * pageSize

	var transactions []*model.Transaction
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&transactions).Error
	if err != nil {
		logger.Error("Failed to query transactions", zap.Error(err))
		return nil, 0, err
	}

	return transactions, total, nil
}

// ========== TransactionService 管理员方法实现 ==========

// AdminListTransactions 管理员查看交易流水（支持按用户筛选）
func (s *transactionServiceImpl) AdminListTransactions(ctx context.Context, req *dto.AdminListTransactionsRequest) ([]*model.Transaction, int64, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	query := global.CSMDB

	// 用户 ID 筛选（可选）
	if req.UserID != uuid.Nil {
		query = query.Where("user_id = ?", req.UserID)
	}

	// 交易类型筛选
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	// 状态筛选
	if req.Status != 0 {
		query = query.Where("status = ?", req.Status)
	}

	// 时间范围筛选
	if !req.StartTime.IsZero() {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 总数
	var total int64
	if err := query.Model(&model.Transaction{}).Count(&total).Error; err != nil {
		logger.Error("Failed to count transactions", zap.Error(err))
		return nil, 0, err
	}

	// 分页参数校验
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大分页
	}

	offset := (page - 1) * pageSize

	var transactions []*model.Transaction
	err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&transactions).Error
	if err != nil {
		logger.Error("Failed to query transactions", zap.Error(err))
		return nil, 0, err
	}

	return transactions, total, nil
}

// ========== RevenueService 实现 ==========

const (
	revenuePeriodWeek      = "week"
	revenuePeriodMonth     = "month"
	successfulRechargeCode = int32(1)
	adminRechargeChannel   = "admin_system"
	revenueTimeExpr        = "COALESCE(processed_at, created_at)"
)

type revenueServiceImpl struct{}

type revenuePeriodOverPeriodRow struct {
	CurrentRevenue  int64 `gorm:"column:current_revenue"`
	PreviousRevenue int64 `gorm:"column:previous_revenue"`
}

type revenueYearOverYearRow struct {
	CurrentRevenue  int64 `gorm:"column:current_revenue"`
	LastYearRevenue int64 `gorm:"column:last_year_revenue"`
}

type revenueTrendRow struct {
	Day     string `gorm:"column:day"`
	Revenue int64  `gorm:"column:revenue"`
}

// NewRevenueService 创建平台收入统计服务实例
func NewRevenueService() RevenueService {
	return &revenueServiceImpl{}
}

// GetPlatformRevenueYearOverYear 获取平台收入同比
func (s *revenueServiceImpl) GetPlatformRevenueYearOverYear(ctx context.Context, req *dto.GetPlatformRevenueYearOverYearRequest) (*dto.PlatformRevenueYearOverYear, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	currentStart, currentEnd, lastYearStart, lastYearEnd, err := getRevenueYearOverYearRanges(req.Period)
	if err != nil {
		return nil, err
	}

	var summary revenueYearOverYearRow
	err = global.CSMDB.Model(&model.RechargeRecord{}).
		Where("status = ? ", successfulRechargeCode).
		Select(`
			COALESCE(SUM(CASE WHEN `+revenueTimeExpr+` >= ? AND `+revenueTimeExpr+` <= ? THEN amount ELSE 0 END), 0) AS current_revenue,
			COALESCE(SUM(CASE WHEN `+revenueTimeExpr+` >= ? AND `+revenueTimeExpr+` <= ? THEN amount ELSE 0 END), 0) AS last_year_revenue
		`,
			currentStart, currentEnd,
			lastYearStart, lastYearEnd,
		).
		Scan(&summary).Error
	if err != nil {
		logger.Error("Failed to query platform revenue year over year", zap.Error(err))
		return nil, errorx.DatabaseError(err)
	}

	return &dto.PlatformRevenueYearOverYear{
		Period:              req.Period,
		CurrentRevenue:      summary.CurrentRevenue,
		LastYearRevenue:     summary.LastYearRevenue,
		YearOverYearPercent: calculateRevenuePercent(summary.CurrentRevenue, summary.LastYearRevenue),
	}, nil
}

// GetPlatformRevenuePeriodOverPeriod 获取平台收入环比
func (s *revenueServiceImpl) GetPlatformRevenuePeriodOverPeriod(ctx context.Context, req *dto.GetPlatformRevenuePeriodOverPeriodRequest) (*dto.PlatformRevenuePeriodOverPeriod, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	currentStart, currentEnd, previousStart, previousEnd, err := getRevenuePeriodOverPeriodRanges(req.Period)
	if err != nil {
		return nil, err
	}

	var summary revenuePeriodOverPeriodRow
	err = global.CSMDB.Model(&model.RechargeRecord{}).
		Where("status = ?", successfulRechargeCode).
		Select(`
			COALESCE(SUM(CASE WHEN `+revenueTimeExpr+` >= ? AND `+revenueTimeExpr+` <= ? THEN amount ELSE 0 END), 0) AS current_revenue,
			COALESCE(SUM(CASE WHEN `+revenueTimeExpr+` >= ? AND `+revenueTimeExpr+` <= ? THEN amount ELSE 0 END), 0) AS previous_revenue
		`,
			currentStart, currentEnd,
			previousStart, previousEnd,
		).
		Scan(&summary).Error
	if err != nil {
		logger.Error("Failed to query platform revenue period over period", zap.Error(err))
		return nil, errorx.DatabaseError(err)
	}

	return &dto.PlatformRevenuePeriodOverPeriod{
		Period:                  req.Period,
		CurrentRevenue:          summary.CurrentRevenue,
		PreviousRevenue:         summary.PreviousRevenue,
		PeriodOverPeriodPercent: calculateRevenuePercent(summary.CurrentRevenue, summary.PreviousRevenue),
	}, nil
}

// GetPlatformRevenueTrend 获取平台收入趋势
func (s *revenueServiceImpl) GetPlatformRevenueTrend(ctx context.Context, req *dto.GetPlatformRevenueTrendRequest) (*dto.PlatformRevenueTrend, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	currentStart, currentEnd, err := getRevenueTrendRange(req.Period)
	if err != nil {
		return nil, err
	}

	var trendRows []revenueTrendRow
	err = global.CSMDB.Raw(`
		SELECT
			TO_CHAR(series.day, 'YYYY-MM-DD') AS day,
			COALESCE(revenue_summary.revenue, 0) AS revenue
		FROM generate_series(?::timestamp, ?::timestamp, interval '1 day') AS series(day)
		LEFT JOIN (
			SELECT
				DATE(`+revenueTimeExpr+`) AS day,
				COALESCE(SUM(amount), 0) AS revenue
			FROM recharge_record
			WHERE status = ? 
				AND "recharge_record"."deleted_at" IS NULL
				AND `+revenueTimeExpr+` >= ?
				AND `+revenueTimeExpr+` <= ?
			GROUP BY DATE(`+revenueTimeExpr+`)
		) AS revenue_summary ON DATE(series.day) = revenue_summary.day
		ORDER BY series.day ASC
	`,
		currentStart,
		currentEnd,
		successfulRechargeCode,
		currentStart,
		currentEnd,
	).Scan(&trendRows).Error
	if err != nil {
		logger.Error("Failed to query platform revenue trend", zap.Error(err))
		return nil, err
	}

	return &dto.PlatformRevenueTrend{
		Period: req.Period,
		Trend:  buildRevenueTrend(trendRows),
	}, nil
}

func calculateRevenuePercent(current, base int64) float64 {
	if base == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}

	percent := (float64(current-base) / float64(base)) * 100
	return math.Round(percent*100) / 100
}

func getRevenueYearOverYearRanges(period string) (time.Time, time.Time, time.Time, time.Time, error) {
	now, todayStart, todayEnd, err := getRevenueBasePeriod(period)
	if err != nil {
		return time.Time{}, time.Time{}, time.Time{}, time.Time{}, err
	}

	switch period {
	case revenuePeriodWeek:
		currentStart := todayStart.AddDate(0, 0, -6)
		currentEnd := todayEnd
		lastYearStart := currentStart.AddDate(-1, 0, 0)
		lastYearEnd := currentEnd.AddDate(-1, 0, 0)
		return currentStart, currentEnd, lastYearStart, lastYearEnd, nil
	case revenuePeriodMonth:
		currentStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		currentEnd := todayEnd
		lastYearStart := currentStart.AddDate(-1, 0, 0)
		lastYearEnd := alignComparableMonthEnd(lastYearStart, currentStart, todayStart)
		return currentStart, currentEnd, lastYearStart, lastYearEnd, nil
	default:
		return time.Time{}, time.Time{}, time.Time{}, time.Time{}, errorx.InvalidParam("period must be week or month")
	}
}

func getRevenuePeriodOverPeriodRanges(period string) (time.Time, time.Time, time.Time, time.Time, error) {
	now, todayStart, todayEnd, err := getRevenueBasePeriod(period)
	if err != nil {
		return time.Time{}, time.Time{}, time.Time{}, time.Time{}, err
	}

	switch period {
	case revenuePeriodWeek:
		currentStart := todayStart.AddDate(0, 0, -6)
		currentEnd := todayEnd
		previousStart := currentStart.AddDate(0, 0, -7)
		previousEnd := currentStart.Add(-time.Microsecond)
		return currentStart, currentEnd, previousStart, previousEnd, nil
	case revenuePeriodMonth:
		currentStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		currentEnd := todayEnd
		previousStart := currentStart.AddDate(0, -1, 0)
		previousEnd := alignComparableMonthEnd(previousStart, currentStart, todayStart)
		return currentStart, currentEnd, previousStart, previousEnd, nil
	default:
		return time.Time{}, time.Time{}, time.Time{}, time.Time{}, errorx.InvalidParam("period must be week or month")
	}
}

func getRevenueTrendRange(period string) (time.Time, time.Time, error) {
	now, todayStart, todayEnd, err := getRevenueBasePeriod(period)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	switch period {
	case revenuePeriodWeek:
		return todayStart.AddDate(0, 0, -6), todayEnd, nil
	case revenuePeriodMonth:
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), todayEnd, nil
	default:
		return time.Time{}, time.Time{}, errorx.InvalidParam("period must be week or month")
	}
}

func getRevenueBasePeriod(period string) (time.Time, time.Time, time.Time, error) {
	period = strings.ToLower(strings.TrimSpace(period))
	if period != revenuePeriodWeek && period != revenuePeriodMonth {
		return time.Time{}, time.Time{}, time.Time{}, errorx.InvalidParam("period must be week or month")
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.AddDate(0, 0, 1).Add(-time.Microsecond)
	return now, todayStart, todayEnd, nil
}

func alignComparableMonthEnd(comparableMonthStart, currentMonthStart, todayStart time.Time) time.Time {
	comparableMonthEnd := comparableMonthStart.AddDate(0, 1, 0).Add(-time.Microsecond)
	currentMonthEnd := currentMonthStart.AddDate(0, 1, 0).Add(-time.Microsecond)
	if todayStart.AddDate(0, 0, 1).Add(-time.Microsecond).Equal(currentMonthEnd) {
		return comparableMonthEnd
	}

	elapsedDays := int(todayStart.Sub(currentMonthStart).Hours()/24) + 1
	comparableEndCandidate := comparableMonthStart.AddDate(0, 0, elapsedDays).Add(-time.Microsecond)
	if comparableEndCandidate.After(comparableMonthEnd) {
		return comparableMonthEnd
	}
	return comparableEndCandidate
}

func buildRevenueTrend(rows []revenueTrendRow) []*dto.RevenueTrendPoint {
	trend := make([]*dto.RevenueTrendPoint, 0, len(rows))
	for _, row := range rows {
		trend = append(trend, &dto.RevenueTrendPoint{
			Date:    row.Day,
			Revenue: row.Revenue,
		})
	}

	return trend
}

// ========== WithdrawalService 实现 ==========

type withdrawalServiceImpl struct{}

// NewWithdrawalService 创建提现服务实例
func NewWithdrawalService() WithdrawalService {
	return &withdrawalServiceImpl{}
}

// CreateWithdrawal 用户发起提现申请（仅支持可用余额提现）
func (s *withdrawalServiceImpl) CreateWithdrawal(ctx context.Context, req *dto.CreateWithdrawalRequest) (*model.WithdrawalRecord, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	// 从 context 获取用户 ID
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
		zap.Int64("amount", req.Amount),
		zap.String("payment_method", req.PaymentMethod),
	)

	// 参数校验
	if err := s.validateWithdrawal(req); err != nil {
		logger.Warn("Invalid withdrawal request", zap.Error(err))
		return nil, nil, err
	}

	var withdrawal *model.WithdrawalRecord
	var balance *model.UserBalance
	var balanceBefore int64
	var balanceAfter int64

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询或创建用户余额
		balanceObj, err := getOrCreateBalance(tx, userID)
		if err != nil {
			return err
		}
		balanceBefore = balanceObj.Balance

		// 提现仅支持可用余额，不支持信用额度
		if balanceObj.Balance < req.Amount {
			return errorx.InsufficientBalance(req.Amount, balanceObj.Balance)
		}

		// 扣减余额
		newBalance, err := validateAmountChange(balanceObj.Balance, -req.Amount)
		if err != nil {
			return errorx.Wrap(errorx.CodeInvalidParam, "withdrawal amount overflow", err)
		}
		balanceObj.Balance = newBalance
		if err := tx.Save(balanceObj).Error; err != nil {
			return errorx.DatabaseError(err)
		}
		balanceAfter = balanceObj.Balance
		balance = balanceObj

		// 创建提现记录
		withdrawal = &model.WithdrawalRecord{
			UserID:      userID,
			Amount:      req.Amount,
			Channel:     req.PaymentMethod,
			AccountInfo: req.AccountInfo,
			Description: req.Description,
			Status:      0, // 处理中
		}
		if err := tx.Create(withdrawal).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水
		transaction := &model.Transaction{
			UserID:        userID,
			Amount:        -req.Amount, // 支出为负
			Type:          enums.TransactionTypeWithdrawal,
			BusinessType:  enums.TransactionBusinessTypeWithdrawal,
			OrderNo:       "",
			Description:   req.Description,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Status:        1, // 成功
		}
		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Create withdrawal failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Withdrawal created successfully",
		zap.String("withdrawal_id", withdrawal.ID.String()))
	return withdrawal, balance, nil
}

// ListWithdrawals 用户查询自己的提现记录列表
func (s *withdrawalServiceImpl) ListWithdrawals(ctx context.Context, req *dto.ListWithdrawalsRequest) ([]*model.WithdrawalRecord, int64, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, 0, err
	}

	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("user_id", userID.String()),
	)

	query := global.CSMDB.Model(&model.WithdrawalRecord{}).Where("user_id = ?", userID)

	// 状态筛选
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	// 时间范围筛选
	if !req.StartTime.IsZero() {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Count withdrawals failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	// 分页查询
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	var withdrawals []*model.WithdrawalRecord
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&withdrawals).Error; err != nil {
		logger.Error("List withdrawals failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	return withdrawals, total, nil
}

// AdminListWithdrawals 管理员查询所有用户提现记录列表
func (s *withdrawalServiceImpl) AdminListWithdrawals(ctx context.Context, req *dto.AdminListWithdrawalsRequest) ([]*model.WithdrawalRecord, int64, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
	)

	query := global.CSMDB.Model(&model.WithdrawalRecord{})

	// 用户 ID 筛选
	if req.UserID != uuid.Nil {
		query = query.Where("user_id = ?", req.UserID)
	}

	// 状态筛选
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	// 时间范围筛选
	if !req.StartTime.IsZero() {
		query = query.Where("created_at >= ?", req.StartTime)
	}
	if !req.EndTime.IsZero() {
		query = query.Where("created_at <= ?", req.EndTime)
	}

	// 总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Count withdrawals failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	// 分页查询
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	var withdrawals []*model.WithdrawalRecord
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&withdrawals).Error; err != nil {
		logger.Error("List withdrawals failed", zap.Error(err))
		return nil, 0, errorx.DatabaseError(err)
	}

	return withdrawals, total, nil
}

// AdminProcessWithdrawal 管理员处理提现申请
func (s *withdrawalServiceImpl) AdminProcessWithdrawal(ctx context.Context, req *dto.AdminProcessWithdrawalRequest) (*model.WithdrawalRecord, *model.UserBalance, error) {
	requestID := csm_ctx.GetRequestID(ctx)

	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("withdrawal_id", req.WithdrawalID.String()),
		zap.Bool("approved", req.Approved),
	)

	// 参数校验
	if req.WithdrawalID == uuid.Nil {
		return nil, nil, errorx.ErrInvalidParam
	}
	if !req.Approved && req.Reason == "" {
		return nil, nil, errorx.InvalidParam("reason is required when rejecting withdrawal")
	}

	var withdrawal *model.WithdrawalRecord
	var balance *model.UserBalance

	err := global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询提现记录（加锁）
		var record model.WithdrawalRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", req.WithdrawalID).First(&record).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errorx.NotFound("WithdrawalRecord", req.WithdrawalID.String())
			}
			return errorx.DatabaseError(err)
		}

		// 检查提现记录状态
		if record.Status != 0 {
			return errorx.InvalidParam("withdrawal already processed, status: %d", record.Status)
		}

		// 查询用户余额
		balance, err = getOrCreateBalance(tx, record.UserID)
		if err != nil {
			return err
		}

		now := time.Now()
		record.ProcessedAt = &now

		if req.Approved {
			// 批准提现：余额已经在发起时扣除，只需更新状态
			record.Status = 1 // 成功
			logger.Info("Withdrawal approved, balance already deducted",
				zap.String("user_id", record.UserID.String()),
				zap.Int64("current_balance", balance.Balance))
		} else {
			// 拒绝提现：使用统一余额增加函数退回
			balanceBefore := balance.Balance
			addResult, err := addFunds(tx, record.UserID, record.Amount)
			if err != nil {
				return err
			}
			balance = addResult.Balance

			record.Status = 2 // 失败
			record.RejectedReason = req.Reason

			// 创建交易流水（退回）
			transaction := &model.Transaction{
				UserID:        record.UserID,
				Amount:        record.Amount, // 收入为正
				Type:          enums.TransactionTypeRefund,
				BusinessType:  enums.TransactionBusinessTypeWithdrawalReject,
				Description:   fmt.Sprintf("提现被拒绝，退回金额: %d 分，原因: %s", record.Amount, req.Reason),
				BalanceBefore: balanceBefore,
				BalanceAfter:  balance.Balance,
				Status:        1, // 成功
			}
			if err := tx.Create(transaction).Error; err != nil {
				return errorx.DatabaseError(err)
			}

			logger.Info("Withdrawal rejected, balance refunded",
				zap.String("user_id", record.UserID.String()),
				zap.Int64("refund_amount", record.Amount),
				zap.Int64("new_balance", balance.Balance))
		}

		if err := tx.Save(&record).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		withdrawal = &record
		return nil
	})

	if err != nil {
		logger.Error("Process withdrawal failed", zap.Error(err))
		return nil, nil, err
	}

	logger.Info("Withdrawal processed successfully",
		zap.String("withdrawal_id", req.WithdrawalID.String()),
		zap.Int32("status", withdrawal.Status))

	return withdrawal, balance, nil
}

// validateWithdrawal 校验提现请求
func (s *withdrawalServiceImpl) validateWithdrawal(req *dto.CreateWithdrawalRequest) error {
	if req.Amount < MinAmount {
		return errorx.InvalidParam("amount must be greater than or equal to %d", MinAmount)
	}
	if req.Amount > MaxAmount {
		return errorx.InvalidParam("amount must be less than or equal to %d", MaxAmount)
	}
	if req.PaymentMethod == "" {
		return errorx.InvalidParam("payment_method is required")
	}
	if req.AccountInfo == "" {
		return errorx.InvalidParam("account_info is required")
	}
	return nil
}
