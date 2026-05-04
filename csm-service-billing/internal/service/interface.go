package service

import (
	"context"
	"csm-common/enums"
	"time"

	"github.com/cloud-speed/csm-service-billing/internal/dto"
	"github.com/cloud-speed/csm-service-billing/internal/model"
	"github.com/google/uuid"
)

// OrderService 订单服务接口
// 所有金额相关的行为都抽象为订单操作
type OrderService interface {
	// ========== 订单核心操作 ==========

	// CreateOrder 创建订单
	// 支持充值订单、商品订单等多种类型
	CreateOrder(ctx context.Context, req *dto.CreateOrderRequest) (*model.UserOrder, error)

	// PayOrder 支付/完成订单
	// 根据支付方式不同，执行余额扣款或标记为已支付
	PayOrder(ctx context.Context, req *dto.PayOrderRequest) (*model.UserOrder, *model.UserBalance, error)

	// CancelOrder 取消订单
	// 仅待支付状态的订单可以取消
	CancelOrder(ctx context.Context, req *dto.CancelOrderRequest) (*model.UserOrder, error)

	// RefundOrder 申请退款（用户发起，状态变为 refunding）
	// 创建退款申请记录，等待管理员确认
	RefundOrder(ctx context.Context, req *dto.RefundOrderRequest) (*model.UserOrder, *model.RefundRecord, error)

	// ConfirmRefund 确认退款（管理员操作）
	// 执行真正的退款，增加用户余额
	ConfirmRefund(ctx context.Context, req *dto.ConfirmRefundRequest) (*model.UserOrder, *model.RefundRecord, *model.UserBalance, error)

	// RejectRefund 拒绝退款（管理员操作）
	// 拒绝退款申请
	RejectRefund(ctx context.Context, req *dto.RejectRefundRequest) (*model.RefundRecord, error)

	// ListRefundRecords 查询退款记录列表（管理员操作）
	// 支持按用户ID、状态、时间范围筛选
	ListRefundRecords(ctx context.Context, req *dto.ListRefundRecordsRequest) ([]*model.RefundRecord, int64, error)

	// ========== 查询操作 ==========

	// GetOrderByNo 根据订单号查询订单
	// 用户 ID 从 context 中自动获取
	GetOrderByNo(ctx context.Context, orderNo string) (*model.UserOrder, error)

	// GetOrderByID 根据订单 ID 查询订单
	// 用户 ID 从 context 中自动获取
	GetOrderByID(ctx context.Context, orderID uuid.UUID) (*model.UserOrder, error)

	// ListOrders 查询订单列表
	// 支持按状态、时间范围、订单类型等条件筛选
	// 用户 ID 从 context 中自动获取
	ListOrders(ctx context.Context, status *enums.OrderStatus, orderType *enums.OrderType,
		startTime, endTime *time.Time, page, pageSize int) ([]*model.UserOrder, int64, error)

	// ========== 辅助操作 ==========

	// CheckOrderExpired 检查并处理过期订单
	CheckOrderExpired(ctx context.Context, orderNo string) error

	// GenerateOrderNo 生成订单号
	GenerateOrderNo() string
}

// BalanceService 余额服务接口
type BalanceService interface {
	// GetBalance 查询用户余额
	GetBalance(ctx context.Context, userID uuid.UUID) (*model.UserBalance, error)

	// InitUserBalance 初始化用户余额账户（用户注册时调用）
	InitUserBalance(ctx context.Context, userID uuid.UUID, creditLimit, alertThreshold int64) (*model.UserBalance, error)

	// GetBalanceDetail 查询余额详情（包含统计信息）
	GetBalanceDetail(ctx context.Context, userID uuid.UUID) (*dto.BalanceDetail, error)

	// ========== 管理员能力 ==========

	// AdminGetUserBalance 管理员查看任意用户余额
	AdminGetUserBalance(ctx context.Context, req *dto.AdminGetUserBalanceRequest) (*model.UserBalance, error)

	// AdminListBalance 管理员查看所有用户余额列表
	AdminListBalance(ctx context.Context, req *dto.AdminListBalanceRequest) ([]*dto.UserBalanceInfo, int64, error)

	// GetCreditInsufficientUsers 获取信用额度不足的用户列表（支持分页）
	GetCreditInsufficientUsers(ctx context.Context, page, pageSize int32) ([]*dto.CreditInsufficientUser, int64, error)

	// AdminAddBalance 管理员给用户加余额（系统充值）
	AdminAddBalance(ctx context.Context, req *dto.AdminAddBalanceRequest) (*model.UserOrder, *model.UserBalance, error)

	// AdminDeductBalance 管理员扣款（系统扣费）
	AdminDeductBalance(ctx context.Context, req *dto.AdminDeductBalanceRequest) (*model.UserOrder, *model.UserBalance, error)

	// AdminUpdateCreditConfig 管理员调整用户信用额度和告警阈值
	AdminUpdateCreditConfig(ctx context.Context, req *dto.AdminUpdateCreditConfigRequest) (*model.UserBalance, error)
}

// DeductionService 扣款服务接口
type DeductionService interface {
	// CreateDeduction 创建扣款记录并扣费
	CreateDeduction(ctx context.Context, req *dto.CreateDeductionRequest) (*model.DeductionRecord, *model.UserBalance, error)

	// GetDeductionByID 根据 ID 查询扣款记录
	GetDeductionByID(ctx context.Context, deductionID uuid.UUID) (*model.DeductionRecord, error)

	// ListDeductions 查询扣款记录列表
	ListDeductions(ctx context.Context, businessType string, status *int32,
		startTime, endTime *time.Time, page, pageSize int) ([]*model.DeductionRecord, int64, error)
}

// TransactionService 交易流水服务接口
type TransactionService interface {
	// ListTransactions 查询交易流水列表
	// 支持按类型、状态、时间范围等条件筛选
	// 用户 ID 从 context 中自动获取
	ListTransactions(ctx context.Context, req *dto.ListTransactionsRequest) ([]*model.Transaction, int64, error)

	// ========== 管理员能力 ==========

	// AdminListTransactions 管理员查看交易流水（支持按用户筛选，userID可选）
	AdminListTransactions(ctx context.Context, req *dto.AdminListTransactionsRequest) ([]*model.Transaction, int64, error)
}

// RevenueService 平台收入统计服务接口
type RevenueService interface {
	// GetPlatformRevenueYearOverYear 获取平台收入同比
	GetPlatformRevenueYearOverYear(ctx context.Context, req *dto.GetPlatformRevenueYearOverYearRequest) (*dto.PlatformRevenueYearOverYear, error)

	// GetPlatformRevenuePeriodOverPeriod 获取平台收入环比
	GetPlatformRevenuePeriodOverPeriod(ctx context.Context, req *dto.GetPlatformRevenuePeriodOverPeriodRequest) (*dto.PlatformRevenuePeriodOverPeriod, error)

	// GetPlatformRevenueTrend 获取平台收入趋势
	GetPlatformRevenueTrend(ctx context.Context, req *dto.GetPlatformRevenueTrendRequest) (*dto.PlatformRevenueTrend, error)
}

// WithdrawalService 提现服务接口
type WithdrawalService interface {
	// CreateWithdrawal 用户发起提现申请
	// 扣除用户余额，创建提现记录等待管理员处理
	CreateWithdrawal(ctx context.Context, req *dto.CreateWithdrawalRequest) (*model.WithdrawalRecord, *model.UserBalance, error)

	// ListWithdrawals 用户查询自己的提现记录列表
	ListWithdrawals(ctx context.Context, req *dto.ListWithdrawalsRequest) ([]*model.WithdrawalRecord, int64, error)

	// AdminListWithdrawals 管理员查询所有用户提现记录列表
	AdminListWithdrawals(ctx context.Context, req *dto.AdminListWithdrawalsRequest) ([]*model.WithdrawalRecord, int64, error)

	// AdminProcessWithdrawal 管理员处理提现申请（确认/拒绝）
	AdminProcessWithdrawal(ctx context.Context, req *dto.AdminProcessWithdrawalRequest) (*model.WithdrawalRecord, *model.UserBalance, error)
}

// PlanService 套餐服务接口
type PlanService interface {
	// ListPlans 查询所有上架的套餐
	ListPlans(ctx context.Context) ([]*dto.PlanInfo, error)

	// GetPlan 根据 ID 获取套餐详情
	GetPlan(ctx context.Context, planID uuid.UUID) (*dto.PlanInfo, error)

	// SubscribePlan 用户开通套餐
	// 首次开通必须用余额全额支付，余额不足则失败
	SubscribePlan(ctx context.Context, req *dto.SubscribePlanRequest) (*model.UserPlan, *model.UserBalance, *model.UserOrder, error)

	// RenewPlan 用户续费套餐
	// 续费可以使用信用额度（余额不足时扣信用）
	RenewPlan(ctx context.Context, req *dto.RenewPlanRequest) (*model.UserPlan, *model.UserBalance, *model.UserOrder, error)

	// GetUserPlan 查询用户当前生效的套餐
	GetUserPlan(ctx context.Context) (*dto.UserPlanInfo, error)

	// ========== 管理员操作 ==========

	// AdminListPlans 管理员查询所有套餐（含下架）
	AdminListPlans(ctx context.Context) ([]*dto.PlanInfo, error)

	// AdminCreatePlan 管理员创建套餐
	AdminCreatePlan(ctx context.Context, req *dto.CreatePlanRequest) (*dto.PlanInfo, error)

	// AdminUpdatePlan 管理员更新套餐（Name/Description/Details/Price/Status）
	AdminUpdatePlan(ctx context.Context, req *dto.UpdatePlanRequest) (*dto.PlanInfo, error)

	// AdminTogglePlanStatus 管理员切换套餐上架/下架
	AdminTogglePlanStatus(ctx context.Context, req *dto.TogglePlanStatusRequest) error

	// AdminListUserPlans 管理员查询所有用户开通的套餐（支持分页和用户ID列表过滤）
	AdminListUserPlans(ctx context.Context, userIDs []uuid.UUID, page, pageSize int32) ([]*dto.AdminUserPlanInfo, int64, error)

	// AdminTrialPlan 管理员给用户开通试用套餐（不扣费）
	AdminTrialPlan(ctx context.Context, req *dto.TrialPlanRequest) (*model.UserPlan, error)

	// AdminCancelPlan 管理员取消用户套餐（关闭试用或停用套餐）
	AdminCancelPlan(ctx context.Context, userID uuid.UUID) error
}
