package model

import (
	"csm-common/db"
	"csm-common/enums"
)

// CloudVendorAccount 云厂商账号模型
type CloudVendorAccount struct {
	db.CommonModel
	UserID     string                  `gorm:"column:user_id;size:36;index:idx_user_vendor;comment:用户 ID（UUID 格式）"`
	VendorType enums.CloudVendorType   `gorm:"column:vendor_type;type:varchar(50);not null;index:idx_user_vendor;comment:云厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP"`
	ManageType enums.AccountManageType `gorm:"column:manage_type;type:varchar(50);not null;comment:管理类型：Apply-申请新账号，Host-托管已有账号"`

	// 账号基本信息
	AccountName     string `gorm:"column:account_name;size:255;not null;comment:账号名称（自定义别名）"`
	AccountVendorID string `gorm:"column:account_vendor_id;size:100;comment:云厂商账号 ID"`
	AccountEmail    string `gorm:"column:account_email;size:255;comment:账号邮箱"`

	// 认证信息（JSON 格式，加密存储）- 支持不同厂商的认证结构
	Credentials string `gorm:"column:credentials;type:text;comment:认证信息（JSON 格式，加密存储）"`

	// 托管账号特有字段
	PlatformUserID string            `gorm:"column:platform_user_id;size:100;comment:平台用户 ID（用于关联）"`
	ApplyStatus    enums.ApplyStatus `gorm:"column:apply_status;type:varchar(50);default:'Pending';comment:申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通"`
	ApplyRemark    string            `gorm:"column:apply_remark;size:1024;comment:申请备注/拒绝原因"`

	// 状态管理
	Status     enums.AccountStatus `gorm:"column:status;type:varchar(50);default:'Enabled';comment:账号状态：Disabled-禁用，Enabled-启用"`
	Verified   bool                `gorm:"column:verified;default:false;comment:是否已验证"`
	VerifiedAt *int64              `gorm:"column:verified_at;comment:验证时间戳"`

	// 元数据
	Region      string `gorm:"column:region;size:100;comment:默认区域"`
	Resources   string `gorm:"column:resources;size:1024;comment:已开通的资源列表（JSON）"`
	Description string `gorm:"column:description;size:1024;comment:描述"`
}

// TableName 指定表名
func (CloudVendorAccount) TableName() string {
	return "cloud_vendor_account"
}

// CloudVendorApply 云厂商账号申请表（用于申请流程）
type CloudVendorApply struct {
	db.CommonModel
	UserID     string                `gorm:"column:user_id;index;comment:用户 ID（UUID 格式）;not null;index;comment:用户 ID"`
	AccountID  string                `gorm:"column:account_id;comment:账号 ID（UUID 格式）"`
	VendorType enums.CloudVendorType `gorm:"column:vendor_type;type:varchar(50);not null;comment:云厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP"`

	// 申请信息
	CompanyName  string `gorm:"column:company_name;size:255;comment:公司名称"`
	ContactName  string `gorm:"column:contact_name;size:100;comment:联系人姓名"`
	ContactPhone string `gorm:"column:contact_phone;size:50;comment:联系电话"`
	ContactEmail string `gorm:"column:contact_email;size:255;comment:联系邮箱"`

	// 认证信息
	BusinessLicense string `gorm:"column:business_license;size:512;comment:营业执照 URL"`
	IDCardFront     string `gorm:"column:id_card_front;size:512;comment:身份证正面 URL"`
	IDCardBack      string `gorm:"column:id_card_back;size:512;comment:身份证反面 URL"`

	// 审核信息
	ApplyStatus enums.ApplyStatus `gorm:"column:apply_status;type:varchar(50);default:'Pending';comment:申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通"`
	AuditRemark string            `gorm:"column:audit_remark;size:1024;comment:审核备注"`
	AuditorID   string            `gorm:"column:auditor_id;size:36;comment:审核人 ID（UUID 格式）;comment:审核人 ID"`
	AuditedAt   *int64            `gorm:"column:audited_at;comment:审核时间戳"`
}

// TableName 指定表名
func (CloudVendorApply) TableName() string {
	return "cloud_vendor_apply"
}
