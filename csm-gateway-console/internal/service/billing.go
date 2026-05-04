package service

import (
	"context"
	"fmt"
	"time"

	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"csm-common/utils"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"go.uber.org/zap"
)

// BillingService 计费服务
type BillingService struct {
	timeout time.Duration
}

// NewBillingService 创建计费服务
func NewBillingService() *BillingService {
	return &BillingService{
		timeout: 30 * time.Second,
	}
}

func (s *BillingService) getClients() *client.Clients { return client.GetClients() }
func (s *BillingService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// GetBalance 查询余额
func (s *BillingService) GetBalance(ctx context.Context, userID string) (*dto.BalanceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetBalance(ctx, &pb.GetBalanceRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	return dto.ToBalanceResponse(resp.Balance), nil
}

// GetBalanceDetail 查询余额详情
func (s *BillingService) GetBalanceDetail(ctx context.Context, userID string) (*dto.BalanceDetailResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetBalanceDetail(ctx, &pb.GetBalanceDetailRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	return dto.ToBalanceDetailResponse(resp.Detail), nil
}

// CreateOrder 创建订单
func (s *BillingService) CreateOrder(ctx context.Context, userID string, req *dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的元字符串转换为分
	amountFen, err := utils.ParseYuan(req.Amount)
	if err != nil {
		return nil, err
	}

	resp, err := s.getClients().BillingService.CreateOrder(ctx, &pb.CreateOrderRequest{
		UserId:      userID,
		Amount:      amountFen,
		OrderType:   req.OrderType,
		ProductType: req.ProductType,
		ProductId:   req.ProductID,
		Description: req.Description,
		ExternalId:  req.ExternalID,
		ExpiredAt:   req.ExpiredAt,
	})
	if err != nil {
		return nil, err
	}
	return dto.ToOrderResponse(resp.Order), nil
}

// GetOrder 查询订单
func (s *BillingService) GetOrder(ctx context.Context, userID string, orderNo string, orderID string) (*dto.OrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetOrder(ctx, &pb.GetOrderRequest{
		UserId:  userID,
		OrderNo: orderNo,
		OrderId: orderID,
	})
	if err != nil {
		return nil, err
	}
	return dto.ToOrderResponse(resp.Order), nil
}

// ListOrders 列出订单
func (s *BillingService) ListOrders(ctx context.Context, userID string, req *dto.ListOrdersRequest) ([]*dto.OrderResponse, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 解析时间参数
	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, nil, err
	}

	pbReq := &pb.ListOrdersRequest{
		UserId: userID,
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Status:    req.Status,
		OrderType: req.OrderType,
	}
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.ListOrders(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	orders := dto.ToOrderResponseList(resp.Orders)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return orders, pagination, nil
}

// PayOrder 支付订单
func (s *BillingService) PayOrder(ctx context.Context, userID string, req *dto.PayOrderRequest) (*dto.PayOrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	clients := s.getClients()
	billingService := clients.BillingService
	resp, err := billingService.PayOrder(ctx, &pb.PayOrderRequest{
		UserId:        userID,
		OrderNo:       req.OrderNo,
		PaymentMethod: req.PaymentMethod,
		TransactionNo: req.TransactionNo,
	})
	if err != nil {
		return nil, err
	}
	defer s.notifyRecharge(ctx, userID, req.OrderNo)

	return dto.ToPayOrderResponse(resp.Order, resp.Balance), nil
}

// notifyRecharge 发送充值通知
func (s *BillingService) notifyRecharge(ctx context.Context, userID, orderNo string) {
	log.GetLogger().Info("user payed, send msg to system bot")
	clients := s.getClients()
	// 获取订单详情，如果为用户充值，则进行 tg 通知
	cs, err := clients.NotifyService.GetRandomAvailableSystemBot(ctx, &pb.GetRandomAvailableSystemBotRequest{})
	if err != nil {
		return
	}

	botId := cs.GetCustomerService().Id
	// 获取用户余额详情
	billingService := clients.BillingService
	balance, err := billingService.GetBalance(ctx, &pb.GetBalanceRequest{UserId: userID})
	if err != nil {
		return
	}
	getBalance := balance.GetBalance()
	userInfo, err := clients.UserService.GetUserByUserId(ctx, &pb.GetUserByUserIdRequest{UserId: userID})
	if err != nil {
		return
	}
	order, err := billingService.GetOrder(ctx, &pb.GetOrderRequest{
		UserId:  userID,
		OrderNo: orderNo,
	})
	if err != nil {
		return
	}
	msg, err := clients.NotifyService.SendSystemMsg(ctx, &pb.SendSystemMsgRequest{
		Message:      "",
		TemplateType: "user_recharge",
		Variables: map[string]string{
			"Username":       userInfo.GetUser().Username,
			"UserId":         getBalance.UserId,
			"Amount":         utils.FormatYuan(order.GetOrder().Amount),
			"Balance":        utils.FormatYuan(getBalance.Balance),
			"CreditLimit":    utils.FormatYuan(getBalance.CreditLimit),
			"ConsumedCredit": utils.FormatYuan(getBalance.ConsumedCredit),
			"AvailableFunds": utils.FormatYuan(getBalance.AvailableFunds),
		},
		Type:  "system",
		BotId: botId,
	})
	if err != nil {
		return
	}
	log.GetLogger().InfoF("send system bot msg id: %s", msg.GetTaskId())
}

// CancelOrder 取消订单
func (s *BillingService) CancelOrder(ctx context.Context, userID string, orderNo string) (*dto.OrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.CancelOrder(ctx, &pb.CancelOrderRequest{
		UserId:  userID,
		OrderNo: orderNo,
	})
	if err != nil {
		return nil, err
	}
	return dto.ToOrderResponse(resp.Order), nil
}

// RefundOrder 退款订单
func (s *BillingService) RefundOrder(ctx context.Context, userID string, req *dto.RefundOrderRequest) (*dto.RefundOrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的退款金额元字符串转换为分（可选，为空则全额退款）
	var refundAmountFen int64
	if req.RefundAmount != "" {
		var err error
		refundAmountFen, err = utils.ParseYuan(req.RefundAmount)
		if err != nil {
			return nil, err
		}
	}

	resp, err := s.getClients().BillingService.RefundOrder(ctx, &pb.RefundOrderRequest{
		UserId:       userID,
		OrderNo:      req.OrderNo,
		RefundAmount: refundAmountFen,
		Description:  req.Description,
		ExternalId:   req.ExternalID,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToRefundOrderResponse(resp.Order, resp.RefundRecord, resp.Balance), nil
}

// ConfirmRefund 管理员确认退款
func (s *BillingService) ConfirmRefund(ctx context.Context, req *dto.ConfirmRefundRequest) (*dto.RefundOrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.ConfirmRefund(ctx, &pb.ConfirmRefundRequest{
		RefundId: req.RefundID,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToRefundOrderResponse(resp.Order, resp.RefundRecord, resp.Balance), nil
}

// RejectRefund 管理员拒绝退款
func (s *BillingService) RejectRefund(ctx context.Context, req *dto.RejectRefundRequest) (*dto.RefundRecord, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.RejectRefund(ctx, &pb.RejectRefundRequest{
		RefundId: req.RefundID,
		Reason:   req.Reason,
	})
	if err != nil {
		return nil, err
	}

	return &dto.RefundRecord{
		RefundID:     resp.RefundRecord.Id,
		UserID:       resp.RefundRecord.UserId,
		OrderID:      resp.RefundRecord.OrderId,
		OrderNo:      resp.RefundRecord.OrderNo,
		RefundAmount: utils.FenToYuanString(resp.RefundRecord.RefundAmount),
		Description:  resp.RefundRecord.Description,
		Status:       resp.RefundRecord.Status,
		CreatedAt:    utils.UnixToStr(resp.RefundRecord.CreatedAt),
		ProcessedAt:  utils.UnixToStr(resp.RefundRecord.ProcessedAt),
	}, nil
}

// ListRefundRecords 查询退款记录列表
func (s *BillingService) ListRefundRecords(ctx context.Context, req *dto.ListRefundRecordsRequest) ([]*dto.RefundRecord, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 解析时间参数
	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, nil, err
	}

	pbReq := &pb.ListRefundRecordsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		UserId: req.UserID,
	}
	if req.Status != nil {
		pbReq.Status = *req.Status
	}
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.ListRefundRecords(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	records := dto.ToRefundRecordList(resp.RefundRecords)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return records, pagination, nil
}

// CreateDeduction 创建扣款记录
func (s *BillingService) CreateDeduction(ctx context.Context, userID string, req *dto.CreateDeductionRequest) (*dto.CreateDeductionResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的元字符串转换为分
	amountFen, err := utils.ParseYuan(req.Amount)
	if err != nil {
		return nil, err
	}

	resp, err := s.getClients().BillingService.CreateDeduction(ctx, &pb.CreateDeductionRequest{
		UserId:        userID,
		Amount:        amountFen,
		BusinessType:  req.BusinessType,
		ResourceId:    req.ResourceID,
		OrderNo:       req.OrderNo,
		Description:   req.Description,
		TransactionNo: req.TransactionNo,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToCreateDeductionResponse(resp.Deduction, resp.Balance), nil
}

// ListDeductions 查询扣款记录
func (s *BillingService) ListDeductions(ctx context.Context, userID string, req *dto.ListDeductionsRequest) ([]*dto.DeductionRecord, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 解析时间参数
	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, nil, err
	}

	pbReq := &pb.ListDeductionsRequest{
		UserId: userID,
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		BusinessType: req.BusinessType,
	}
	if req.Status != nil {
		pbReq.Status = *req.Status
	}
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.ListDeductions(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	deductions := dto.ToDeductionRecordList(resp.Deductions)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return deductions, pagination, nil
}

// ListTransactions 查询交易流水
func (s *BillingService) ListTransactions(ctx context.Context, userID string, req *dto.ListTransactionsRequest) ([]*dto.Transaction, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 解析时间参数
	startTime, err := req.GetStartTimeUnix()
	if err != nil {
		return nil, nil, err
	}
	endTime, err := req.GetEndTimeUnix()
	if err != nil {
		return nil, nil, err
	}

	pbReq := &pb.ListTransactionsRequest{
		UserId: userID,
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Type: req.Type,
	}
	if req.Status != nil {
		pbReq.Status = *req.Status
	}
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.ListTransactions(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	transactions := dto.ToTransactionList(resp.Transactions)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return transactions, pagination, nil
}

// ========== 管理员接口 ==========

// AdminGetUserBalance 管理员查看用户余额
func (s *BillingService) AdminGetUserBalance(ctx context.Context, req *dto.AdminGetUserBalanceRequest) (*dto.BalanceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.AdminGetUserBalance(ctx, &pb.AdminGetUserBalanceRequest{
		UserId: req.UserID,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToBalanceResponse(resp.Balance), nil
}

// AdminListBalance 管理员查看所有用户余额列表
func (s *BillingService) AdminListBalance(ctx context.Context, req *dto.AdminListBalanceRequest) ([]*dto.UserBalanceInfo, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 1. 先查询用户列表（使用分页）
	usersResp, err := s.getClients().UserService.ListUsers(ctx, &pb.ListUsersRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		UserId: req.UserId,
	})
	if err != nil {
		return nil, nil, err
	}

	// 如果没有用户，直接返回空结果
	if len(usersResp.Users) == 0 {
		return []*dto.UserBalanceInfo{}, &dto.PaginationResponse{
			Total:    int64(usersResp.Pagination.GetTotal()),
			Page:     int64(req.Page),
			PageSize: int64(req.PageSize),
		}, nil
	}

	// 2. 提取用户 ID 列表
	userIds := make([]string, len(usersResp.Users))
	for i, u := range usersResp.Users {
		userIds[i] = u.Id
	}

	// 3. 查询这些用户的余额
	var resp *pb.AdminListBalanceResponse
	if req.InsufficientBalance {
		// 筛选余额不足的用户
		resp, err = s.getClients().BillingService.AdminListBalance(ctx, &pb.AdminListBalanceRequest{
			Pagination: &pb.PaginationRequest{
				Page:     1,
				PageSize: 1000,
			},
			UserIds:             userIds,
			InsufficientBalance: true,
		})
	} else {
		// 查询所有用户的余额
		resp, err = s.getClients().BillingService.AdminListBalance(ctx, &pb.AdminListBalanceRequest{
			Pagination: &pb.PaginationRequest{
				Page:     1,
				PageSize: 1000,
			},
			UserIds: userIds,
		})
	}

	if err != nil {
		return nil, nil, err
	}

	// 4. 构建用户ID到余额信息的映射
	balanceMap := make(map[string]*pb.UserBalanceInfo, len(resp.Balances))
	for _, b := range resp.Balances {
		balanceMap[b.UserId] = b
	}

	// 5. 组装结果
	balances := make([]*dto.UserBalanceInfo, 0, len(usersResp.Users))
	for _, u := range usersResp.Users {
		b := balanceMap[u.Id]
		info := &dto.UserBalanceInfo{
			UserName: u.Username,
			UserID:   u.Id,
			Currency: "CNY",
		}
		if b != nil {
			info.Balance = utils.FenToYuanString(b.Balance)
			info.FreezeAmount = utils.FenToYuanString(b.FrozenBalance)
			info.Currency = b.Currency
			info.CreditLimit = utils.FenToYuanString(b.CreditLimit)
			info.ConsumedCredit = utils.FenToYuanString(b.ConsumedCredit)
			info.AvailableFunds = utils.FenToYuanString(b.AvailableFunds)
			info.AlertThreshold = utils.FenToYuanString(b.AlertThreshold)
			info.AccountStatus = getAccountStatusText(b.AccountStatus)
			info.CreatedAt = utils.UnixToStr(b.CreatedAt)
			info.UpdatedAt = utils.UnixToStr(b.UpdatedAt)
		} else {
			// 没有余额记录的用户，余额置为0.00
			info.Balance = "0.00"
			info.FreezeAmount = "0.00"
			info.CreditLimit = "0.00"
			info.ConsumedCredit = "0.00"
			info.AvailableFunds = "0.00"
			info.AccountStatus = "normal"
		}
		balances = append(balances, info)
	}

	return balances, &dto.PaginationResponse{
		Total:    int64(usersResp.Pagination.GetTotal()),
		Page:     int64(req.Page),
		PageSize: int64(req.PageSize),
	}, nil
}

// getAccountStatusText 账户状态转换
func getAccountStatusText(status int32) string {
	switch status {
	case 0:
		return "normal"
	case 1:
		return "balance_warning"
	case 2:
		return "credit_warning"
	case 3:
		return "overdue_suspended"
	default:
		return "normal"
	}
}

// GetCreditInsufficientUsers 获取信用额度不足的用户列表（支持分页）
func (s *BillingService) GetCreditInsufficientUsers(ctx context.Context, req *dto.GetCreditInsufficientUsersRequest) ([]*dto.CreditInsufficientUser, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	page := req.Page
	pageSize := req.PageSize

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 100
	}

	resp, err := s.getClients().BillingService.GetCreditInsufficientUsers(ctx, &pb.GetCreditInsufficientUsersRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, 0, err
	}

	return dto.ToCreditInsufficientUserList(resp.Users), resp.Pagination.GetTotal(), nil
}

// ManualCheckAndNotifyCreditWarning 手动检查信用额度不足用户并发送站内信（分页发送，防止漏发）
func (s *BillingService) ManualCheckAndNotifyCreditWarning(ctx context.Context) (*dto.ManualCreditWarningResponse, error) {
	const pageSize int32 = 100 // 每页处理 100 个用户

	response := &dto.ManualCreditWarningResponse{
		FoundUsers:       0,
		Notified:         0,
		NotificationSent: false,
	}

	// 分页查询所有用户
	page := int32(1)
	totalNotified := int32(0)
	totalFound := int64(0)

	for {
		// 获取当前页的用户列表
		users, total, err := s.GetCreditInsufficientUsers(ctx, &dto.GetCreditInsufficientUsersRequest{
			Page:     page,
			PageSize: pageSize,
		})
		if err != nil {
			return nil, err
		}

		// 第一次查询时记录总数
		if page == 1 {
			totalFound = total
			response.FoundUsers = int32(total)
		}

		if len(users) == 0 {
			break
		}

		// 提取用户 ID 列表
		userIDs := make([]string, 0, len(users))
		for _, u := range users {
			userIDs = append(userIDs, u.UserID)
		}

		// 发送站内信
		notifyResp, err := s.sendCreditWarningNotification(ctx, userIDs, users)
		if err != nil {
			log.GetLogger().Error("Failed to send credit warning notification",
				zap.Int("page", int(page)),
				zap.Error(err))
			return nil, err
		}

		if notifyResp != nil {
			totalNotified += int32(notifyResp.TotalSent)
			response.NotificationSent = true
			response.MessageID = notifyResp.MessageId
		}

		// 如果当前页数量小于 pageSize，说明已经是最后一页
		if int32(len(users)) < pageSize {
			break
		}

		// 继续查询下一页
		page++
	}

	response.Notified = totalNotified
	log.GetLogger().Info("Manual credit warning check completed",
		zap.Int64("totalFound", totalFound),
		zap.Int32("totalNotified", totalNotified))

	return response, nil
}

// CreditWarningMessageTitle 信用预警站内信标题
const CreditWarningMessageTitle = "【系统通知】可用额度不足提醒"

// 使用反引号保留换行格式，占位符对应你的逻辑
const creditWarningMessageTemplate = `
🔔 【信用预警】账户欠费风险提醒

尊敬的用户，您的账户可用额度已不足，请及时充值以确保服务正常使用。

📍 账户信息
    账户 ID：%s

💰 余额明细
    实际余额：￥%s
    可用资金：￥%s (含信用)

🛡️ 信用额度
    信用上限：￥%s
    已用信用：￥%s
    当前负债：￥%s

如有疑问，请联系平台客服。`

// 使用反引号保留换行格式，占位符对应你的逻辑
const planSubscribeMessageTemplate = `
【订阅成功】您已成功开通 %s 套餐

正文：

尊敬的 %s，您好！

恭喜您，您的 %s 套餐已成功开通并即时生效。感谢您选择我们的一站式云资源管理平台！

您的账号现已解锁全部核心功能权益，包括但不限于 CDN全球加速、智能DNS解析（Zone）、云数据库托管等。无论您使用自有云账号还是官方云账号，现在都可以开始进行资源的统一纳管与高效调度了。

套餐概览：
套餐名称：%s
套餐价格：%s / %d月
生效时间：%s
到期时间：%s


如果您在配置过程中有任何疑问，我们的 7x24 小时专属技术支持团队随时为您服务。

祝您使用愉快！
`

// sendPlanNotification 发送套餐通知（站内信+邮件）- 公共方法
func (s *BillingService) sendPlanNotification(ctx context.Context, userId string, userPlan *dto.UserPlanInfo, action string) {
	// 获取用户信息
	user, err := s.getClients().UserService.GetUserByUserId(ctx, &pb.GetUserByUserIdRequest{UserId: userId})
	if err != nil {
		log.GetLogger().Warn("get user info failed", zap.String("err", err.Error()))
		return
	}
	username := user.User.Username

	// 获取套餐信息
	plan, err := s.getClients().BillingService.GetPlan(ctx, &pb.GetPlanRequest{PlanId: userPlan.PlanID})
	if err != nil {
		log.GetLogger().Warn("get plan info failed", zap.String("err", err.Error()))
		return
	}

	name := plan.Plan.Name
	price := plan.Plan.Price
	cycle := plan.Plan.BillingCycle
	yuan := utils.FormatYuan(price)
	startedAt := userPlan.StartedAt
	expireAt := userPlan.ExpireAt

	// 构建消息标题
	title := fmt.Sprintf("【套餐】%s通知", action)

	// 根据动作类型选择模板和通知类型
	var messageTemplate string
	var notifyType enums.InternalMessageNotifyType
	var templateType enums.TemplateType
	switch action {
	case "订阅":
		messageTemplate = planSubscribeMessageTemplate
		notifyType = enums.InternalMessagePlanSubscribe
		templateType = enums.TemplatePlanPurchaseType
	case "续费":
		// 续费使用相同的模板，只需修改标题
		messageTemplate = planSubscribeMessageTemplate
		notifyType = enums.InternalMessagePlanSubscribe
		templateType = enums.TemplatePlanRenewType
	default:
		log.GetLogger().Warn("unknown action type", zap.String("action", action))
		return
	}

	// 构建消息内容
	content := fmt.Sprintf(messageTemplate, name, username, name, name, yuan, cycle, startedAt, expireAt)

	// 发送站内信
	notify := s.getClients().NotifyService
	message, err := notify.BatchSendInternalMessage(ctx, &pb.BatchSendInternalMessageRequest{
		UserIds:     []string{userId},
		Title:       title,
		Content:     content,
		NotifyType:  string(notifyType),
		ReceiveType: string(enums.InternalMessageReceiveUsers),
		SenderRole:  string(enums.RoleTypeSystem),
	})
	if err != nil {
		log.GetLogger().Warn("send plan internal message failed", zap.String("err", err.Error()))
		return
	}
	log.GetLogger().InfoF("send plan internal message: %s", message.MessageId)

	// 发送邮件
	notify.SendEmail(ctx, &pb.SendEmailRequest{
		UserId:       userId,
		Email:        user.User.Email,
		TemplateType: templateType.String(),
		Variables: map[string]string{
			"PackageName":  name,
			"Username":     username,
			"Price":        yuan,
			"BillingCycle": string(cycle),
			"StartTime":    startedAt,
			"EndTime":      expireAt,
		},
	})
}

// sendCreditWarningNotification 发送信用额度预警站内信
func (s *BillingService) sendCreditWarningNotification(ctx context.Context, userIDs []string, users []*dto.CreditInsufficientUser) (*pb.BatchSendInternalMessageResponse, error) {
	notifySvc := NewNotifyService()

	if len(users) > 0 {
		for i, u := range users {

			balance := utils.FormatYuan(u.Balance)
			availableFunds := utils.FormatYuan(u.AvailableFunds)
			limit := utils.FormatYuan(u.CreditLimit)
			consumed := utils.FormatYuan(u.ConsumedCredit)
			var debt int64 = 0
			if u.ConsumedCredit > u.CreditLimit {
				debt = u.ConsumedCredit - u.CreditLimit
			}
			debtF := utils.FormatYuan(debt)

			content := fmt.Sprintf(creditWarningMessageTemplate, u.UserID, balance, availableFunds, limit, consumed, debtF)

			_, err := notifySvc.BatchSendInternalMessage(ctx, dto.BatchSendInternalMessageRequest{
				BatchSendParams: dto.BatchSendParams{
					ReceiveType: enums.InternalMessageReceiveUsers,
					UserIDs:     []string{u.UserID},
				},
				Title:      CreditWarningMessageTitle,
				Content:    content,
				NotifyType: enums.InternalMessageCreditWarning,
			})
			if err != nil {
				log.GetLogger().Error("Failed to send credit warning notification",
					zap.Int("index", i),
					zap.Error(err))
				continue
			}
		}
	}

	return &pb.BatchSendInternalMessageResponse{
		TotalSent: int64(len(userIDs)),
	}, nil
}

// AdminAddBalance 管理员加余额（系统充值）
func (s *BillingService) AdminAddBalance(ctx context.Context, req *dto.AdminAddBalanceRequest) (*dto.OrderResponse, *dto.BalanceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的元字符串转换为分
	amountFen, err := utils.ParseYuan(req.Amount)
	if err != nil {
		return nil, nil, err
	}

	resp, err := s.getClients().BillingService.AdminAddBalance(ctx, &pb.AdminAddBalanceRequest{
		UserId:      req.UserID,
		Amount:      amountFen,
		ExternalId:  req.ExternalID,
		Description: req.Description,
	})
	if err != nil {
		return nil, nil, err
	}

	order := dto.ToOrderResponse(resp.Order)
	balance := dto.ToBalanceResponse(resp.Balance)
	return order, balance, nil
}

// AdminDeductBalance 管理员扣款（系统扣费）
func (s *BillingService) AdminDeductBalance(ctx context.Context, req *dto.AdminDeductBalanceRequest) (*dto.OrderResponse, *dto.BalanceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的元字符串转换为分
	amountFen, err := utils.ParseYuan(req.Amount)
	if err != nil {
		return nil, nil, err
	}

	resp, err := s.getClients().BillingService.AdminDeductBalance(ctx, &pb.AdminDeductBalanceRequest{
		UserId:      req.UserID,
		Amount:      amountFen,
		OrderNo:     req.OrderNo,
		Description: req.Description,
	})
	if err != nil {
		return nil, nil, err
	}

	order := dto.ToOrderResponse(resp.Order)
	balance := dto.ToBalanceResponse(resp.Balance)
	return order, balance, nil
}

// AdminUpdateCreditConfig 管理员调整用户信用额度和告警阈值
func (s *BillingService) AdminUpdateCreditConfig(ctx context.Context, req *dto.AdminUpdateCreditConfigRequest) (*dto.BalanceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.AdminUpdateCreditConfigRequest{
		UserId: req.UserID,
	}

	// 信用额度可选，传入则转换
	if req.CreditLimit != "" {
		creditLimitFen, err := utils.ParseYuan(req.CreditLimit)
		if err != nil {
			return nil, errorx.InvalidParam("invalid creditLimit format: %v", err)
		}
		pbReq.CreditLimit = creditLimitFen
	}

	// 告警阈值可选，传入则转换
	if req.AlertThreshold != "" {
		alertThresholdFen, err := utils.ParseYuan(req.AlertThreshold)
		if err != nil {
			return nil, errorx.InvalidParam("invalid alertThreshold format: %v", err)
		}
		pbReq.AlertThreshold = alertThresholdFen
	}

	resp, err := s.getClients().BillingService.AdminUpdateCreditConfig(ctx, pbReq)
	if err != nil {
		return nil, err
	}

	return dto.ToBalanceResponse(resp.Balance), nil
}

// AdminListTransactions 管理员查看交易流水（支持按用户筛选）
func (s *BillingService) AdminListTransactions(ctx context.Context, req *dto.AdminListTransactionsRequest) ([]*dto.Transaction, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.AdminListTransactionsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Type:   req.Type,
		Status: req.Status,
	}

	if req.UserID != "" {
		pbReq.UserId = req.UserID
	}

	if req.StartTime != "" {
		if startTime, err := utils.ParseDateToUnix(req.StartTime); err == nil {
			pbReq.TimeRange = &pb.TimeRange{StartTime: startTime}
		}
	}
	if req.EndTime != "" {
		if endTime, err := utils.ParseDateToUnix(req.EndTime); err == nil {
			if pbReq.TimeRange == nil {
				pbReq.TimeRange = &pb.TimeRange{}
			}
			pbReq.TimeRange.EndTime = endTime
		}
	}

	resp, err := s.getClients().BillingService.AdminListTransactions(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	transactions := dto.ToTransactionList(resp.Transactions)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return transactions, pagination, nil
}

// GetPlatformRevenueYearOverYear 获取平台收入同比
func (s *BillingService) GetPlatformRevenueYearOverYear(ctx context.Context, req *dto.GetPlatformRevenueYearOverYearRequest) (*dto.PlatformRevenueYearOverYearResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetPlatformRevenueYearOverYear(ctx, &pb.GetPlatformRevenueYearOverYearRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToPlatformRevenueYearOverYearResponse(resp.Statistics), nil
}

// GetPlatformRevenuePeriodOverPeriod 获取平台收入环比
func (s *BillingService) GetPlatformRevenuePeriodOverPeriod(ctx context.Context, req *dto.GetPlatformRevenuePeriodOverPeriodRequest) (*dto.PlatformRevenuePeriodOverPeriodResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetPlatformRevenuePeriodOverPeriod(ctx, &pb.GetPlatformRevenuePeriodOverPeriodRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToPlatformRevenuePeriodOverPeriodResponse(resp.Statistics), nil
}

// GetPlatformRevenueTrend 获取平台收入趋势
func (s *BillingService) GetPlatformRevenueTrend(ctx context.Context, req *dto.GetPlatformRevenueTrendRequest) (*dto.PlatformRevenueTrendResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetPlatformRevenueTrend(ctx, &pb.GetPlatformRevenueTrendRequest{
		Period: req.Period,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToPlatformRevenueTrendResponse(resp.Statistics), nil
}

// ========== 提现接口 ==========

// CreateWithdrawal 用户发起提现申请
func (s *BillingService) CreateWithdrawal(ctx context.Context, userID string, req *dto.CreateWithdrawalRequest) (*dto.CreateWithdrawalResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 将前端传入的元字符串转换为分
	amountFen, err := utils.ParseYuan(req.Amount)
	if err != nil {
		return nil, err
	}

	resp, err := s.getClients().BillingService.CreateWithdrawal(ctx, &pb.CreateWithdrawalRequest{
		UserId:        userID,
		Amount:        amountFen,
		PaymentMethod: req.PaymentMethod,
		AccountInfo:   req.AccountInfo,
		Description:   req.Description,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToCreateWithdrawalResponse(resp.Withdrawal, resp.Balance), nil
}

// ListWithdrawals 用户查询提现记录
func (s *BillingService) ListWithdrawals(ctx context.Context, userID string, req *dto.ListWithdrawalsRequest) ([]*dto.WithdrawalRecord, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.ListWithdrawalsRequest{
		UserId: userID,
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}

	if req.Status != nil {
		pbReq.Status = *req.Status
	}

	startTime, _ := req.GetStartTimeUnix()
	endTime, _ := req.GetEndTimeUnix()
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.ListWithdrawals(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	withdrawals := dto.ToWithdrawalRecordList(resp.Withdrawals)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return withdrawals, pagination, nil
}

// AdminListWithdrawals 管理员查询提现记录
func (s *BillingService) AdminListWithdrawals(ctx context.Context, req *dto.AdminListWithdrawalsRequest) ([]*dto.WithdrawalRecord, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.AdminListWithdrawalsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
	}

	if req.UserID != "" {
		pbReq.UserId = req.UserID
	}

	if req.Status != nil {
		pbReq.Status = *req.Status
	}

	startTime, _ := req.GetStartTimeUnix()
	endTime, _ := req.GetEndTimeUnix()
	if startTime > 0 || endTime > 0 {
		pbReq.TimeRange = &pb.TimeRange{
			StartTime: startTime,
			EndTime:   endTime,
		}
	}

	resp, err := s.getClients().BillingService.AdminListWithdrawals(ctx, pbReq)
	if err != nil {
		return nil, nil, err
	}

	withdrawals := dto.ToWithdrawalRecordList(resp.Withdrawals)
	pagination := &dto.PaginationResponse{
		Total:    resp.Pagination.Total,
		Page:     int64(resp.Pagination.Page),
		PageSize: int64(resp.Pagination.PageSize),
	}
	return withdrawals, pagination, nil
}

// AdminProcessWithdrawal 管理员处理提现申请
func (s *BillingService) AdminProcessWithdrawal(ctx context.Context, req *dto.AdminProcessWithdrawalRequest) (*dto.AdminProcessWithdrawalResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.AdminProcessWithdrawal(ctx, &pb.AdminProcessWithdrawalRequest{
		WithdrawalId: req.WithdrawalID,
		Approved:     req.Approved,
		Reason:       req.Reason,
	})
	if err != nil {
		return nil, err
	}

	return dto.ToAdminProcessWithdrawalResponse(resp.Withdrawal, resp.Balance), nil
}

// ========== 套餐管理 ==========

// ListPlans 查询所有上架的套餐
func (s *BillingService) ListPlans(ctx context.Context) ([]*dto.PlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.ListPlans(ctx, &pb.ListPlansRequest{})
	if err != nil {
		return nil, err
	}

	plans := make([]*dto.PlanInfo, 0, len(resp.Plans))
	for _, p := range resp.Plans {
		plans = append(plans, &dto.PlanInfo{
			ID:           p.Id,
			Name:         p.Name,
			Description:  p.Description,
			Details:      p.Details,
			Price:        utils.FormatYuan(p.Price),
			BillingCycle: p.BillingCycle,
			Status:       p.Status,
		})
	}
	return plans, nil
}

// GetUserPlan 查询用户当前套餐
func (s *BillingService) GetUserPlan(ctx context.Context, userID string) (*dto.UserPlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.GetUserPlan(ctx, &pb.GetUserPlanRequest{UserId: userID})
	if err != nil {
		return nil, err
	}

	up := resp.UserPlan
	return &dto.UserPlanInfo{
		ID:         up.Id,
		PlanID:     up.PlanId,
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt,
		ExpireAt:   up.ExpireAt,
		Status:     up.Status,
		SourceType: int32(up.SourceType),
	}, nil
}

// SubscribePlan 用户开通套餐
func (s *BillingService) SubscribePlan(ctx context.Context, userID string, req *dto.SubscribePlanRequest) (*dto.UserPlanInfo, *dto.BalanceResponse, *dto.OrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.SubscribePlan(ctx, &pb.SubscribePlanRequest{
		UserId: userID,
		PlanId: req.PlanID,
		Months: req.Months,
	})
	if err != nil {
		return nil, nil, nil, err
	}

	up := resp.UserPlan

	info := &dto.UserPlanInfo{
		ID:         up.Id,
		PlanID:     up.PlanId,
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt,
		ExpireAt:   up.ExpireAt,
		Status:     up.Status,
		SourceType: int32(up.SourceType),
	}
	// 发送通知（站内信+邮件）
	go s.sendPlanNotification(context.Background(), userID, info, "订阅")
	return info, dto.ToBalanceResponse(resp.Balance), dto.ToOrderResponse(resp.Order), nil
}

// RenewPlan 用户续费套餐
func (s *BillingService) RenewPlan(ctx context.Context, userID string, req *dto.RenewPlanRequest) (*dto.UserPlanInfo, *dto.BalanceResponse, *dto.OrderResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.RenewPlan(ctx, &pb.RenewPlanRequest{
		UserId: userID,
		Months: req.Months,
	})
	if err != nil {
		return nil, nil, nil, err
	}

	up := resp.UserPlan
	info := &dto.UserPlanInfo{
		ID:         up.Id,
		PlanID:     up.PlanId,
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt,
		ExpireAt:   up.ExpireAt,
		Status:     up.Status,
		SourceType: int32(up.SourceType),
	}
	// 发送通知（站内信+邮件）
	go s.sendPlanNotification(context.Background(), userID, info, "续费")
	return info, dto.ToBalanceResponse(resp.Balance), dto.ToOrderResponse(resp.Order), nil
}

// AdminListPlans 管理员查询所有套餐
func (s *BillingService) AdminListPlans(ctx context.Context) ([]*dto.PlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.AdminListPlans(ctx, &pb.AdminListPlansRequest{})
	if err != nil {
		return nil, err
	}

	plans := make([]*dto.PlanInfo, 0, len(resp.Plans))
	for _, p := range resp.Plans {
		plans = append(plans, &dto.PlanInfo{
			ID:           p.Id,
			Name:         p.Name,
			Description:  p.Description,
			Details:      p.Details,
			Price:        utils.FormatYuan(p.Price),
			BillingCycle: p.BillingCycle,
			Status:       p.Status,
		})
	}
	return plans, nil
}

// AdminCreatePlan 管理员创建套餐
func (s *BillingService) AdminCreatePlan(ctx context.Context, req *dto.CreatePlanRequest) (*dto.PlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	priceFen, err := utils.ParseYuan(req.Price)
	if err != nil {
		return nil, errorx.InvalidParam("invalid price: %v", err)
	}

	resp, err := s.getClients().BillingService.AdminCreatePlan(ctx, &pb.AdminCreatePlanRequest{
		Name:         req.Name,
		Description:  req.Description,
		Details:      req.Details,
		Price:        priceFen,
		BillingCycle: req.BillingCycle,
		Status:       req.Status,
	})
	if err != nil {
		return nil, err
	}

	p := resp.Plan
	return &dto.PlanInfo{
		ID:           p.Id,
		Name:         p.Name,
		Description:  p.Description,
		Details:      p.Details,
		Price:        utils.FormatYuan(p.Price),
		BillingCycle: p.BillingCycle,
		Status:       p.Status,
	}, nil
}

// AdminUpdatePlan 管理员更新套餐
func (s *BillingService) AdminUpdatePlan(ctx context.Context, req *dto.UpdatePlanRequest) (*dto.PlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	priceFen, err := utils.ParseYuan(req.Price)
	if err != nil {
		return nil, errorx.InvalidParam("invalid price: %v", err)
	}

	resp, err := s.getClients().BillingService.AdminUpdatePlan(ctx, &pb.AdminUpdatePlanRequest{
		Id:           req.ID,
		Name:         req.Name,
		Description:  req.Description,
		Details:      req.Details,
		Price:        priceFen,
		BillingCycle: req.BillingCycle,
	})
	if err != nil {
		return nil, err
	}

	p := resp.Plan
	return &dto.PlanInfo{
		ID:           p.Id,
		Name:         p.Name,
		Description:  p.Description,
		Details:      p.Details,
		Price:        utils.FormatYuan(p.Price),
		BillingCycle: p.BillingCycle,
		Status:       p.Status,
	}, nil
}

// AdminTogglePlanStatus 管理员切换套餐状态
func (s *BillingService) AdminTogglePlanStatus(ctx context.Context, req *dto.TogglePlanStatusRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().BillingService.AdminTogglePlanStatus(ctx, &pb.AdminTogglePlanStatusRequest{
		Id:     req.ID,
		Status: req.Status,
	})
	return err
}

// AdminListUserPlans 管理员查询所有用户套餐
func (s *BillingService) AdminListUserPlans(ctx context.Context, req *dto.AdminListUserPlansRequest) ([]*dto.AdminUserPlanInfo, *dto.PaginationResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 1. 先查询用户列表（支持userName模糊匹配、userId筛选和分页）
	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	usersResp, err := s.getClients().UserService.ListUsers(ctx, &pb.ListUsersRequest{
		Pagination: &pb.PaginationRequest{
			Page:     page,
			PageSize: pageSize,
		},
		UserId:   req.UserId,   // 支持按userId筛选
		Username: req.Username, // 支持用户名模糊匹配
	})
	if err != nil {
		return nil, nil, err
	}

	// 如果没有用户，直接返回空结果
	if len(usersResp.Users) == 0 {
		return []*dto.AdminUserPlanInfo{}, &dto.PaginationResponse{
			Total:    int64(usersResp.Pagination.GetTotal()),
			Page:     int64(page),
			PageSize: int64(pageSize),
		}, nil
	}

	// 2. 提取用户 ID 列表
	userIDs := make([]string, len(usersResp.Users))
	userNameMap := make(map[string]string)
	for i, u := range usersResp.Users {
		userIDs[i] = u.Id
		userNameMap[u.Id] = u.Username
	}

	// 3. 用 userId 数组查询套餐（获取所有用户的套餐）
	planResp, err := s.getClients().BillingService.AdminListUserPlans(ctx, &pb.AdminListUserPlansRequest{
		Pagination: &pb.PaginationRequest{
			Page:     1,
			PageSize: 1000, // 获取所有套餐
		},
		UserIds: userIDs,
	})
	if err != nil {
		return nil, nil, err
	}

	// 4. 构建用户ID到套餐列表的映射
	userPlansMap := make(map[string][]*pb.UserPlan)
	for _, up := range planResp.UserPlans {
		userPlansMap[up.UserId] = append(userPlansMap[up.UserId], up)
	}

	// 5. 为每个用户构建结果（没有套餐的用户也会返回，套餐信息为空）
	plans := make([]*dto.AdminUserPlanInfo, 0, len(usersResp.Users))
	for _, user := range usersResp.Users {
		userPlans := userPlansMap[user.Id]

		// 如果用户没有套餐，返回一条空记录
		if len(userPlans) == 0 {
			plans = append(plans, &dto.AdminUserPlanInfo{
				UserID:   user.Id,
				UserName: user.Username,
			})
			continue
		}

		// 如果用户有套餐，为每个套餐返回一条记录
		for _, up := range userPlans {
			plans = append(plans, &dto.AdminUserPlanInfo{
				ID:         up.Id,
				UserID:     up.UserId,
				UserName:   userNameMap[up.UserId],
				PlanID:     up.PlanId,
				PlanName:   up.PlanName,
				StartedAt:  up.StartedAt,
				ExpireAt:   up.ExpireAt,
				Status:     up.Status,
				CreatedAt:  up.CreatedAt,
				Price:      utils.FormatYuan(up.Price),
				TotalPaid:  utils.FormatYuan(up.TotalPaid),
				SourceType: int32(up.SourceType),
			})
		}
	}

	return plans, &dto.PaginationResponse{
		Total:    int64(usersResp.Pagination.GetTotal()),
		Page:     int64(page),
		PageSize: int64(pageSize),
	}, nil
}

// AdminTrialPlan 管理员开通试用
func (s *BillingService) AdminTrialPlan(ctx context.Context, req *dto.TrialPlanRequest) (*dto.UserPlanInfo, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().BillingService.AdminTrialPlan(ctx, &pb.AdminTrialPlanRequest{
		UserId:    req.UserID,
		PlanId:    req.PlanID,
		StartedAt: req.StartedAt,
		ExpireAt:  req.ExpireAt,
	})
	if err != nil {
		return nil, err
	}

	up := resp.UserPlan
	return &dto.UserPlanInfo{
		ID:         up.Id,
		PlanID:     up.PlanId,
		PlanName:   up.PlanName,
		StartedAt:  up.StartedAt,
		ExpireAt:   up.ExpireAt,
		Status:     up.Status,
		SourceType: int32(up.SourceType),
	}, nil
}

// AdminCancelPlan 管理员取消用户套餐
func (s *BillingService) AdminCancelPlan(ctx context.Context, req *dto.CancelPlanRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().BillingService.AdminCancelPlan(ctx, &pb.AdminCancelPlanRequest{
		UserId: req.UserID,
	})
	return err
}
