package model

import (
	"csm-common/db"
	"csm-common/enums"
	"time"

	"github.com/google/uuid"
)

// UserBalance 用户余额表（支持预付-后付混合信用体系）
type UserBalance struct {
	db.CommonModel
	UserID         uuid.UUID                  `gorm:"column:user_id;uniqueIndex:idx_user;not null"`
	Balance        int64                      `gorm:"column:balance;default:0;comment:可用余额（分），实际充值金额"`
	FrozenBalance  int64                      `gorm:"column:frozen_balance;default:0;comment:冻结余额（分）"`
	CreditLimit    int64                      `gorm:"column:credit_limit;default:100000;comment:信用额度（分），默认1000元"`
	ConsumedCredit int64                      `gorm:"column:consumed_credit;default:0;comment:已消耗信用额度（分），当前负债"`
	AlertThreshold int64                      `gorm:"column:alert_threshold;default:1000;comment:警戒线阈值（分），默认10元"`
	AccountStatus  enums.BillingAccountStatus `gorm:"column:account_status;default:0;comment:账户状态：0-正常，1-余额警告，2-信用警告，3-欠费停机"`
	Currency       string                     `gorm:"column:currency;size:3;default:CNY;comment:货币类型"`
	CreatedAt      time.Time                  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time                  `gorm:"column:updated_at;autoUpdateTime"`
}

func (UserBalance) TableName() string {
	return "user_balance"
}

// AvailableFunds 计算实际可用消费力 = 可用余额 + (信用额度 - 已消耗信用)
func (b *UserBalance) AvailableFunds() int64 {
	availableCredit := b.CreditLimit - b.ConsumedCredit
	if availableCredit < 0 {
		availableCredit = 0
	}
	return b.Balance + availableCredit
}

// IsOverdue 检查是否欠费停机（余额+可用信用 <= 0）
func (b *UserBalance) IsOverdue() bool {
	return b.AvailableFunds() <= 0
}

// UserOrder 用户订单表
type UserOrder struct {
	db.CommonModel
	UserID      uuid.UUID         `gorm:"column:user_id;index:idx_user_status;not null"`
	OrderNo     string            `gorm:"column:order_no;uniqueIndex:idx_order_no;size:64;not null"`
	Amount      int64             `gorm:"column:amount;not null;comment:金额（分）"`
	Status      enums.OrderStatus `gorm:"column:status;size:20;default:'pending';index:idx_user_status;comment:订单状态：pending/paid/cancelled/refunded"`
	Description string            `gorm:"column:description;size:512;comment:订单描述"`
	PaidAt      *int64            `gorm:"column:paid_at;comment:支付时间"`
	ExpiredAt   int64             `gorm:"column:expired_at;not null;index;comment:支付截止时间（Unix时间戳）"`
	OrderType   enums.OrderType   `gorm:"column:order_type;size:20;default:'recharge';comment:订单类型：recharge/product/refund"`
	ProductType string            `gorm:"column:product_type;size:64;comment:产品类型"`
	ProductID   string            `gorm:"column:product_id;size:64;comment:产品 ID（UUID）"`
	CreatedAt   time.Time         `gorm:"column:created_at;autoCreateTime;index:idx_created"`
}

func (UserOrder) TableName() string {
	return "user_order"
}

// DeductionRecord 扣款记录表
type DeductionRecord struct {
	db.CommonModel
	UserID       uuid.UUID                     `gorm:"column:user_id;index:idx_user_business;not null"`
	Amount       int64                         `gorm:"column:amount;not null;comment:扣款金额（分）"`
	BusinessType enums.TransactionBusinessType `gorm:"column:business_type;size:32;index:idx_user_business;comment:业务类型：compute, storage, network"`
	ResourceID   string                        `gorm:"column:resource_id;size:64;comment:关联资源 ID"`
	OrderNo      string                        `gorm:"column:order_no;size:64;index:idx_order_no;comment:关联订单号"`
	Description  string                        `gorm:"column:description;size:512;comment:扣款描述"`
	Status       int32                         `gorm:"column:status;default:0;index:idx_status;comment:0:处理中，1:成功，2:失败"`
	FinishedAt   *time.Time                    `gorm:"column:finished_at;comment:完成时间"`
}

func (DeductionRecord) TableName() string {
	return "deduction_record"
}

// Transaction 交易流水表
type Transaction struct {
	db.CommonModel
	UserID        uuid.UUID                     `gorm:"column:user_id;index:idx_user_type_time;index:idx_user;not null"`
	Amount        int64                         `gorm:"column:amount;not null;comment:金额（分），正数为收入，负数为支出"`
	Type          enums.TransactionType         `gorm:"column:type;size:32;index:idx_user_type_time;comment:类型：recharge, deduction, refund, transfer"`
	BusinessType  enums.TransactionBusinessType `gorm:"column:business_type;size:32;comment:业务类型"`
	OrderNo       string                        `gorm:"column:order_no;uniqueIndex:idx_order_no;size:64;comment:关联订单号"`
	Description   string                        `gorm:"column:description;size:512;comment:交易描述"`
	BalanceBefore int64                         `gorm:"column:balance_before;not null;comment:交易前余额"`
	BalanceAfter  int64                         `gorm:"column:balance_after;not null;comment:交易后余额"`
	Status        int32                         `gorm:"column:status;default:0;index:idx_status;comment:0:处理中，1:成功，2:失败"`
	CreatedAt     time.Time                     `gorm:"column:created_at;autoCreateTime;index:idx_user_type_time;index:idx_user_created"`
}

func (Transaction) TableName() string {
	return "transaction"
}

// RechargeRecord 充值记录表
type RechargeRecord struct {
	db.CommonModel
	UserID        uuid.UUID  `gorm:"column:user_id;index:idx_user;not null"`
	Amount        int64      `gorm:"column:amount;not null;comment:充值金额（分）"`
	Channel       string     `gorm:"column:channel;size:32;comment:充值渠道：alipay, wechat, bank_transfer"`
	TransactionNo string     `gorm:"column:transaction_no;size:128;comment:第三方交易号"`
	Status        int32      `gorm:"column:status;default:0;comment:0:处理中，1:成功，2:失败"`
	ProcessedAt   *time.Time `gorm:"column:processed_at;comment:处理时间"`
}

func (RechargeRecord) TableName() string {
	return "recharge_record"
}

// RefundRecord 退款记录表
type RefundRecord struct {
	db.CommonModel
	UserID       uuid.UUID  `gorm:"column:user_id;index:idx_user;not null"`
	OrderID      uuid.UUID  `gorm:"column:order_id;index:idx_order_status;comment:原订单 ID"`
	OrderNo      string     `gorm:"column:order_no;size:64;index:idx_order_no;comment:原订单号"`
	RefundAmount int64      `gorm:"column:refund_amount;not null;comment:退款金额（分）"`
	Description  string     `gorm:"column:description;size:512;comment:退款原因"`
	Status       int32      `gorm:"column:status;default:0;index:idx_order_status;comment:0:处理中，1:成功，2:失败"`
	ProcessedAt  *time.Time `gorm:"column:processed_at;comment:处理时间"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (RefundRecord) TableName() string {
	return "refund_record"
}

// WithdrawalRecord 提现记录表
type WithdrawalRecord struct {
	db.CommonModel
	UserID         uuid.UUID  `gorm:"column:user_id;index:idx_user;index:idx_user_status;not null"`
	Amount         int64      `gorm:"column:amount;not null;comment:提现金额（分）"`
	Channel        string     `gorm:"column:channel;size:32;comment:提现渠道：alipay, wechat, bank_card"`
	AccountInfo    string     `gorm:"column:account_info;size:256;comment:提现账户信息（如支付宝账号、银行卡号）"`
	Status         int32      `gorm:"column:status;default:0;index:idx_user_status;index:idx_status;comment:0:处理中，1:成功，2:失败，3:已取消"`
	TransactionNo  string     `gorm:"column:transaction_no;size:128;comment:第三方交易号"`
	Description    string     `gorm:"column:description;size:512;comment:提现说明"`
	ProcessedAt    *time.Time `gorm:"column:processed_at;comment:处理时间"`
	RejectedReason string     `gorm:"column:rejected_reason;size:512;comment:拒绝原因（管理员填写）"`
}
