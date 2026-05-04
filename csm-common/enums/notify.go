package enums

type NotifyType string

const (
	NotifyTypeEmail           NotifyType = "email"
	NotifyTypeSMS             NotifyType = "sms"
	NotifyTypeInternalMessage NotifyType = "internal_message"
	NotifyTypeTelegram        NotifyType = "telegram"
)

func (t NotifyType) String() string {
	return string(t)
}

// CustomerServiceStatus 客服状态
type CustomerServiceStatus string

// String 实现 fmt.Stringer 接口
func (s *CustomerServiceStatus) String() string {
	return string(*s)
}

const (
	// CustomerServiceStatusAvailable 可用（可以接待客户）
	CustomerServiceStatusAvailable CustomerServiceStatus = "available"
	// CustomerServiceStatusBusy 忙碌（正在服务中）
	CustomerServiceStatusBusy CustomerServiceStatus = "busy"
	// CustomerServiceStatusOffline 离线（不在线）
	CustomerServiceStatusOffline CustomerServiceStatus = "offline"
	// CustomerServiceStatusDisabled 禁用（不可用）
	CustomerServiceStatusDisabled CustomerServiceStatus = "disabled"
)

// IsValid 检查状态是否有效
func (s *CustomerServiceStatus) IsValid() bool {
	switch *s {
	case CustomerServiceStatusAvailable,
		CustomerServiceStatusBusy,
		CustomerServiceStatusOffline,
		CustomerServiceStatusDisabled:
		return true
	default:
		return false
	}
}

// IsAvailable 检查是否可用
func (s *CustomerServiceStatus) IsAvailable() bool {
	return *s == CustomerServiceStatusAvailable
}

// ========== 站内信通知类型 ==========

// InternalMessageNotifyType 站内信通知类型
type InternalMessageNotifyType string

// String 实现 fmt.Stringer 接口
func (t *InternalMessageNotifyType) String() string {
	return string(*t)
}

const (
	// InternalMessageTrafficAlert 流量告警
	InternalMessageTrafficAlert InternalMessageNotifyType = "traffic_alert"
	// InternalMessagePlanAlert 套餐告警
	InternalMessagePlanAlert InternalMessageNotifyType = "plan_alert"
	// InternalMessagePlanSubscribe 套餐订阅
	InternalMessagePlanSubscribe InternalMessageNotifyType = "plan_subscribe"
	// InternalMessagePackageRenew 套餐续费
	InternalMessagePackageRenew InternalMessageNotifyType = "plan_renew"
	// InternalMessageSystemNotify 系统通知
	InternalMessageSystemNotify InternalMessageNotifyType = "system_notify"
	// InternalMessagePromotion 优惠活动
	InternalMessagePromotion InternalMessageNotifyType = "promotion"
	// InternalMessageBilling 账单通知
	InternalMessageBilling InternalMessageNotifyType = "billing"
	// InternalMessageSecurity 安全告警
	InternalMessageSecurity InternalMessageNotifyType = "security_alert"
	// InternalMessageOrder 订单通知
	InternalMessageOrder InternalMessageNotifyType = "order_notify"
	// InternalMessageCreditWarning 信用额度预警
	InternalMessageCreditWarning InternalMessageNotifyType = "credit_warning"
)

// IsValid 检查通知类型是否有效
func (t *InternalMessageNotifyType) IsValid() bool {
	switch *t {
	case InternalMessageTrafficAlert,
		InternalMessagePlanAlert,
		InternalMessagePlanSubscribe,
		InternalMessageSystemNotify,
		InternalMessagePromotion,
		InternalMessageBilling,
		InternalMessageSecurity,
		InternalMessageOrder,
		InternalMessageCreditWarning:
		return true
	default:
		return false
	}
}

// InternalMessageReceiveType 站内信目标类型（指定发送对象）
type InternalMessageReceiveType string

// String 实现 fmt.Stringer 接口
func (t *InternalMessageReceiveType) String() string {
	return string(*t)
}

const (
	// InternalMessageReceiveUsers 指定用户
	InternalMessageReceiveUsers InternalMessageReceiveType = "users"
	// InternalMessageReceiveGroup 指定用户分组
	InternalMessageReceiveGroup InternalMessageReceiveType = "group"
	// InternalMessageReceiveVendor 指定云厂商账户
	InternalMessageReceiveVendor InternalMessageReceiveType = "vendor"
	// InternalMessageReceiveCloudAccount 指定云账号
	InternalMessageReceiveCloudAccount InternalMessageReceiveType = "cloud_account"
	// InternalMessageReceiveAll 所有用户
	InternalMessageReceiveAll InternalMessageReceiveType = "all"
)

// IsValid 检查目标类型是否有效
func (t *InternalMessageReceiveType) IsValid() bool {
	switch *t {
	case InternalMessageReceiveUsers,
		InternalMessageReceiveGroup,
		InternalMessageReceiveVendor,
		InternalMessageReceiveCloudAccount,
		InternalMessageReceiveAll:
		return true
	default:
		return false
	}
}

// ParseInternalMessageNotifyType 解析通知类型字符串为枚举
func ParseInternalMessageNotifyType(s string) InternalMessageNotifyType {
	switch s {
	case "traffic_alert":
		return InternalMessageTrafficAlert
	case "plan_alert":
		return InternalMessagePlanAlert
	case "plan_subscribe":
		return InternalMessagePlanSubscribe
	case "system_notify":
		return InternalMessageSystemNotify
	case "promotion":
		return InternalMessagePromotion
	case "billing":
		return InternalMessageBilling
	case "security_alert":
		return InternalMessageSecurity
	case "order_notify":
		return InternalMessageOrder
	case "credit_warning":
		return InternalMessageCreditWarning
	default:
		return "" // 未知类型
	}
}

// ParseInternalMessageReceiveType 解析目标类型字符串为枚举
func ParseInternalMessageReceiveType(s string) InternalMessageReceiveType {
	switch s {
	case "users":
		return InternalMessageReceiveUsers
	case "group":
		return InternalMessageReceiveGroup
	case "vendor":
		return InternalMessageReceiveVendor
	case "cloudAccount":
		return InternalMessageReceiveCloudAccount
	case "all":
		return InternalMessageReceiveAll
	default:
		return "" // 未知类型
	}
}

// TemplateType 通知模板类型
type TemplateType string

const (
	TemplateRegisterCodeType TemplateType = "register_code" // 用户注册验证码
	TemplateRegisterMsgType  TemplateType = "register_msg"  // 用户注册信息
	TemplatePlanDataType     TemplateType = "plan_data"     // 套餐数据变更
	TemplatePlanExpireType   TemplateType = "plan_expire"   // 套餐过期
	TemplateAccountLackType  TemplateType = "account_lack"  // 账号缺失
	TemplateUserRechargeType TemplateType = "user_recharge" // 用户充值
	TemplatePlanPurchaseType TemplateType = "plan_purchase" // 套餐购买
	TemplatePlanRenewType    TemplateType = "plan_renew"    // 用户续费
	TemplatePlanExpire7Type  TemplateType = "plan_expire_7" // 套餐即将过期（7天）
	TemplateSystemWarnType   TemplateType = "system_warn"   // 系统警告
	TemplateSystemTestType   TemplateType = "system_test"   // 系统测试
)

func (t TemplateType) String() string {
	return string(t)
}

type TelegramType string

const (
	TelegramSystemType   TelegramType = "system"
	TelegramCustomerType TelegramType = "customer"
)

func (t TelegramType) String() string {
	return string(t)
}

// MetaData 常量键名
const (
	MetaKeyBotToken = "bot_token" // Telegram Bot Token
	MetaKeyChatID   = "chat_id"   // Telegram Chat ID
)
