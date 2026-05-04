package enums

// ResourceCategoryType 资源大类类型
type ResourceCategoryType string

const (
	ResourceCategoryTypeUnspecified ResourceCategoryType = "Unspecified" // 未指定
	ResourceCategoryTypeNetwork     ResourceCategoryType = "Network"     // 网络与 DNC
	ResourceCategoryTypeStorage     ResourceCategoryType = "Storage"     // 存储
	ResourceCategoryTypeCompute     ResourceCategoryType = "Compute"     // 计算
	ResourceCategoryTypeDatabase    ResourceCategoryType = "Database"    // 数据库
)

// ResourceType 资源类型枚举
type ResourceType string

const (
	ResourceTypeUnspecified ResourceType = "UNSPECIFIED" // 未指定
	ResourceTypeCDN         ResourceType = "CDN"         // CDN
	ResourceTypeZone        ResourceType = "Zone"        // Zone
	ResourceTypeDNS         ResourceType = "DNS"         // DNS
	ResourceTypeOSS         ResourceType = "OSS"         // OSS
	ResourceTypeNAS         ResourceType = "NAS"         // NAS
	ResourceTypeECS         ResourceType = "ECS"         // ECS
	ResourceTypeRDS         ResourceType = "RDS"         // RDS
	ResourceTypeCert        ResourceType = "Certificate" // 证书
	ResourceTypePolicy      ResourceType = "Policy"      // 证书
)

// CloudVendorType 云厂商类型
type CloudVendorType string

const (
	CloudVendorTypeUnspecified CloudVendorType = "UNSPECIFIED" // 未指定
	CloudVendorTypeAliyun      CloudVendorType = "Aliyun"      // 阿里云
	CloudVendorTypeTencent     CloudVendorType = "Tencent"     // 腾讯云
	CloudVendorTypeHuawei      CloudVendorType = "Huawei"      // 华为云
	CloudVendorTypeAWS         CloudVendorType = "Aws"         // AWS
	CloudVendorTypeAzure       CloudVendorType = "Azure"       // Azure
	CloudVendorTypeGCP         CloudVendorType = "GCP"         // Google Cloud
	CloudVendorTypeCloudflare  CloudVendorType = "Cloudflare"  // Cloudflare
	CloudVendorTypeCdnfly      CloudVendorType = "Cdnfly"      // CDNfly
	CloudVendorTypeCdnetworks  CloudVendorType = "Cdnetworks"  // CDNetworks
	CloudVendorTypeDNSLA       CloudVendorType = "Dnsla"       // DNSLA
)

func (c CloudVendorType) String() string {
	return string(c)
}

// AccountManageType 账号管理类型
type AccountManageType string

const (
	AccountManageTypeUnspecified AccountManageType = "UNSPECIFIED" // 未指定
	AccountManageTypeApply       AccountManageType = "Apply"       // 申请新账号（平台代开）
	AccountManageTypeHost        AccountManageType = "Host"        // 托管已有账号（用户提供）
)

// ApplyStatus 申请状态
type ApplyStatus string

const (
	ApplyStatusUnspecified ApplyStatus = "UNSPECIFIED" // 未指定
	ApplyStatusPending     ApplyStatus = "Pending"     // 待审核
	ApplyStatusApproved    ApplyStatus = "Approved"    // 审核通过
	ApplyStatusRejected    ApplyStatus = "Rejected"    // 审核拒绝
	ApplyStatusOpening     ApplyStatus = "Opening"     // 开通中
	ApplyStatusOpened      ApplyStatus = "Opened"      // 已开通
)

func (c ApplyStatus) String() string {
	return string(c)
}

// AccountStatus 账号状态
type AccountStatus string

const (
	AccountStatusUnspecified AccountStatus = "UNSPECIFIED" // 未指定
	AccountStatusDisabled    AccountStatus = "Disabled"    // 禁用
	AccountStatusEnabled     AccountStatus = "Enabled"     // 启用
)

func (c AccountStatus) String() string {
	return string(c)
}

// CommonStatus 通用状态
type CommonStatus int32

const (
	CommonStatusDisabled CommonStatus = 0 // 禁用
	CommonStatusEnabled  CommonStatus = 1 // 启用
)

// DNSRecordType DNS 记录类型
type DNSRecordType string

const (
	DNSRecordTypeUnspecified DNSRecordType = "UNSPECIFIED" // 未指定
	DNSRecordTypeA           DNSRecordType = "A"           // A 记录
	DNSRecordTypeAAAA        DNSRecordType = "AAAA"        // AAAA 记录
	DNSRecordTypeCNAME       DNSRecordType = "CNAME"       // CNAME 记录
	DNSRecordTypeMX          DNSRecordType = "MX"          // MX 记录
	DNSRecordTypeTXT         DNSRecordType = "TXT"         // TXT 记录
	DNSRecordTypeNS          DNSRecordType = "NS"          // NS 记录
)

// DBEngineType 数据库引擎类型
type DBEngineType string

const (
	DBEngineTypeUnspecified DBEngineType = "UNSPECIFIED" // 未指定
	DBEngineTypeMySQL       DBEngineType = "Mysql"       // MySQL
	DBEngineTypePostgreSQL  DBEngineType = "PostgreSQL"  // PostgreSQL
	DBEngineTypeSQLServer   DBEngineType = "SQLserver"   // SQL Server
	DBEngineTypeOracle      DBEngineType = "Oracle"      // Oracle
	DBEngineTypeMariaDB     DBEngineType = "MariaDB"     // MariaDB
)

// DeployStateType 部署状态
type DeployStateType string

const (
	DeployStateTypeUnspecified DeployStateType = "Unspecified" // 未指定
	DeployStateTypePending     DeployStateType = "Pending"     // 待部署
	DeployStateTypeCreating    DeployStateType = "Creating"    // 创建中
	DeployStateTypeDeploying   DeployStateType = "Deploying"   // 部署中
	DeployStateTypePaused      DeployStateType = "Paused"      // 暂停中
	DeployStateTypeActivate    DeployStateType = "Activate"    // 已部署
	DeployStateTypeFailed      DeployStateType = "Failed"      // 部署失败
	DeployStateTypeDeleted     DeployStateType = "Deleted"     // 已删除
)

type CertificateStatusType string

const (
	CertificateStatusTypePendingValidation  CertificateStatusType = "PENDING_VALIDATION"   // 证书等待验证
	CertificateStatusTypeIssued             CertificateStatusType = "ISSUED"               // 证书已签发
	CertificateStatusTypeInactive           CertificateStatusType = "INACTIVE"             // 证书未激活
	CertificateStatusTypeExpired            CertificateStatusType = "EXPIRED"              // 证书已过期
	CertificateStatusTypeValidationTimedOut CertificateStatusType = "VALIDATION_TIMED_OUT" // 验证超时
	CertificateStatusTypeRevoked            CertificateStatusType = "REVOKED"              // 证书已撤销
	CertificateStatusTypeFailed             CertificateStatusType = "FAILED"               // 证书申请失败
)

type CertificateType string

const (
	CertificateTypeUpload CertificateType = "upload"
	CertificateTypeApply  CertificateType = "apply"
)

// Operation 资源操作类型，格式为 "<资源类>.<方法名>"
// 与 sdk/driver.go 中各接口方法一一对应：
//
//	IZoneManager    → zone.*
//	IDNSManager     → dns.*
//	ICDNManager     → cdn.*
//	ICertManager    → cert.*
//	IFinanceManager → finance.*
type Operation string

func (o Operation) String() string {
	return string(o)
}

const (
	// ==================== Zone（IZoneManager）====================
	OpZoneGet     Operation = "zone.get"
	OpZoneCreate  Operation = "zone.create"
	OpZoneDelete  Operation = "zone.delete"
	OpZoneGetNS   Operation = "zone.get_ns"
	OpZoneEnable  Operation = "zone.enable"
	OpZoneDisable Operation = "zone.disable"
	OpZoneUpdate  Operation = "zone.update"

	// ==================== DNS（IDNSManager）====================
	OpDNSList      Operation = "dns.list"
	OpDNSCreate    Operation = "dns.create"
	OpDNSGet       Operation = "dns.get"
	OpDNSUpdate    Operation = "dns.update"
	OpDNSDelete    Operation = "dns.delete"
	OpDNSImport    Operation = "dns.import"
	OpDNSDeleteAll Operation = "dns.delete_all"

	// ==================== CDN（ICDNManager）====================
	OpCDNGet     Operation = "cdn.get"
	OpCDNCreate  Operation = "cdn.create"
	OpCDNUpdate  Operation = "cdn.update"
	OpCDNDelete  Operation = "cdn.delete"
	OpCDNEnable  Operation = "cdn.enable"
	OpCDNDisable Operation = "cdn.disable"

	// CDN 缓存
	OpCDNRefresh Operation = "cdn.refresh"
	OpCDNPreload Operation = "cdn.preload"

	// CDN SSL
	OpCDNSSLGet Operation = "cdn.ssl_get"
	OpCDNSSLSet Operation = "cdn.ssl_set"

	// CDN 安全策略
	OpCDNSecurityPolicyGet    Operation = "cdn.security_policy_get"
	OpCDNSecurityPolicyCreate Operation = "cdn.security_policy_create"
	OpCDNSecurityPolicyUpdate Operation = "cdn.security_policy_update"
	OpCDNSecurityPolicyDelete Operation = "cdn.security_policy_delete"

	// ==================== Cert（ICertManager）====================
	OpCertUpload Operation = "cert.upload"
	OpCertUpdate Operation = "cert.update"
	OpCertGet    Operation = "cert.get"
	OpCertDelete Operation = "cert.delete"
	OpCertList   Operation = "cert.list"
	OpCertApply  Operation = "cert.apply"

	// ==================== Finance（IFinanceManager）====================
	OpFinanceGetBalance Operation = "finance.get_balance"
)

// GetResourceType 根据 Operation 返回对应的 ResourceType
func (o Operation) GetResourceType() ResourceType {
	switch o {
	case OpDNSList, OpDNSCreate, OpDNSGet, OpDNSUpdate, OpDNSDelete, OpDNSImport, OpDNSDeleteAll:
		return ResourceTypeDNS
	case OpCDNGet, OpCDNCreate, OpCDNUpdate, OpCDNDelete, OpCDNEnable, OpCDNDisable,
		OpCDNRefresh, OpCDNPreload, OpCDNSSLGet, OpCDNSSLSet,
		OpCDNSecurityPolicyGet, OpCDNSecurityPolicyCreate, OpCDNSecurityPolicyUpdate, OpCDNSecurityPolicyDelete:
		return ResourceTypeCDN
	case OpCertUpload, OpCertUpdate, OpCertGet, OpCertDelete, OpCertList, OpCertApply:
		return ResourceTypeCert
	case OpZoneGet, OpZoneCreate, OpZoneDelete, OpZoneGetNS, OpZoneEnable, OpZoneDisable, OpZoneUpdate:
		return ResourceTypeZone
	default:
		return ResourceTypeUnspecified
	}
}
