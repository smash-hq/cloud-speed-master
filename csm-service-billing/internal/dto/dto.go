package dto

import (
	"csm-common/enums"
	"time"

	"github.com/google/uuid"
)

// PaymentMethod 支付方式
type PaymentMethod string

const (
	PaymentMethodBalance      PaymentMethod = "balance"
	PaymentMethodAlipay       PaymentMethod = "alipay"
	PaymentMethodWechat       PaymentMethod = "wechat"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
)

type Balance struct {
	Balance       int64  `json:"balance"`
	FrozenBalance int64  `json:"frozenBalance"`
	Currency      string `json:"currency"`
}

type BalanceDetail struct {
	TotalRecharge    int64 `json:"totalRecharge"`    // 累计充值
	TotalConsumption int64 `json:"totalConsumption"` // 累计消费
	TodayConsumption int64 `json:"todayConsumption"` // 今日消费
	MonthConsumption int64 `json:"monthConsumption"` // 本月消费
}

// GetPlatformRevenueYearOverYearRequest 平台收入同比请求
type GetPlatformRevenueYearOverYearRequest struct {
	Period string // week/month
}

// RevenueTrendPoint 平台收入趋势点
type RevenueTrendPoint struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
}

// PlatformRevenueYearOverYear 平台收入同比
type PlatformRevenueYearOverYear struct {
	Period              string  `json:"period"`
	CurrentRevenue      int64   `json:"currentRevenue"`
	LastYearRevenue     int64   `json:"lastYearRevenue"`
	YearOverYearPercent float64 `json:"yearOverYearPercent"`
}

// GetPlatformRevenuePeriodOverPeriodRequest 平台收入环比请求
type GetPlatformRevenuePeriodOverPeriodRequest struct {
	Period string // week/month
}

// PlatformRevenuePeriodOverPeriod 平台收入环比
type PlatformRevenuePeriodOverPeriod struct {
	Period                  string  `json:"period"`
	CurrentRevenue          int64   `json:"currentRevenue"`
	PreviousRevenue         int64   `json:"previousRevenue"`
	PeriodOverPeriodPercent float64 `json:"periodOverPeriodPercent"`
}

// GetPlatformRevenueTrendRequest 平台收入趋势请求
type GetPlatformRevenueTrendRequest struct {
	Period string // week/month
}

// PlatformRevenueTrend 平台收入趋势
type PlatformRevenueTrend struct {
	Period string               `json:"period"`
	Trend  []*RevenueTrendPoint `json:"trend"`
}

// CreateDeductionRequest 扣款请求
// 注意：UserID 从 gRPC context 中自动获取
type CreateDeductionRequest struct {
	Amount        int64                         `json:"amount"`        // 扣款金额（分）
	BusinessType  enums.TransactionBusinessType `json:"businessType"`  // 业务类型：compute/storage/network
	ResourceID    string                        `json:"resourceId"`    // 关联资源 ID
	OrderNo       string                        `json:"orderNo"`       // 关联订单号
	Description   string                        `json:"description"`   // 扣款描述
	TransactionNo string                        `json:"transactionNo"` // 交易流水号（可选）
}

// ========== 订单相关 DTO ==========

// CreateOrderRequest 创建订单请求
// 注意：UserID 从 gRPC context 中自动获取，不需要在请求中传递
type CreateOrderRequest struct {
	Amount      int64             // 金额（分）
	OrderType   enums.OrderType   // 订单类型：recharge/product/refund
	ProductType string            // 产品类型（compute/storage/network等）
	ProductID   string            // 产品 ID（UUID）
	Description string            // 订单描述
	ExpiredAt   time.Time         // 过期时间（可选，默认 30 分钟）
	ExternalID  string            // 外部幂等 ID（可选）
	MetaData    map[string]string // 扩展元数据
}

// PayOrderRequest 支付订单请求
// 注意：UserID 从 gRPC context 中自动获取，不需要在请求中传递
type PayOrderRequest struct {
	OrderNo       string        // 订单号
	PaymentMethod PaymentMethod // 支付方式：balance/alipay/wechat/bank_transfer
	TransactionNo string        // 第三方交易号（外部支付时填写）
}

// RefundOrderRequest 退款订单请求
// 注意：UserID 从 gRPC context 中自动获取，不需要在请求中传递
type RefundOrderRequest struct {
	OrderNo      string // 原订单号
	RefundAmount int64  // 退款金额（分，可选，默认全额退款）
	Description  string // 退款原因
	ExternalID   string // 外部幂等 ID（可选）
}

// CancelOrderRequest 取消订单请求
// 注意：UserID 从 gRPC context 中自动获取，不需要在请求中传递
type CancelOrderRequest struct {
	OrderNo     string // 订单号
	Description string // 取消原因（可选）
}

// ListTransactionsRequest 查询交易流水请求
type ListTransactionsRequest struct {
	UserID    uuid.UUID // 用户 ID
	Type      string    // 交易类型：recharge/deduction/refund
	Status    int32     // 交易状态：0-处理中，1-成功，2-失败
	StartTime time.Time // 开始时间
	EndTime   time.Time // 结束时间
	Page      int       // 页码
	PageSize  int       // 每页数量
}

// ========== 管理员操作相关 DTO ==========

// AdminAddBalanceRequest 管理员给用户加余额请求
type AdminAddBalanceRequest struct {
	UserID      uuid.UUID `json:"user_id"` // 目标用户 ID
	Amount      int64     `json:"amount"`  // 充值金额（分）
	Description string    `json:"description"`
	ExternalID  string    `json:"external_id"` // 外部幂等 ID（可选）
}

// AdminDeductBalanceRequest 管理员扣款请求
type AdminDeductBalanceRequest struct {
	UserID      uuid.UUID `json:"user_id"` // 目标用户 ID
	Amount      int64     `json:"amount"`  // 扣款金额（分）
	Description string    `json:"description"`
	OrderNo     string    `json:"order_no"` // 外部订单号（可选）
}

// AdminUpdateCreditConfigRequest 管理员调整信用额度请求
type AdminUpdateCreditConfigRequest struct {
	UserID         uuid.UUID `json:"user_id"`         // 目标用户 ID
	CreditLimit    int64     `json:"credit_limit"`    // 信用额度（分），0 表示不修改
	AlertThreshold int64     `json:"alert_threshold"` // 警戒线阈值（分），0 表示不修改
}

// AdminListTransactionsRequest 管理员查看交易流水请求（支持按用户筛选）
type AdminListTransactionsRequest struct {
	UserID    uuid.UUID `json:"user_id"` // 可选，为空时查询所有用户
	Type      string    `json:"type"`    // 交易类型：recharge/deduction/refund
	Status    int32     `json:"status"`  // 交易状态：0-处理中，1-成功，2-失败
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Page      int       `json:"page"`
	PageSize  int       `json:"page_size"`
}

// AdminGetUserBalanceRequest 管理员查看用户余额请求
type AdminGetUserBalanceRequest struct {
	UserID uuid.UUID `json:"user_id"` // 目标用户 ID
}

// AdminListBalanceRequest 管理员查看所有用户余额列表请求
type AdminListBalanceRequest struct {
	UserIDs             []string `json:"user_ids"` // 可选，按用户ID列表筛选（支持批量查询）
	Page                int      `json:"page"`
	PageSize            int      `json:"page_size"`
	InsufficientBalance bool     `json:"insufficient_balance"` // 可选，筛选余额不足的用户（余额 <= 0）
}

// UserBalanceInfo 用户余额信息（用于列表返回）
type UserBalanceInfo struct {
	UserID         uuid.UUID `json:"user_id"`
	Balance        int64     `json:"balance"`
	FrozenBalance  int64     `json:"frozen_balance"`
	Currency       string    `json:"currency"`
	CreditLimit    int64     `json:"credit_limit"`
	ConsumedCredit int64     `json:"consumed_credit"`
	AlertThreshold int64     `json:"alert_threshold"`
	AvailableFunds int64     `json:"available_funds"`
	AccountStatus  int32     `json:"account_status"`
	CreatedAt      int64     `json:"created_at"`
	UpdatedAt      int64     `json:"updated_at"`
}

// CreditInsufficientUser 信用额度不足用户信息（简化版，用于通知）
type CreditInsufficientUser struct {
	UserID         uuid.UUID `json:"user_id"`
	Balance        int64     `json:"balance"`
	AvailableFunds int64     `json:"available_funds"`
	CreditLimit    int64     `json:"credit_limit"`
	ConsumedCredit int64     `json:"consumed_credit"`
	AccountStatus  int32     `json:"account_status"`
}

// ConfirmRefundRequest 管理员确认退款请求
type ConfirmRefundRequest struct {
	RefundID uuid.UUID `json:"refund_id"` // 退款记录 ID
}

// RejectRefundRequest 管理员拒绝退款请求
type RejectRefundRequest struct {
	RefundID uuid.UUID `json:"refund_id"` // 退款记录 ID
	Reason   string    `json:"reason"`    // 拒绝原因
}

// ListRefundRecordsRequest 查询退款记录请求
type ListRefundRecordsRequest struct {
	UserID    uuid.UUID // 用户 ID（可选，为空时查询所有）
	Status    *int32    // 退款状态：0-待处理，1-已处理，2-已拒绝
	StartTime time.Time // 开始时间
	EndTime   time.Time // 结束时间
	Page      int       // 页码
	PageSize  int       // 每页数量
}

// ========== 提现相关 DTO ==========

// CreateWithdrawalRequest 用户发起提现请求
type CreateWithdrawalRequest struct {
	Amount        int64  // 提现金额（分）
	PaymentMethod string // 提现方式：alipay/wechat/bank_transfer
	AccountInfo   string // 收款账户信息（JSON格式）
	Description   string // 提现说明（可选）
}

// ListWithdrawalsRequest 用户查询提现记录请求
type ListWithdrawalsRequest struct {
	UserID    uuid.UUID // 用户 ID
	Status    *int32    // 提现状态筛选
	StartTime time.Time // 开始时间
	EndTime   time.Time // 结束时间
	Page      int       // 页码
	PageSize  int       // 每页数量
}

// AdminListWithdrawalsRequest 管理员查询提现记录请求
type AdminListWithdrawalsRequest struct {
	UserID    uuid.UUID // 可选，指定用户则只查询该用户
	Status    *int32    // 状态筛选
	StartTime time.Time // 开始时间
	EndTime   time.Time // 结束时间
	Page      int       // 页码
	PageSize  int       // 每页数量
}

// AdminProcessWithdrawalRequest 管理员处理提现请求
type AdminProcessWithdrawalRequest struct {
	WithdrawalID uuid.UUID // 提现记录 ID
	Approved     bool      // true: 批准, false: 拒绝
	Reason       string    // 拒绝原因（拒绝时必填）
}

// ========== 套餐相关 DTO ==========

// SubscribePlanRequest 用户开通套餐请求
type SubscribePlanRequest struct {
	PlanID uuid.UUID // 套餐 ID
	Months int32     // 开通月数
}

// RenewPlanRequest 用户续费套餐请求
type RenewPlanRequest struct {
	Months int32 // 续费月数
}

// PlanInfo 套餐信息
type PlanInfo struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Details      string    `json:"details"`
	Price        int64     `json:"price"`
	BillingCycle int32     `json:"billing_cycle"`
	Status       int32     `json:"status"`
}

// UserPlanInfo 用户套餐信息
type UserPlanInfo struct {
	ID         string    `json:"id"`
	PlanID     string    `json:"plan_id"`
	PlanName   string    `json:"plan_name"`
	StartedAt  time.Time `json:"started_at"`
	ExpireAt   time.Time `json:"expire_at"`
	Status     int32     `json:"status"`
	SourceType int32     `json:"source_type"`
}

// CreatePlanRequest 管理员创建套餐请求
type CreatePlanRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Details      string `json:"details"`
	Price        int64  `json:"price"`
	BillingCycle int32  `json:"billing_cycle"`
	Status       int32  `json:"status"`
}

// UpdatePlanRequest 管理员更新套餐请求
type UpdatePlanRequest struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Details      string    `json:"details"`
	Price        int64     `json:"price"`
	BillingCycle int64     `json:"billing_cycle"`
}

// TogglePlanStatusRequest 管理员切换套餐上下架请求
type TogglePlanStatusRequest struct {
	ID     uuid.UUID `json:"id"`
	Status int32     `json:"status"` // 0-下架，1-上架
}

// AdminUserPlanInfo 管理员查看用户套餐信息
type AdminUserPlanInfo struct {
	ID         uuid.UUID `json:"id"`
	UserID     uuid.UUID `json:"user_id"`
	PlanID     uuid.UUID `json:"plan_id"`
	PlanName   string    `json:"plan_name"`
	StartedAt  time.Time `json:"started_at"`
	ExpireAt   time.Time `json:"expire_at"`
	Status     int32     `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	Price      int64     `json:"price"`      // 资费标准（分/月）
	TotalPaid  int64     `json:"total_paid"` // 用户已付费用（分）
	SourceType int32     `json:"source_type"`
}

// TrialPlanRequest 管理员开通试用套餐请求
type TrialPlanRequest struct {
	UserID    uuid.UUID  `json:"user_id"`
	PlanID    uuid.UUID  `json:"plan_id"`
	StartedAt *time.Time `json:"started_at"` // 可选，不传则使用当前时间
	ExpireAt  *time.Time `json:"expire_at"`  // 可选，不传则默认开通一个月
}
