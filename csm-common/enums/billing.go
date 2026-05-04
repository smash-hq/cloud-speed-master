package enums

// OrderType 订单类型
type OrderType string

func (o *OrderType) String() string {
	return string(*o)
}

const (
	// OrderTypeRecharge 充值订单（用户账户增加余额）
	OrderTypeRecharge OrderType = "recharge"
	// OrderTypeRechargeSystem 系统充值
	OrderTypeRechargeSystem OrderType = "recharge_system"
	// OrderTypeProduct 商品订单（购买云资源产品）
	OrderTypeProduct OrderType = "product"
	// OrderTypeRefund 退款订单（余额退回）
	OrderTypeRefund OrderType = "refund"
	// OrderTypeDeduction 扣款
	OrderTypeDeduction OrderType = "deduction"
	// OrderTypeDeductionSystem 系统扣费
	OrderTypeDeductionSystem OrderType = "deduction_system"
	// OrderTypeSubscription 订阅费用（平台月度会员费）
	OrderTypeSubscription OrderType = "subscription"
	// OrderTypeCloudProduct 云产品按量计费（CDN/Zone/实例等）
	OrderTypeCloudProduct OrderType = "cloud_product"
)

// OrderStatus 订单状态
type OrderStatus string

func (o *OrderStatus) String() string {
	return string(*o)
}

const (
	// OrderStatusPending 待支付
	OrderStatusPending OrderStatus = "pending"
	// OrderStatusPaid 已支付/已完成
	OrderStatusPaid OrderStatus = "paid"
	// OrderStatusCancelled 已取消
	OrderStatusCancelled OrderStatus = "cancelled"
	// OrderStatusRefunding 退款中
	OrderStatusRefunding OrderStatus = "refunding"
	// OrderStatusRefunded 已退款
	OrderStatusRefunded OrderStatus = "refunded"
)

// PaymentMethod 支付方式
type PaymentMethod string

func (o *PaymentMethod) String() string {
	return string(*o)
}

const (
	// PaymentMethodAlipay 支付宝
	PaymentMethodAlipay PaymentMethod = "alipay"
	// PaymentMethodWechat 微信支付
	PaymentMethodWechat PaymentMethod = "wechat"
	// PaymentMethodBankTransfer 银行转账
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	// PaymentMethodBalance 余额支付（内部账户扣款）
	PaymentMethodBalance PaymentMethod = "balance"
)

// TransactionType 交易类型
type TransactionType string

func (o *TransactionType) String() string {
	return string(*o)
}

const (
	// TransactionTypeRecharge 充值
	TransactionTypeRecharge TransactionType = "recharge"

	// TransactionTypeDeduction 扣减
	TransactionTypeDeduction TransactionType = "deduction"

	// TransactionTypeRefund 退款
	TransactionTypeRefund TransactionType = "refund"

	// TransactionTypeTransfer 转账
	TransactionTypeTransfer TransactionType = "transfer"

	// TransactionTypeWithdrawal 提现
	TransactionTypeWithdrawal TransactionType = "withdrawal"

	// TransactionTypeRepayment 信用还款
	TransactionTypeRepayment TransactionType = "repayment"

	// TransactionTypeSubscription 订阅扣费
	TransactionTypeSubscription TransactionType = "plan_subscribe"

	// TransactionTypeSubscriptionRenewal 订阅续费
	TransactionTypeSubscriptionRenewal TransactionType = "plan_renewal"

	// TransactionTypeCloudProduct 云产品按量计费
	TransactionTypeCloudProduct TransactionType = "cloud_product"
)

// TransactionBusinessType 交易业务类型（具体业务场景）
type TransactionBusinessType string

func (t *TransactionBusinessType) String() string {
	return string(*t)
}

const (
	// 套餐相关
	TransactionBusinessTypePlanSubscribe TransactionBusinessType = "plan_subscribe" // 套餐订阅
	TransactionBusinessTypePlanRenew     TransactionBusinessType = "plan_renew"     // 套餐续费

	// 云资源相关
	TransactionBusinessTypeCompute TransactionBusinessType = "compute" // 计算资源
	TransactionBusinessTypeStorage TransactionBusinessType = "storage" // 存储资源
	TransactionBusinessTypeNetwork TransactionBusinessType = "network" // 网络资源
	TransactionBusinessTypeCDN     TransactionBusinessType = "cdn"     // CDN加速
	TransactionBusinessTypeDNS     TransactionBusinessType = "dns"     // DNS解析
	TransactionBusinessTypeSSL     TransactionBusinessType = "ssl"     // SSL证书

	// 充值相关
	TransactionBusinessTypeRecharge       TransactionBusinessType = "recharge"        // 用户充值
	TransactionBusinessTypeRechargeSystem TransactionBusinessType = "recharge_system" // 系统充值（管理员）

	// 退款相关
	TransactionBusinessTypeRefund       TransactionBusinessType = "refund"        // 用户退款
	TransactionBusinessTypeRefundSystem TransactionBusinessType = "refund_system" // 系统退款（管理员）

	// 扣款相关
	TransactionBusinessTypeDeduction       TransactionBusinessType = "deduction"        // 用户扣款
	TransactionBusinessTypeDeductionSystem TransactionBusinessType = "deduction_system" // 系统扣款（管理员）

	// 管理员操作
	TransactionBusinessTypeAdminRecharge TransactionBusinessType = "admin_recharge" // 管理员充值
	TransactionBusinessTypeAdminDeduct   TransactionBusinessType = "admin_deduct"   // 管理员扣款

	// 提现相关
	TransactionBusinessTypeWithdrawal       TransactionBusinessType = "withdrawal"        // 提现
	TransactionBusinessTypeWithdrawalReject TransactionBusinessType = "withdrawal_reject" // 提现拒绝退回

	// 信用相关
	TransactionBusinessTypeRepayment TransactionBusinessType = "repayment" // 信用还款

	// 转账相关
	TransactionBusinessTypeTransfer TransactionBusinessType = "transfer" // 转账
)

// BillingAccountStatus 计费账户状态
type BillingAccountStatus int32

func (s *BillingAccountStatus) String() string {
	switch *s {
	case BillingAccountStatusNormal:
		return "normal"
	case BillingAccountStatusBalanceWarning:
		return "balance_warning"
	case BillingAccountStatusCreditWarning:
		return "credit_warning"
	case BillingAccountStatusOverdueSuspended:
		return "overdue_suspended"
	default:
		return "unknown"
	}
}

const (
	// BillingAccountStatusNormal 账户正常
	BillingAccountStatusNormal BillingAccountStatus = 0
	// BillingAccountStatusBalanceWarning 余额警告（余额低于警戒线）
	BillingAccountStatusBalanceWarning BillingAccountStatus = 1
	// BillingAccountStatusCreditWarning 信用警告（信用额度即将耗尽）
	BillingAccountStatusCreditWarning BillingAccountStatus = 2
	// BillingAccountStatusOverdueSuspended 欠费停机
	BillingAccountStatusOverdueSuspended BillingAccountStatus = 3
)

// PlanSourceType 套餐来源类型
type PlanSourceType int32

func (s *PlanSourceType) String() string {
	switch *s {
	case PlanSourceTypeTrial:
		return "trial"
	case PlanSourceTypePurchased:
		return "purchased"
	default:
		return "unknown"
	}
}

const (
	// PlanSourceTypeTrial 试用（管理员开通）
	PlanSourceTypeTrial PlanSourceType = 0
	// PlanSourceTypePurchased 购买（用户订阅/续费）
	PlanSourceTypePurchased PlanSourceType = 1
)
