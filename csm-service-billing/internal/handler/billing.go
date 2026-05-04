package handler

import (
	"context"
	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"fmt"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-billing/internal/dto"
	"github.com/cloud-speed/csm-service-billing/internal/model"
	"github.com/cloud-speed/csm-service-billing/internal/service"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// BillingService 计费服务实现
type BillingService struct {
	pb.UnimplementedBillingServiceServer
	orderService       service.OrderService
	balanceService     service.BalanceService
	deductionService   service.DeductionService
	transactionService service.TransactionService
	revenueService     service.RevenueService
	withdrawalService  service.WithdrawalService
	planService        service.PlanService
}

// NewBillingService 创建计费服务
func NewBillingService() *BillingService {
	return &BillingService{
		orderService:       service.NewOrderService(),
		balanceService:     service.NewBalanceService(),
		deductionService:   service.NewDeductionService(),
		transactionService: service.NewTransactionService(),
		revenueService:     service.NewRevenueService(),
		withdrawalService:  service.NewWithdrawalService(),
		planService:        service.NewPlanService(),
	}
}

// getUserIDFromCtxOrReq 从 context 或请求中获取用户 ID
func (s *BillingService) getUserIDFromCtxOrReq(ctx context.Context, reqUserID string) uuid.UUID {
	// 优先从 context 获取（gRPC middleware 已设置）
	userIDStr := csm_ctx.GetUserID(ctx)
	if userIDStr != "" {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			return userID
		}
	}

	// 回退到请求参数
	if reqUserID != "" {
		if userID, err := uuid.Parse(reqUserID); err == nil {
			return userID
		}
	}

	return uuid.Nil
}

// ========== 余额查询 ==========

// GetBalance 查询用户余额
func (s *BillingService) GetBalance(ctx context.Context, req *pb.GetBalanceRequest) (*pb.GetBalanceResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)

	balance, err := s.balanceService.GetBalance(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &pb.GetBalanceResponse{
		Header:  newHeader(ctx),
		Balance: toPBBalance(balance, userID),
	}, nil
}

// GetBalanceDetail 查询余额详情
func (s *BillingService) GetBalanceDetail(ctx context.Context, req *pb.GetBalanceDetailRequest) (*pb.GetBalanceDetailResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)

	detail, err := s.balanceService.GetBalanceDetail(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 仅在 detail 需要 balance 数据时才查询
	var balance *model.UserBalance
	if detail != nil {
		balance, err = s.balanceService.GetBalance(ctx, userID)
		if err != nil {
			log.GetLogger().Warn("Failed to get balance for detail", zap.Error(err))
		}
	}

	return &pb.GetBalanceDetailResponse{
		Header: newHeader(ctx),
		Detail: toPBBalanceDetail(detail, balance, userID),
	}, nil
}

// InitUserBalance 初始化用户余额账户（用户注册时调用）
func (s *BillingService) InitUserBalance(ctx context.Context, req *pb.InitUserBalanceRequest) (*pb.InitUserBalanceResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	// 设置默认值
	creditLimit := req.CreditLimit
	if creditLimit <= 0 {
		creditLimit = 100000 // 默认 1000 元
	}

	alertThreshold := req.AlertThreshold
	if alertThreshold == 0 {
		alertThreshold = -1000 // 默认 -10 元
	}

	balance, err := s.balanceService.InitUserBalance(ctx, userID, creditLimit, alertThreshold)
	if err != nil {
		return nil, err
	}

	return &pb.InitUserBalanceResponse{
		Header:  newHeader(ctx),
		Balance: toPBBalance(balance, userID),
	}, nil
}

// ========== 订单管理 ==========

// CreateOrder 创建订单
func (s *BillingService) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.CreateOrderResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	var expiredAt time.Time
	if req.ExpiredAt > 0 {
		expiredAt = time.Unix(req.ExpiredAt, 0)
	}

	createReq := &dto.CreateOrderRequest{
		Amount:      req.Amount,
		OrderType:   enums.OrderType(req.OrderType),
		ProductType: req.ProductType,
		ProductID:   fmt.Sprintf("%d", req.ProductId),
		Description: req.Description,
		ExternalID:  req.ExternalId,
		ExpiredAt:   expiredAt,
		MetaData:    req.MetaData,
	}

	order, err := s.orderService.CreateOrder(ctx, createReq)
	if err != nil {
		return nil, err
	}

	return &pb.CreateOrderResponse{
		Header: newHeader(ctx),
		Order:  toPBOrder(order),
	}, nil
}

// PayOrder 支付订单
func (s *BillingService) PayOrder(ctx context.Context, req *pb.PayOrderRequest) (*pb.PayOrderResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	payReq := &dto.PayOrderRequest{
		OrderNo:       req.OrderNo,
		PaymentMethod: dto.PaymentMethod(req.PaymentMethod),
		TransactionNo: req.TransactionNo,
	}

	order, balance, err := s.orderService.PayOrder(ctx, payReq)
	if err != nil {
		return nil, err
	}

	return &pb.PayOrderResponse{
		Header:  newHeader(ctx),
		Order:   toPBOrder(order),
		Balance: toPBBalance(balance, userID),
	}, nil
}

// CancelOrder 取消订单
func (s *BillingService) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.CancelOrderResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	cancelReq := &dto.CancelOrderRequest{
		OrderNo:     req.OrderNo,
		Description: req.Description,
	}

	order, err := s.orderService.CancelOrder(ctx, cancelReq)
	if err != nil {
		return nil, err
	}

	return &pb.CancelOrderResponse{
		Header: newHeader(ctx),
		Order:  toPBOrder(order),
	}, nil
}

// RefundOrder 退款订单
func (s *BillingService) RefundOrder(ctx context.Context, req *pb.RefundOrderRequest) (*pb.RefundOrderResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	refundReq := &dto.RefundOrderRequest{
		OrderNo:      req.OrderNo,
		RefundAmount: req.RefundAmount,
		Description:  req.Description,
		ExternalID:   req.ExternalId,
	}

	order, refundRecord, err := s.orderService.RefundOrder(ctx, refundReq)
	if err != nil {
		return nil, err
	}

	balance, err := s.balanceService.GetBalance(ctx, userID)
	if err != nil {
		// 记录错误但不影响主流程，balance 可能为 nil
		log.GetLogger().Warn("Failed to get balance", zap.Error(err))
	}

	return &pb.RefundOrderResponse{
		Header:       newHeader(ctx),
		Order:        toPBOrder(order),
		RefundRecord: toPBRefundRecord(refundRecord),
		Balance:      toPBBalance(balance, userID),
	}, nil
}

// GetOrder 查询订单
func (s *BillingService) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.GetOrderResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	var order *model.UserOrder
	var err error

	if req.OrderNo != "" {
		order, err = s.orderService.GetOrderByNo(ctx, req.OrderNo)
	} else if req.OrderId != "" {
		orderID, parseErr := uuid.Parse(req.OrderId)
		if parseErr != nil {
			err = errorx.InvalidParam("invalid order id format")
		} else {
			order, err = s.orderService.GetOrderByID(ctx, orderID)
		}
	} else {
		err = errorx.ErrInvalidParam
	}

	if err != nil {
		return nil, err
	}

	return &pb.GetOrderResponse{
		Header: newHeader(ctx),
		Order:  toPBOrder(order),
	}, nil
}

// ListOrders 查询订单列表
func (s *BillingService) ListOrders(ctx context.Context, req *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	page := int(req.Pagination.Page)
	pageSize := int(req.Pagination.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var status *enums.OrderStatus
	var orderType *enums.OrderType
	var startTime, endTime *time.Time

	if req.Status != "" {
		s := enums.OrderStatus(req.Status)
		status = &s
	}
	if req.OrderType != "" {
		ot := enums.OrderType(req.OrderType)
		orderType = &ot
	}
	if req.TimeRange != nil {
		if req.TimeRange.StartTime > 0 {
			t := time.Unix(req.TimeRange.StartTime, 0)
			startTime = &t
		}
		if req.TimeRange.EndTime > 0 {
			t := time.Unix(req.TimeRange.EndTime, 0)
			endTime = &t
		}
	}

	orders, total, err := s.orderService.ListOrders(ctx, status, orderType, startTime, endTime, page, pageSize)
	if err != nil {
		return nil, err
	}

	pbOrders := make([]*pb.Order, 0, len(orders))
	for _, o := range orders {
		pbOrders = append(pbOrders, toPBOrder(o))
	}

	return &pb.ListOrdersResponse{
		Header: newHeader(ctx),
		Orders: pbOrders,
		Pagination: &pb.PaginationResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    total,
		},
	}, nil
}

// ========== 扣款管理 ==========

// CreateDeduction 创建扣款记录
func (s *BillingService) CreateDeduction(ctx context.Context, req *pb.CreateDeductionRequest) (*pb.CreateDeductionResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	deductionReq := &dto.CreateDeductionRequest{
		Amount:        req.Amount,
		BusinessType:  enums.TransactionBusinessType(req.BusinessType),
		ResourceID:    req.ResourceId,
		OrderNo:       req.OrderNo,
		Description:   req.Description,
		TransactionNo: req.TransactionNo,
	}

	deduction, balance, err := s.deductionService.CreateDeduction(ctx, deductionReq)
	if err != nil {
		return nil, err
	}

	return &pb.CreateDeductionResponse{
		Header:    newHeader(ctx),
		Deduction: toPBDeductionRecord(deduction),
		Balance:   toPBBalance(balance, userID),
	}, nil
}

// ListDeductions 查询扣款记录
func (s *BillingService) ListDeductions(ctx context.Context, req *pb.ListDeductionsRequest) (*pb.ListDeductionsResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	page := int(req.Pagination.Page)
	pageSize := int(req.Pagination.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var status *int32
	if req.Status != 0 {
		st := int32(req.Status)
		status = &st
	}

	var startTime, endTime *time.Time
	if req.TimeRange != nil {
		if req.TimeRange.StartTime > 0 {
			t := time.Unix(req.TimeRange.StartTime, 0)
			startTime = &t
		}
		if req.TimeRange.EndTime > 0 {
			t := time.Unix(req.TimeRange.EndTime, 0)
			endTime = &t
		}
	}

	deductions, total, err := s.deductionService.ListDeductions(ctx, req.BusinessType, status, startTime, endTime, page, pageSize)
	if err != nil {
		return nil, err
	}

	pbDeductions := make([]*pb.DeductionRecord, 0, len(deductions))
	for _, d := range deductions {
		pbDeductions = append(pbDeductions, toPBDeductionRecord(d))
	}

	return &pb.ListDeductionsResponse{
		Header:     newHeader(ctx),
		Deductions: pbDeductions,
		Pagination: &pb.PaginationResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    total,
		},
	}, nil
}

// ========== 交易流水 ==========

// ListTransactions 查询交易流水
func (s *BillingService) ListTransactions(ctx context.Context, req *pb.ListTransactionsRequest) (*pb.ListTransactionsResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	// 构建查询条件
	query := &dto.ListTransactionsRequest{
		UserID:   userID,
		Type:     req.Type,
		Status:   req.Status,
		Page:     int(req.Pagination.GetPage()),
		PageSize: int(req.Pagination.GetPageSize()),
	}
	if req.TimeRange != nil {
		query.StartTime = time.Unix(req.TimeRange.GetStartTime(), 0)
		query.EndTime = time.Unix(req.TimeRange.GetEndTime(), 0)
	}

	// 调用 service 层查询
	transactions, total, err := s.transactionService.ListTransactions(ctx, query)
	if err != nil {
		return nil, err
	}

	// 转换为 protobuf 格式
	pbTransactions := make([]*pb.Transaction, 0, len(transactions))
	for _, tx := range transactions {
		pbTransactions = append(pbTransactions, toPBTransaction(tx))
	}

	return &pb.ListTransactionsResponse{
		Header:       newHeader(ctx),
		Transactions: pbTransactions,
		Pagination: &pb.PaginationResponse{
			Total:    int64(total),
			Page:     int32(query.Page),
			PageSize: int32(query.PageSize),
		},
	}, nil
}

// toPBBalanceDetail 转换为 protobuf BalanceDetail
func toPBBalanceDetail(detail *dto.BalanceDetail, balance *model.UserBalance, userID uuid.UUID) *pb.BalanceDetail {
	if detail == nil {
		detail = &dto.BalanceDetail{}
	}

	return &pb.BalanceDetail{
		Balance:            toPBBalance(balance, userID),
		TotalRecharge:      detail.TotalRecharge,
		TotalConsumption:   detail.TotalConsumption,
		TodayConsumption:   detail.TodayConsumption,
		MonthConsumption:   detail.MonthConsumption,
		RecentTransactions: nil, // TODO: 添加最近交易记录
	}
}

// ========== 管理员接口实现 ==========

// AdminGetUserBalance 管理员查看任意用户余额
func (s *BillingService) AdminGetUserBalance(ctx context.Context, req *pb.AdminGetUserBalanceRequest) (*pb.AdminGetUserBalanceResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	balance, err := s.balanceService.AdminGetUserBalance(ctx, &dto.AdminGetUserBalanceRequest{
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminGetUserBalanceResponse{
		Header: newHeader(ctx),
		Balance: &pb.Balance{
			UserId:         balance.UserID.String(),
			Balance:        balance.Balance,
			FrozenBalance:  balance.FrozenBalance,
			Currency:       balance.Currency,
			CreditLimit:    balance.CreditLimit,
			ConsumedCredit: balance.ConsumedCredit,
			AvailableFunds: balance.AvailableFunds(),
			AlertThreshold: balance.AlertThreshold,
			AccountStatus:  int32(balance.AccountStatus),
		},
	}, nil
}

// AdminListBalance 管理员查看所有用户余额列表
func (s *BillingService) AdminListBalance(ctx context.Context, req *pb.AdminListBalanceRequest) (*pb.AdminListBalanceResponse, error) {
	balances, total, err := s.balanceService.AdminListBalance(ctx, &dto.AdminListBalanceRequest{
		UserIDs:             req.UserIds,
		Page:                int(req.Pagination.GetPage()),
		PageSize:            int(req.Pagination.GetPageSize()),
		InsufficientBalance: req.GetInsufficientBalance(),
	})
	if err != nil {
		return nil, err
	}

	// 转换为 protobuf 格式
	pbBalances := make([]*pb.UserBalanceInfo, 0, len(balances))
	for _, b := range balances {
		pbBalances = append(pbBalances, &pb.UserBalanceInfo{
			UserId:         b.UserID.String(),
			Balance:        b.Balance,
			FrozenBalance:  b.FrozenBalance,
			Currency:       b.Currency,
			CreditLimit:    b.CreditLimit,
			ConsumedCredit: b.ConsumedCredit,
			AvailableFunds: b.AvailableFunds,
			AlertThreshold: b.AlertThreshold,
			AccountStatus:  b.AccountStatus,
			CreatedAt:      b.CreatedAt,
			UpdatedAt:      b.UpdatedAt,
		})
	}

	return &pb.AdminListBalanceResponse{
		Header:   newHeader(ctx),
		Balances: pbBalances,
		Pagination: &pb.PaginationResponse{
			Total:    total,
			Page:     int32(req.Pagination.GetPage()),
			PageSize: int32(req.Pagination.GetPageSize()),
		},
	}, nil
}

// GetCreditInsufficientUsers 获取信用额度不足的用户列表（支持分页）
func (s *BillingService) GetCreditInsufficientUsers(ctx context.Context, req *pb.GetCreditInsufficientUsersRequest) (*pb.GetCreditInsufficientUsersResponse, error) {
	page := req.GetPage()
	pageSize := req.GetPageSize()

	users, total, err := s.balanceService.GetCreditInsufficientUsers(ctx, page, pageSize)
	if err != nil {
		return nil, err
	}

	// 转换为 protobuf 格式
	pbUsers := make([]*pb.CreditInsufficientUser, 0, len(users))
	for _, u := range users {
		pbUsers = append(pbUsers, &pb.CreditInsufficientUser{
			UserId:         u.UserID.String(),
			Balance:        u.Balance,
			AvailableFunds: u.AvailableFunds,
			CreditLimit:    u.CreditLimit,
			ConsumedCredit: u.ConsumedCredit,
			AccountStatus:  u.AccountStatus,
		})
	}

	return &pb.GetCreditInsufficientUsersResponse{
		Header: newHeader(ctx),
		Users:  pbUsers,
		Pagination: &pb.PaginationResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	}, nil
}

// AdminAddBalance 管理员给用户加余额（系统充值）
func (s *BillingService) AdminAddBalance(ctx context.Context, req *pb.AdminAddBalanceRequest) (*pb.AdminAddBalanceResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	order, balance, err := s.balanceService.AdminAddBalance(ctx, &dto.AdminAddBalanceRequest{
		UserID:      userID,
		Amount:      req.Amount,
		ExternalID:  req.ExternalId,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminAddBalanceResponse{
		Header: newHeader(ctx),
		Order:  toPBOrder(order),
		Balance: &pb.Balance{
			UserId:         balance.UserID.String(),
			Balance:        balance.Balance,
			FrozenBalance:  balance.FrozenBalance,
			Currency:       balance.Currency,
			CreditLimit:    balance.CreditLimit,
			ConsumedCredit: balance.ConsumedCredit,
			AvailableFunds: balance.AvailableFunds(),
			AlertThreshold: balance.AlertThreshold,
			AccountStatus:  int32(balance.AccountStatus),
		},
	}, nil
}

// AdminDeductBalance 管理员扣款（系统扣费）
func (s *BillingService) AdminDeductBalance(ctx context.Context, req *pb.AdminDeductBalanceRequest) (*pb.AdminDeductBalanceResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	order, balance, err := s.balanceService.AdminDeductBalance(ctx, &dto.AdminDeductBalanceRequest{
		UserID:      userID,
		Amount:      req.Amount,
		OrderNo:     req.OrderNo,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminDeductBalanceResponse{
		Header: newHeader(ctx),
		Order:  toPBOrder(order),
		Balance: &pb.Balance{
			UserId:         balance.UserID.String(),
			Balance:        balance.Balance,
			FrozenBalance:  balance.FrozenBalance,
			Currency:       balance.Currency,
			CreditLimit:    balance.CreditLimit,
			ConsumedCredit: balance.ConsumedCredit,
			AvailableFunds: balance.AvailableFunds(),
			AlertThreshold: balance.AlertThreshold,
			AccountStatus:  int32(balance.AccountStatus),
		},
	}, nil
}

// AdminUpdateCreditConfig 管理员调整用户信用额度和告警阈值
func (s *BillingService) AdminUpdateCreditConfig(ctx context.Context, req *pb.AdminUpdateCreditConfigRequest) (*pb.AdminUpdateCreditConfigResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	balance, err := s.balanceService.AdminUpdateCreditConfig(ctx, &dto.AdminUpdateCreditConfigRequest{
		UserID:         userID,
		CreditLimit:    req.CreditLimit,
		AlertThreshold: req.AlertThreshold,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminUpdateCreditConfigResponse{
		Header: newHeader(ctx),
		Balance: &pb.Balance{
			UserId:         balance.UserID.String(),
			Balance:        balance.Balance,
			FrozenBalance:  balance.FrozenBalance,
			Currency:       balance.Currency,
			CreditLimit:    balance.CreditLimit,
			ConsumedCredit: balance.ConsumedCredit,
			AvailableFunds: balance.AvailableFunds(),
			AlertThreshold: balance.AlertThreshold,
			AccountStatus:  int32(balance.AccountStatus),
		},
	}, nil
}

// AdminListTransactions 管理员查看交易流水（支持按用户筛选）
func (s *BillingService) AdminListTransactions(ctx context.Context, req *pb.AdminListTransactionsRequest) (*pb.AdminListTransactionsResponse, error) {
	query := &dto.AdminListTransactionsRequest{
		Type:     req.Type,
		Status:   req.Status,
		Page:     int(req.Pagination.GetPage()),
		PageSize: int(req.Pagination.GetPageSize()),
	}
	if req.UserId != "" {
		userID, err := uuid.Parse(req.UserId)
		if err != nil {
			return nil, errorx.ErrInvalidParamUserID
		}
		query.UserID = userID
	}
	if req.TimeRange != nil {
		query.StartTime = time.Unix(req.TimeRange.GetStartTime(), 0)
		query.EndTime = time.Unix(req.TimeRange.GetEndTime(), 0)
	}

	transactions, total, err := s.transactionService.AdminListTransactions(ctx, query)
	if err != nil {
		return nil, err
	}

	// 转换为 protobuf 格式
	pbTransactions := make([]*pb.Transaction, 0, len(transactions))
	for _, tx := range transactions {
		pbTransactions = append(pbTransactions, toPBTransaction(tx))
	}

	return &pb.AdminListTransactionsResponse{
		Header:       newHeader(ctx),
		Transactions: pbTransactions,
		Pagination: &pb.PaginationResponse{
			Total:    total,
			Page:     int32(req.Pagination.GetPage()),
			PageSize: int32(req.Pagination.GetPageSize()),
		},
	}, nil
}

// GetPlatformRevenueYearOverYear 获取平台收入同比
func (s *BillingService) GetPlatformRevenueYearOverYear(ctx context.Context, req *pb.GetPlatformRevenueYearOverYearRequest) (*pb.GetPlatformRevenueYearOverYearResponse, error) {
	statistics, err := s.revenueService.GetPlatformRevenueYearOverYear(ctx, &dto.GetPlatformRevenueYearOverYearRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return &pb.GetPlatformRevenueYearOverYearResponse{
		Header:     newHeader(ctx),
		Statistics: toPBPlatformRevenueYearOverYear(statistics),
	}, nil
}

// GetPlatformRevenuePeriodOverPeriod 获取平台收入环比
func (s *BillingService) GetPlatformRevenuePeriodOverPeriod(ctx context.Context, req *pb.GetPlatformRevenuePeriodOverPeriodRequest) (*pb.GetPlatformRevenuePeriodOverPeriodResponse, error) {
	statistics, err := s.revenueService.GetPlatformRevenuePeriodOverPeriod(ctx, &dto.GetPlatformRevenuePeriodOverPeriodRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return &pb.GetPlatformRevenuePeriodOverPeriodResponse{
		Header:     newHeader(ctx),
		Statistics: toPBPlatformRevenuePeriodOverPeriod(statistics),
	}, nil
}

// GetPlatformRevenueTrend 获取平台收入趋势
func (s *BillingService) GetPlatformRevenueTrend(ctx context.Context, req *pb.GetPlatformRevenueTrendRequest) (*pb.GetPlatformRevenueTrendResponse, error) {
	statistics, err := s.revenueService.GetPlatformRevenueTrend(ctx, &dto.GetPlatformRevenueTrendRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return &pb.GetPlatformRevenueTrendResponse{
		Header:     newHeader(ctx),
		Statistics: toPBPlatformRevenueTrend(statistics),
	}, nil
}

// ConfirmRefund 管理员确认退款
func (s *BillingService) ConfirmRefund(ctx context.Context, req *pb.ConfirmRefundRequest) (*pb.ConfirmRefundResponse, error) {
	refundID, err := uuid.Parse(req.RefundId)
	if err != nil {
		return nil, errorx.ErrInvalidParam
	}

	order, refundRecord, balance, err := s.orderService.ConfirmRefund(ctx, &dto.ConfirmRefundRequest{
		RefundID: refundID,
	})
	if err != nil {
		return nil, err
	}

	return &pb.ConfirmRefundResponse{
		Header:       newHeader(ctx),
		Order:        toPBOrder(order),
		RefundRecord: toPBRefundRecord(refundRecord),
		Balance:      toPBBalance(balance, order.UserID),
	}, nil
}

// RejectRefund 管理员拒绝退款
func (s *BillingService) RejectRefund(ctx context.Context, req *pb.RejectRefundRequest) (*pb.RejectRefundResponse, error) {
	refundID, err := uuid.Parse(req.RefundId)
	if err != nil {
		return nil, errorx.ErrInvalidParam
	}

	refundRecord, err := s.orderService.RejectRefund(ctx, &dto.RejectRefundRequest{
		RefundID: refundID,
		Reason:   req.Reason,
	})
	if err != nil {
		return nil, err
	}

	return &pb.RejectRefundResponse{
		Header:       newHeader(ctx),
		RefundRecord: toPBRefundRecord(refundRecord),
	}, nil
}

// ListRefundRecords 查询退款记录列表（管理员操作）
func (s *BillingService) ListRefundRecords(ctx context.Context, req *pb.ListRefundRecordsRequest) (*pb.ListRefundRecordsResponse, error) {
	page := int(req.Pagination.Page)
	pageSize := int(req.Pagination.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var userID uuid.UUID
	if req.UserId != "" {
		var err error
		userID, err = uuid.Parse(req.UserId)
		if err != nil {
			return nil, errorx.ErrInvalidParamUserID
		}
	}

	var status *int32
	if req.Status != 0 {
		s := req.Status
		status = &s
	}

	var startTime, endTime time.Time
	if req.TimeRange != nil {
		if req.TimeRange.StartTime > 0 {
			startTime = time.Unix(req.TimeRange.StartTime, 0)
		}
		if req.TimeRange.EndTime > 0 {
			endTime = time.Unix(req.TimeRange.EndTime, 0)
		}
	}

	records, total, err := s.orderService.ListRefundRecords(ctx, &dto.ListRefundRecordsRequest{
		UserID:    userID,
		Status:    status,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, err
	}

	pbRecords := make([]*pb.RefundRecord, 0, len(records))
	for _, r := range records {
		pbRecords = append(pbRecords, toPBRefundRecord(r))
	}

	return &pb.ListRefundRecordsResponse{
		Header:        newHeader(ctx),
		RefundRecords: pbRecords,
		Pagination: &pb.PaginationResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    total,
		},
	}, nil
}

// ========== 提现接口实现 ==========

// CreateWithdrawal 用户发起提现申请
func (s *BillingService) CreateWithdrawal(ctx context.Context, req *pb.CreateWithdrawalRequest) (*pb.CreateWithdrawalResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	withdrawal, balance, err := s.withdrawalService.CreateWithdrawal(ctx, &dto.CreateWithdrawalRequest{
		Amount:        req.Amount,
		PaymentMethod: req.PaymentMethod,
		AccountInfo:   req.AccountInfo,
		Description:   req.Description,
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateWithdrawalResponse{
		Header:     newHeader(ctx),
		Withdrawal: toPBWithdrawalRecord(withdrawal),
		Balance:    toPBBalance(balance, userID),
	}, nil
}

// ListWithdrawals 用户查询自己的提现记录列表
func (s *BillingService) ListWithdrawals(ctx context.Context, req *pb.ListWithdrawalsRequest) (*pb.ListWithdrawalsResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	page := int(req.Pagination.Page)
	pageSize := int(req.Pagination.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var status *int32
	if req.Status != 0 {
		s := req.Status
		status = &s
	}

	var startTime, endTime time.Time
	if req.TimeRange != nil {
		if req.TimeRange.StartTime > 0 {
			startTime = time.Unix(req.TimeRange.StartTime, 0)
		}
		if req.TimeRange.EndTime > 0 {
			endTime = time.Unix(req.TimeRange.EndTime, 0)
		}
	}

	withdrawals, total, err := s.withdrawalService.ListWithdrawals(ctx, &dto.ListWithdrawalsRequest{
		UserID:    userID,
		Status:    status,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, err
	}

	pbWithdrawals := make([]*pb.WithdrawalRecord, 0, len(withdrawals))
	for _, w := range withdrawals {
		pbWithdrawals = append(pbWithdrawals, toPBWithdrawalRecord(w))
	}

	return &pb.ListWithdrawalsResponse{
		Header:      newHeader(ctx),
		Withdrawals: pbWithdrawals,
		Pagination: &pb.PaginationResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    total,
		},
	}, nil
}

// AdminListWithdrawals 管理员查询所有用户提现记录列表
func (s *BillingService) AdminListWithdrawals(ctx context.Context, req *pb.AdminListWithdrawalsRequest) (*pb.AdminListWithdrawalsResponse, error) {
	page := int(req.Pagination.Page)
	pageSize := int(req.Pagination.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	var userID uuid.UUID
	if req.UserId != "" {
		var err error
		userID, err = uuid.Parse(req.UserId)
		if err != nil {
			return nil, errorx.ErrInvalidParamUserID
		}
	}

	var status *int32
	if req.Status != 0 {
		s := req.Status
		status = &s
	}

	var startTime, endTime time.Time
	if req.TimeRange != nil {
		if req.TimeRange.StartTime > 0 {
			startTime = time.Unix(req.TimeRange.StartTime, 0)
		}
		if req.TimeRange.EndTime > 0 {
			endTime = time.Unix(req.TimeRange.EndTime, 0)
		}
	}

	withdrawals, total, err := s.withdrawalService.AdminListWithdrawals(ctx, &dto.AdminListWithdrawalsRequest{
		UserID:    userID,
		Status:    status,
		StartTime: startTime,
		EndTime:   endTime,
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, err
	}

	pbWithdrawals := make([]*pb.WithdrawalRecord, 0, len(withdrawals))
	for _, w := range withdrawals {
		pbWithdrawals = append(pbWithdrawals, toPBWithdrawalRecord(w))
	}

	return &pb.AdminListWithdrawalsResponse{
		Header:      newHeader(ctx),
		Withdrawals: pbWithdrawals,
		Pagination: &pb.PaginationResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    total,
		},
	}, nil
}

// AdminProcessWithdrawal 管理员处理提现申请
func (s *BillingService) AdminProcessWithdrawal(ctx context.Context, req *pb.AdminProcessWithdrawalRequest) (*pb.AdminProcessWithdrawalResponse, error) {
	withdrawalID, err := uuid.Parse(req.WithdrawalId)
	if err != nil {
		return nil, errorx.ErrInvalidParam
	}

	withdrawal, balance, err := s.withdrawalService.AdminProcessWithdrawal(ctx, &dto.AdminProcessWithdrawalRequest{
		WithdrawalID: withdrawalID,
		Approved:     req.Approved,
		Reason:       req.Reason,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminProcessWithdrawalResponse{
		Header:     newHeader(ctx),
		Withdrawal: toPBWithdrawalRecord(withdrawal),
		Balance:    toPBBalance(balance, withdrawal.UserID),
	}, nil
}

// toPBWithdrawalRecord 转换为 protobuf WithdrawalRecord
func toPBWithdrawalRecord(record *model.WithdrawalRecord) *pb.WithdrawalRecord {
	if record == nil {
		return nil
	}

	return &pb.WithdrawalRecord{
		Id:            record.ID.String(),
		UserId:        record.UserID.String(),
		Amount:        record.Amount,
		PaymentMethod: record.Channel,
		AccountInfo:   record.AccountInfo,
		Status:        record.Status,
		Description:   record.Description,
		RejectReason:  record.RejectedReason,
		CreatedAt:     record.CreatedAt.Unix(),
		ProcessedAt: func() int64 {
			if record.ProcessedAt != nil {
				return record.ProcessedAt.Unix()
			}
			return 0
		}(),
	}
}

// ========== 套餐管理实现 ==========

// ListPlans 查询所有上架的套餐
func (s *BillingService) ListPlans(ctx context.Context, req *pb.ListPlansRequest) (*pb.ListPlansResponse, error) {
	plans, err := s.planService.ListPlans(ctx)
	if err != nil {
		return nil, err
	}

	pbPlans := make([]*pb.Plan, 0, len(plans))
	for _, p := range plans {
		pbPlans = append(pbPlans, toPBPlan(p))
	}

	return &pb.ListPlansResponse{
		Header: newHeader(ctx),
		Plans:  pbPlans,
	}, nil
}

// GetUserPlan 查询用户当前生效的套餐
func (s *BillingService) GetUserPlan(ctx context.Context, req *pb.GetUserPlanRequest) (*pb.GetUserPlanResponse, error) {
	userPlan, err := s.planService.GetUserPlan(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.GetUserPlanResponse{
		Header:   newHeader(ctx),
		UserPlan: toPBUserPlan(userPlan),
	}, nil
}

// GetPlan 获取套餐详情
func (s *BillingService) GetPlan(ctx context.Context, req *pb.GetPlanRequest) (*pb.GetPlanResponse, error) {
	plan, err := s.planService.GetPlan(ctx, mustParseUUID(req.PlanId))
	if err != nil {
		return nil, err
	}
	return &pb.GetPlanResponse{
		Header: newHeader(ctx),
		Plan:   toPBPlan(plan),
	}, nil
}

// SubscribePlan 用户开通套餐
func (s *BillingService) SubscribePlan(ctx context.Context, req *pb.SubscribePlanRequest) (*pb.SubscribePlanResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	if userID == uuid.Nil {
		return nil, errorx.ErrUnauthorized
	}
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	userPlan, balance, order, err := s.planService.SubscribePlan(ctx, &dto.SubscribePlanRequest{
		PlanID: mustParseUUID(req.PlanId),
		Months: req.Months,
	})
	if err != nil {
		return nil, err
	}

	return &pb.SubscribePlanResponse{
		Header:   newHeader(ctx),
		UserPlan: toPBUserPlanWithModel(userPlan, userID),
		Balance:  toPBBalance(balance, userID),
		Order:    toPBOrder(order),
	}, nil
}

// RenewPlan 用户续费套餐
func (s *BillingService) RenewPlan(ctx context.Context, req *pb.RenewPlanRequest) (*pb.RenewPlanResponse, error) {
	userID := s.getUserIDFromCtxOrReq(ctx, req.UserId)
	if userID == uuid.Nil {
		return nil, errorx.ErrUnauthorized
	}
	ctx = csm_ctx.WithUserID(ctx, userID.String())

	userPlan, balance, order, err := s.planService.RenewPlan(ctx, &dto.RenewPlanRequest{
		Months: req.Months,
	})
	if err != nil {
		return nil, err
	}

	return &pb.RenewPlanResponse{
		Header:   newHeader(ctx),
		UserPlan: toPBUserPlanWithModel(userPlan, userID),
		Balance:  toPBBalance(balance, userID),
		Order:    toPBOrder(order),
	}, nil
}

// AdminListPlans 管理员查询所有套餐
func (s *BillingService) AdminListPlans(ctx context.Context, req *pb.AdminListPlansRequest) (*pb.AdminListPlansResponse, error) {
	plans, err := s.planService.AdminListPlans(ctx)
	if err != nil {
		return nil, err
	}

	pbPlans := make([]*pb.Plan, 0, len(plans))
	for _, p := range plans {
		pbPlans = append(pbPlans, toPBPlan(p))
	}

	return &pb.AdminListPlansResponse{
		Header: newHeader(ctx),
		Plans:  pbPlans,
	}, nil
}

// AdminCreatePlan 管理员创建套餐
func (s *BillingService) AdminCreatePlan(ctx context.Context, req *pb.AdminCreatePlanRequest) (*pb.AdminCreatePlanResponse, error) {
	plan, err := s.planService.AdminCreatePlan(ctx, &dto.CreatePlanRequest{
		Name:         req.Name,
		Description:  req.Description,
		Details:      req.Details,
		Price:        req.Price,
		BillingCycle: req.BillingCycle,
		Status:       req.Status,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminCreatePlanResponse{
		Header: newHeader(ctx),
		Plan:   toPBPlan(plan),
	}, nil
}

// AdminUpdatePlan 管理员更新套餐
func (s *BillingService) AdminUpdatePlan(ctx context.Context, req *pb.AdminUpdatePlanRequest) (*pb.AdminUpdatePlanResponse, error) {
	plan, err := s.planService.AdminUpdatePlan(ctx, &dto.UpdatePlanRequest{
		ID:           mustParseUUID(req.Id),
		Name:         req.Name,
		Description:  req.Description,
		Details:      req.Details,
		Price:        req.Price,
		BillingCycle: req.BillingCycle,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AdminUpdatePlanResponse{
		Header: newHeader(ctx),
		Plan:   toPBPlan(plan),
	}, nil
}

// AdminTogglePlanStatus 管理员切换套餐状态
func (s *BillingService) AdminTogglePlanStatus(ctx context.Context, req *pb.AdminTogglePlanStatusRequest) (*pb.AdminTogglePlanStatusResponse, error) {
	if err := s.planService.AdminTogglePlanStatus(ctx, &dto.TogglePlanStatusRequest{
		ID:     mustParseUUID(req.Id),
		Status: req.Status,
	}); err != nil {
		return nil, err
	}

	return &pb.AdminTogglePlanStatusResponse{
		Header: newHeader(ctx),
	}, nil
}

// AdminListUserPlans 管理员查询所有用户套餐
func (s *BillingService) AdminListUserPlans(ctx context.Context, req *pb.AdminListUserPlansRequest) (*pb.AdminListUserPlansResponse, error) {
	page := req.Pagination.GetPage()
	pageSize := req.Pagination.GetPageSize()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 解析 user_ids
	userIDs := make([]uuid.UUID, 0, len(req.UserIds))
	for _, uid := range req.UserIds {
		if id, err := uuid.Parse(uid); err == nil {
			userIDs = append(userIDs, id)
		}
	}

	userPlans, total, err := s.planService.AdminListUserPlans(ctx, userIDs, page, pageSize)
	if err != nil {
		return nil, err
	}

	pbUserPlans := make([]*pb.UserPlan, 0, len(userPlans))
	for _, up := range userPlans {
		pbUserPlans = append(pbUserPlans, toPBAdminUserPlan(up))
	}

	return &pb.AdminListUserPlansResponse{
		Header:    newHeader(ctx),
		UserPlans: pbUserPlans,
		Pagination: &pb.PaginationResponse{
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	}, nil
}

// AdminTrialPlan 管理员开通试用
func (s *BillingService) AdminTrialPlan(ctx context.Context, req *pb.AdminTrialPlanRequest) (*pb.AdminTrialPlanResponse, error) {
	svcReq := &dto.TrialPlanRequest{
		UserID: mustParseUUID(req.UserId),
		PlanID: mustParseUUID(req.PlanId),
	}

	if req.StartedAt != "" {
		t, err := time.Parse("2006-01-02", req.StartedAt)
		if err == nil {
			svcReq.StartedAt = &t
		}
	}
	if req.ExpireAt != "" {
		t, err := time.Parse("2006-01-02", req.ExpireAt)
		if err == nil {
			svcReq.ExpireAt = &t
		}
	}

	userPlan, err := s.planService.AdminTrialPlan(ctx, svcReq)
	if err != nil {
		return nil, err
	}

	return &pb.AdminTrialPlanResponse{
		Header:   newHeader(ctx),
		UserPlan: toPBUserPlanWithModel(userPlan, svcReq.UserID),
	}, nil
}

// AdminCancelPlan 管理员取消用户套餐
func (s *BillingService) AdminCancelPlan(ctx context.Context, req *pb.AdminCancelPlanRequest) (*pb.AdminCancelPlanResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.ErrInvalidParamUserID
	}

	if err := s.planService.AdminCancelPlan(ctx, userID); err != nil {
		return nil, err
	}

	return &pb.AdminCancelPlanResponse{
		Header: newHeader(ctx),
	}, nil
}

// toPBPlan 转换为 protobuf Plan
func toPBPlan(p *dto.PlanInfo) *pb.Plan {
	return &pb.Plan{
		Id:           p.ID.String(),
		Name:         p.Name,
		Description:  p.Description,
		Details:      p.Details,
		Price:        p.Price,
		BillingCycle: p.BillingCycle,
		Status:       p.Status,
	}
}

// toPBUserPlan 用户套餐转换
func toPBUserPlan(up *dto.UserPlanInfo) *pb.UserPlan {
	return &pb.UserPlan{
		Id:         up.ID,
		PlanId:     up.PlanID,
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt.Format("2006-01-02"),
		ExpireAt:   up.ExpireAt.Format("2006-01-02"),
		Status:     up.Status,
		SourceType: pb.PlanSourceType(up.SourceType),
	}
}

// toPBUserPlanWithModel 使用 model 对象转换
func toPBUserPlanWithModel(up *model.UserPlan, userID uuid.UUID) *pb.UserPlan {
	return &pb.UserPlan{
		Id:         up.ID.String(),
		UserId:     userID.String(),
		PlanId:     up.PlanID.String(),
		StartedAt:  up.StartedAt.Format("2006-01-02"),
		ExpireAt:   up.ExpireAt.Format("2006-01-02"),
		Status:     up.Status,
		SourceType: pb.PlanSourceType(up.SourceType),
	}
}

// toPBAdminUserPlan 管理员用户套餐转换
func toPBAdminUserPlan(up *dto.AdminUserPlanInfo) *pb.UserPlan {
	return &pb.UserPlan{
		Id:         up.ID.String(),
		UserId:     up.UserID.String(),
		PlanId:     up.PlanID.String(),
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt.Format("2006-01-02"),
		ExpireAt:   up.ExpireAt.Format("2006-01-02"),
		Status:     up.Status,
		CreatedAt:  up.CreatedAt.Format(time.RFC3339),
		Price:      up.Price,
		TotalPaid:  up.TotalPaid,
		SourceType: pb.PlanSourceType(up.SourceType),
	}
}

// mustParseUUID 解析 UUID
func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func toPBPlatformRevenueYearOverYear(statistics *dto.PlatformRevenueYearOverYear) *pb.PlatformRevenueYearOverYear {
	if statistics == nil {
		return nil
	}

	return &pb.PlatformRevenueYearOverYear{
		Period:              statistics.Period,
		CurrentRevenue:      statistics.CurrentRevenue,
		LastYearRevenue:     statistics.LastYearRevenue,
		YearOverYearPercent: statistics.YearOverYearPercent,
	}
}

func toPBPlatformRevenuePeriodOverPeriod(statistics *dto.PlatformRevenuePeriodOverPeriod) *pb.PlatformRevenuePeriodOverPeriod {
	if statistics == nil {
		return nil
	}

	return &pb.PlatformRevenuePeriodOverPeriod{
		Period:                  statistics.Period,
		CurrentRevenue:          statistics.CurrentRevenue,
		PreviousRevenue:         statistics.PreviousRevenue,
		PeriodOverPeriodPercent: statistics.PeriodOverPeriodPercent,
	}
}

func toPBPlatformRevenueTrend(statistics *dto.PlatformRevenueTrend) *pb.PlatformRevenueTrend {
	if statistics == nil {
		return nil
	}

	trend := make([]*pb.RevenueTrendPoint, 0, len(statistics.Trend))
	for _, point := range statistics.Trend {
		if point == nil {
			continue
		}
		trend = append(trend, &pb.RevenueTrendPoint{
			Date:    point.Date,
			Revenue: point.Revenue,
		})
	}

	return &pb.PlatformRevenueTrend{
		Period: statistics.Period,
		Trend:  trend,
	}
}
