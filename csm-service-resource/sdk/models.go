// Package sdk provides data models and utility functions for cloud resource operations.
package sdk

import (
	"csm-common/enums"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ============================================================================
// 通用工具函数
// ============================================================================

// Stringer 提供通用的 JSON 字符串转换方法
type Stringer interface {
	ToJSONRaw() string
}

// ToString 将任意结构体转换为格式化的 JSON 字符串（包级别辅助函数）
func ToString(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

// StringToPointer 将字符串转换为字符串指针
func StringToPointer(s string) *string {
	return &s
}

// ============================================================================
// Option 通用扩展选项
// ============================================================================

// Option 通用选项结构，用于所有 driver 资源操作接口的扩展参数
// 使用 map[string]string存储键值对，支持灵活的参数扩展
type Option struct {
	Key   string `json:"key"`   // 选项键名
	Value string `json:"value"` // 选项值
}

// NewOption 创建一个新的 Option
func NewOption(key string, value string) Option {
	return Option{Key: key, Value: value}
}

type Options []Option

// Get 获取 options 中指定参数
func (o Options) Get(key string) string {
	for _, option := range o {
		if option.Key == key {
			return option.Value
		}
	}
	return ""
}

// GetOptionValue 从变长参数 ...Option 中获取指定 key 的值
// 用法：value := GetOptionValue(opts, "keyName")
func GetOptionValue(opts []Option, key string) string {
	for _, opt := range opts {
		if opt.Key == key {
			return opt.Value
		}
	}
	return ""
}

// GetOptionValueOrDefault 从变长参数 ...Option 中获取指定 key 的值，如果不存在则返回默认值
// 用法：value := GetOptionValueOrDefault(opts, "keyName", "defaultValue")
func GetOptionValueOrDefault(opts []Option, key string, defaultValue string) string {
	for _, opt := range opts {
		if opt.Key == key {
			return opt.Value
		}
	}
	return defaultValue
}

// HasOption 检查是否包含指定的选项
func HasOption(opts []Option, key string) bool {
	for _, opt := range opts {
		if opt.Key == key {
			return true
		}
	}
	return false
}

// ============================================================================
// Driver 相关模型
// ============================================================================

// AccountValidate 账号验证结果
type AccountValidate struct {
	Valid   bool   `json:"valid"`   // 是否有效
	Message string `json:"message"` // 验证结果说明
}

// ============================================================================
// 资源标识符（用于 Driver 接口参数）
// ============================================================================

// ZoneIdent Zone 区域标识符
// 用于唯一标识一个 Zone 资源，支持通过 ID 或 Name（域名）进行查找
type ZoneIdent struct {
	ID   string `json:"id"`   // Zone ID（优先使用）
	Name string `json:"name"` // Zone Name（域名），当 ID 为空时使用
}

// DNSIdent DNS 区域标识符
// 用于唯一标识一个 DNS Zone 资源
type DNSIdent struct {
	ID   string `json:"id"`   // Zone ID（优先使用）
	Name string `json:"name"` // Zone Name（域名），当 ID 为空时使用
}

// CDNIdent CDN 站点标识符
// 用于唯一标识一个 CDN 站点资源
type CDNIdent struct {
	ID   string `json:"id"`   // Site ID（可选）
	Name string `json:"name"` // 域名（必填）
}

// CertIdent 证书标识符
// 用于唯一标识一个证书资源
type CertIdent struct {
	ID   string `json:"id"`   // Certificate ID（可选）
	Name string `json:"name"` // 关联域名（可选）
}

// ============================================================================
// CDN 资源相关模型
// ============================================================================

// --- CDN 站点基础信息 ---

// SiteConfig CDN 站点配置信息（用于创建/更新操作）
type SiteConfig struct {
	Domain        string   `json:"domain"`                  // 站点域名
	Origins       []Origin `json:"origins"`                 // 回源 IP 列表
	CNAME         *string  `json:"cname,omitempty"`         // CDN 分配的接入点
	CertificateID *string  `json:"certificateID,omitempty"` // 证书 ID
	Status        int32    `json:"status,omitempty"`        // 站点状态
	Remark        string   `json:"remark,omitempty"`        // 备注信息
}

// SiteInfo CDN 站点详细信息
type SiteInfo struct {
	ID          string                `json:"id"`
	Domain      string                `json:"domain"`
	CNAME       string                `json:"CNAME"`  // CDN 接入点
	Status      enums.DeployStateType `json:"status"` // active, paused, deleted, pending
	SslID       string                `json:"sslId"`
	SSLStatus   string                `json:"sslStatus"`
	ActivatedOn time.Time             `json:"activatedOn"`
	CreatedOn   time.Time             `json:"createdOn"`
	NameServers []string              `json:"nameServers"`
	OriginIps   []Origin              `json:"originIps"`
	Etag        *string               `json:"etag,omitempty"` // AWS 专用
}

// --- CDN 回源配置 ---

// Origin 回源配置
type Origin struct {
	Address  string              `json:"address"`  // 回源地址（IP 或域名）
	Port     *int                `json:"port"`     // 回源端口
	Type     enums.DNSRecordType `json:"type"`     // 类型：ip, domain
	Priority int                 `json:"priority"` // 优先级
}

// --- CDN 安全策略 ---

// PolicyRule 安全策略规则
type PolicyRule struct {
	Rules []Rule `json:"rules"`
}

// Rule 安全策略单条规则
type Rule struct {
	ID       string `json:"id"`
	Action   string `json:"action"`   // allow, block, challenge, js_challenge
	Field    string `json:"field"`    // ip, country, uri, user_agent
	Operator string `json:"operator"` // eq, ne, lt, lte, gt, gte, contains, matches
	Value    string `json:"value"`
}

// --- CDN 监控与日志 ---

// MetricData 监控指标数据
type MetricData struct {
	Timestamp int64   `json:"timestamp"` // 时间戳
	Metric    string  `json:"metric"`    // 指标名称
	Value     float64 `json:"value"`     // 指标值
	Unit      string  `json:"unit"`      // 单位
}

// LogEntry 访问日志条目
type LogEntry struct {
	Timestamp int64             `json:"timestamp"` // 时间戳
	Domain    string            `json:"domain"`    // 域名
	URL       string            `json:"url"`       // 请求 URL
	ClientIP  string            `json:"clientIp"`  // 客户端 IP
	Method    string            `json:"method"`    // HTTP 方法
	Status    int               `json:"status"`    // HTTP 状态码
	Bytes     int64             `json:"bytes"`     // 字节数
	UserAgent string            `json:"userAgent"`
	Referer   string            `json:"referer"`
	Cache     string            `json:"cache"` // HIT, MISS
	Extra     map[string]string `json:"extra"` // 扩展字段
}

// ============================================================================
// DNS 资源相关模型
// ============================================================================

// --- DNS Zone 信息 ---

// ZoneInfo DNS 区域信息
type ZoneInfo struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Status  string    `json:"status"`      // active, pending, deleted
	NS      []string  `json:"nameServers"` // Nameserver 列表
	Created time.Time `json:"createdOn"`
}

// ZoneNSStatus DNS 区域 NS 状态
type ZoneNSStatus struct {
	ZoneID              string   `json:"zone_id,omitempty"`
	ZoneName            string   `json:"zoneName"`
	NameServers         []string `json:"nameServers"`
	OriginalNameServers []string `json:"original_name_servers,omitempty"`
	Status              string   `json:"status"` // initializing, pending, active, moved
}

// ZoneConfig Zone 配置信息
type ZoneConfig struct {
	ID     string `json:"id"`
	Domain string `json:"domain"`
	Status int32  `json:"status"` // 1: active, 0: paused, -1: deleted
	Remark string `json:"remark"`
}

// --- DNS 记录 ---

// DNSRecord DNS 记录
type DNSRecord struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"` // A, AAAA, CNAME, MX, TXT, NS, SRV, PTR
	Content    string    `json:"content"`
	Proxiable  bool      `json:"proxiable"` // 是否可开启 CDN 代理
	Proxied    bool      `json:"proxied"`   // true=开启代理，false=仅 DNS
	TTL        int       `json:"ttl"`
	Priority   int       `json:"priority,omitempty"` // MX 记录优先级
	Weight     int       `json:"weight,omitempty"`   // SRV 记录权重
	Port       int       `json:"port,omitempty"`     // SRV 记录端口
	Comment    *string   `json:"comment,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	CreatedOn  time.Time `json:"createdOn"`
	ModifiedOn time.Time `json:"modifiedOn"`
}

// --- DNS 操作选项 ---

// ListRecordsOptions 列出 DNS 记录的可选过滤参数
type ListRecordsOptions struct {
	Type    string `json:"type,omitempty"`     // 记录类型过滤
	Page    int    `json:"page,omitempty"`     // 页码
	PerPage int    `json:"per_page,omitempty"` // 每页数量
}

// DeleteAllRecordsInput 删除所有 DNS 记录输入参数
type DeleteAllRecordsInput struct {
	// 空结构体，表示删除当前 zone 下的所有记录
}

// ============================================================================
// 证书相关模型
// ============================================================================

// CertInfo 证书信息
type CertInfo struct {
	ID *string `json:"id,omitempty"` // 由于不同平台的 CertificateId 类型不一致，故增加一个 ID 字段来进行统一为 string 类型
	// 证书类型
	CertType enums.CertificateType `json:"cert_type,omitempty"`
	// 如果是申请证书，则为申请的订单 ID
	OrderID *string `json:"order_id,omitempty"`
	// {"en":"Certificate name","zh_CN":"证书名称。"}
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// {"en":"Comment","zh_CN":"备注信息。"}
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty" require:"true"`
	// {"en":"Certificate serial","zh_CN":"证书序列号。"}
	Serial *string `json:"serial,omitempty" xml:"serial,omitempty" require:"true"`
	// {"en":"Issue Date","zh_CN":"签发时间。"}
	NotBefore *string `json:"notBefore,omitempty" xml:"notBefore,omitempty" require:"true"`
	// {"en":"Expiration Date","zh_CN":"到期时间。"}
	NotAfter *string `json:"notAfter,omitempty" xml:"notAfter,omitempty" require:"true"`
	// {"en":"Issuer","zh_CN":"签发者。"}
	Issuer *string `json:"issuer,omitempty" xml:"issuer,omitempty" require:"true"`
	// {"en":"Common name","zh_CN":"证书绑定的主域名。"}
	CommonName *string `json:"commonName,omitempty" xml:"commonName,omitempty" require:"true"`
	// {"en":"Subject Alternative Names","zh_CN":"证书绑定的附加域名列表。"}
	SubjectAlternativeNames []string `json:"subjectAlternativeNames"`

	// ========== aws 专有字段 ==========
	CNAMEName  *string `json:"cnameName,omitempty"`
	CNAMEValue *string `json:"cnameValue,omitempty"`
	/**
	PENDING_VALIDATION - 证书等待验证
	ISSUED - 证书已签发
	INACTIVE - 证书未激活
	EXPIRED - 证书已过期
	VALIDATION_TIMED_OUT - 验证超时
	REVOKED - 证书已撤销
	FAILED - 证书申请失败
	*/
	CertificateStatus enums.CertificateStatusType `json:"certificateStatus"`
}

type CertificateRequest struct {
	ID          *int   `json:"id,omitempty"`
	Name        string `json:"name,omitempty" require:"true"`
	Certificate string `json:"certificate,omitempty" require:"true"`
	PrivateKey  string `json:"privateKey,omitempty"`
	CsrId       string `json:"csrId,omitempty"`
	Comment     string `json:"comment,omitempty"`
}

// ============================================================================
// 存储资源相关模型
// ============================================================================

// BucketInfo 对象存储 Bucket 信息
type BucketInfo struct {
	Name         string    `json:"name"`
	Region       string    `json:"region"`
	StorageClass string    `json:"storageClass"` // STANDARD, IA, ARCHIVE
	CreatedAt    time.Time `json:"createdAt"`
	PublicRead   bool      `json:"publicRead"`
	Endpoint     string    `json:"endpoint"`
}

// FileSystemInfo NAS 文件系统信息
type FileSystemInfo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Region      string    `json:"region"`
	Protocol    string    `json:"protocol"` // NFS, SMB
	CapacityGB  int64     `json:"capacityGb"`
	UsedGB      int64     `json:"usedGb"`
	Status      string    `json:"status"` // Creating, Running, Deleting
	MountTarget string    `json:"mountTarget"`
	CreatedAt   time.Time `json:"createdAt"`
}

// ============================================================================
// 数据库资源相关模型
// ============================================================================

// InstanceInfo 数据库实例信息
type InstanceInfo struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Region         string            `json:"region"`
	Engine         string            `json:"engine"` // MySQL, PostgreSQL, SQLServer, MariaDB, Oracle
	Version        string            `json:"version"`
	InstanceClass  string            `json:"instanceClass"` // 实例规格，如 db.t3.micro, db.r5.large
	CPU            int               `json:"cpu"`
	MemoryGB       float64           `json:"memoryGb"`
	StorageGB      int64             `json:"storageGb"`
	StorageType    string            `json:"storageType"` // SSD, HDD, GP2, IO1
	Status         string            `json:"status"`      // Creating, Running, Stopping, Stopped, Deleting, Rebooting
	Endpoint       string            `json:"endpoint"`    // 连接地址
	Port           int               `json:"port"`
	MasterUsername string            `json:"masterUsername"`
	MultiAZ        bool              `json:"multiAz"`      // 是否多可用区
	PublicAccess   bool              `json:"publicAccess"` // 是否公网访问
	AutoBackupDays int               `json:"autoBackupDays"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	Tags           map[string]string `json:"tags,omitempty"`
}

// DatabaseInfo 数据库信息（Instance 内的具体数据库）
type DatabaseInfo struct {
	Name      string    `json:"name"`
	Charset   string    `json:"charset"`   // 字符集，如 utf8, utf8mb4, latin1
	Collation string    `json:"collation"` // 排序规则，如 utf8_general_ci
	SizeMB    int64     `json:"sizeMb"`    // 数据库大小（MB）
	Tables    int       `json:"tables"`    // 表数量
	CreatedAt time.Time `json:"createdAt"`
}

// ============================================================================
// 已废弃的输入参数（向后兼容）
// ============================================================================

// CreateZoneInput 创建 DNS 区域输入参数（已废弃）
// Deprecated: Use ZoneIdent with IZoneManager.Create instead
type CreateZoneInput struct {
	Domain string `json:"domain"`
	Type   string `json:"type,omitempty"` // full 或 partial
}

// DeleteZoneInput 删除 DNS 区域输入参数（已废弃）
// Deprecated: Use ZoneIdent with IZoneManager.Delete instead
type DeleteZoneInput struct {
	ZoneID string `json:"zoneId"`
	Domain string `json:"domain,omitempty"`
}

// GetZoneInput 获取区域信息输入参数（已废弃）
// Deprecated: Use ZoneIdent with IZoneManager.Get instead
type GetZoneInput struct {
	ZoneID string `json:"zoneId"`
	Domain string `json:"domain,omitempty"`
}

// ListRecordsInput 列出 DNS 记录输入参数（已废弃）
// Deprecated: Use ListRecordsOptions directly with IDNSManager.RecordList
type ListRecordsInput struct {
	ZoneID  string `json:"zoneId"`
	Domain  string `json:"domain,omitempty"`
	Type    string `json:"type,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

// CreateRecordInput 创建 DNS 记录输入参数
type CreateRecordInput struct {
	Record *DNSRecord `json:"record"`
}

// UpdateRecordInput 更新 DNS 记录输入参数
type UpdateRecordInput struct {
	Record *DNSRecord `json:"record"`
}

// DeleteRecordInput 删除 DNS 记录输入参数
type DeleteRecordInput struct {
	RecordID string `json:"recordId"`
}

// ImportRecordsInput 批量导入 DNS 记录输入参数
type ImportRecordsInput struct {
	Records   []*DNSRecord `json:"records"`
	Overwrite bool         `json:"overwrite,omitempty"`
}

// ============================================================================
// 验证方法
// ============================================================================

// Validate 验证 Origin 字段是否有效
func (o *Origin) Validate() error {
	if o.Address == "" {
		return errors.New("address is required")
	}
	p := *o.Port
	if p < 1 || p > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	if o.Type != "" && o.Type != "ip" && o.Type != "domain" {
		return errors.New("type must be 'ip' or 'domain'")
	}
	return nil
}

// Validate 验证 DNS 记录字段是否有效
func (d *DNSRecord) Validate() error {
	if d.Name == "" {
		return errors.New("name is required")
	}
	if d.Type == "" {
		return errors.New("type is required")
	}
	if d.Content == "" {
		return errors.New("content is required")
	}

	// 验证记录类型
	validTypes := map[string]bool{
		"A": true, "AAAA": true, "CNAME": true, "MX": true,
		"TXT": true, "NS": true, "SRV": true, "PTR": true,
	}
	if !validTypes[strings.ToUpper(d.Type)] {
		return fmt.Errorf("invalid record type: %s", d.Type)
	}

	// 验证 TTL 范围
	if d.TTL < 1 || d.TTL > 86400 {
		return errors.New("TTL must be between 1 and 86400")
	}

	return nil
}

// IsValid 检查站点状态是否有效
func (s *SiteInfo) IsValid() bool {
	return s.Status == "active" || s.Status == "pending"
}

// ============================================================================
// Stringer 实现
// ============================================================================

func (s *SiteInfo) ToJSONRaw() string {
	return ToString(*s)
}

func (d *DNSRecord) ToJSONRaw() string {
	return ToString(*d)
}

func (d *CertInfo) ToJSONRaw() string {
	return ToString(*d)
}

func (d *ZoneInfo) ToJSONRaw() string {
	return ToString(*d)
}

func (d *ZoneNSStatus) ToJSONRaw() string {
	return ToString(*d)
}

// ============================================================================
// 财务资源相关模型
// ============================================================================

// --- 账户余额 ---

// AccountBalance 账户余额信息
type AccountBalance struct {
	AvailableBalance string `json:"availableBalance"` // 可用余额
	CashBalance      string `json:"cashBalance"`      // 现金余额
	CreditBalance    string `json:"creditBalance"`    // 信用额度
	FrozenBalance    string `json:"frozenBalance"`    // 冻结金额
	Currency         string `json:"currency"`         // 币种：CNY, USD, EUR
	LastUpdated      int64  `json:"lastUpdated"`      // 最后更新时间戳
}

// --- 充值管理 ---

// RechargeRequest 充值请求
type RechargeRequest struct {
	Amount        float64 `json:"amount"`        // 充值金额
	Currency      string  `json:"currency"`      // 币种
	PaymentMethod string  `json:"paymentMethod"` // 支付方式：Alipay, WeChat, BankTransfer, CreditCard
	OrderID       string  `json:"orderId"`       // 商户订单号（幂等性保证）
	Remark        string  `json:"remark"`        // 备注
}

// RechargeResult 充值结果
type RechargeResult struct {
	OrderID       string  `json:"orderId"`       // 订单 ID
	TransactionID string  `json:"transactionId"` // 交易流水号
	Amount        float64 `json:"amount"`        // 充值金额
	Status        string  `json:"status"`        // 状态：Pending, Success, Failed
	PaidAt        int64   `json:"paidAt"`        // 支付时间
	Message       string  `json:"message"`       // 结果说明
}

// --- 消费汇总 ---

// ConsumptionSummaryRequest 消费汇总请求
type ConsumptionSummaryRequest struct {
	StartTime   int64  `json:"startTime"`   // 开始时间戳
	EndTime     int64  `json:"endTime"`     // 结束时间戳
	ProductType string `json:"productType"` // 产品类型（可选）：CDN, DNS, Storage, Compute
	Region      string `json:"region"`      // 区域（可选）
	ProjectID   string `json:"projectId"`   // 项目 ID（可选）
}

// ConsumptionSummary 消费汇总
type ConsumptionSummary struct {
	TotalAmount      float64            `json:"totalAmount"`      // 总消费金额
	CashAmount       float64            `json:"cashAmount"`       // 现金消费
	CreditAmount     float64            `json:"creditAmount"`     // 信用额度消费
	CouponAmount     float64            `json:"couponAmount"`     // 代金券抵扣
	Currency         string             `json:"currency"`         // 币种
	StartTime        int64              `json:"startTime"`        // 统计开始时间
	EndTime          int64              `json:"endTime"`          // 统计结束时间
	ProductBreakdown []ProductBreakdown `json:"productBreakdown"` // 产品分类明细
}

// ProductBreakdown 产品分类明细
type ProductBreakdown struct {
	ProductType string  `json:"productType"` // 产品类型
	Amount      float64 `json:"amount"`      // 消费金额
	Percentage  float64 `json:"percentage"`  // 占比（%）
	Usage       float64 `json:"usage"`       // 使用量（如流量 GB、请求次数等）
	Unit        string  `json:"unit"`        // 单位
}

// --- 用量明细 ---

// UsageDetailsRequest 用量明细请求
type UsageDetailsRequest struct {
	StartTime   int64  `json:"startTime"`   // 开始时间戳
	EndTime     int64  `json:"endTime"`     // 结束时间戳
	ProductType string `json:"productType"` // 产品类型
	ResourceID  string `json:"resourceId"`  // 资源 ID（可选）
	Page        int    `json:"page"`        // 页码
	PageSize    int    `json:"pageSize"`    // 每页数量
}

// UsageDetail 用量明细
type UsageDetail struct {
	ID           string            `json:"id"`           // 记录 ID
	ProductType  string            `json:"productType"`  // 产品类型
	ResourceID   string            `json:"resourceId"`   // 资源 ID
	ResourceName string            `json:"resourceName"` // 资源名称
	UsageType    string            `json:"usageType"`    // 用量类型：Traffic, Request, Storage, Duration
	Usage        float64           `json:"usage"`        // 使用量
	Unit         string            `json:"unit"`         // 单位：GB, 万次，GB*天，小时
	Price        float64           `json:"price"`        // 单价
	Amount       float64           `json:"amount"`       // 金额
	BillingTime  int64             `json:"billingTime"`  // 计费时间
	Region       string            `json:"region"`       // 区域
	Tags         map[string]string `json:"tags"`         // 标签
}

// --- 交易记录 ---

// TransactionRecordsRequest 交易记录请求
type TransactionRecordsRequest struct {
	StartTime       int64  `json:"startTime"`       // 开始时间戳
	EndTime         int64  `json:"endTime"`         // 结束时间戳
	TransactionType string `json:"transactionType"` // 交易类型：Recharge, Consumption, Refund, Adjustment
	Page            int    `json:"page"`            // 页码
	PageSize        int    `json:"pageSize"`        // 每页数量
}

// TransactionRecordsResponse 交易记录响应
type TransactionRecordsResponse struct {
	Records    []TransactionRecord `json:"records"`    // 交易记录列表
	Total      int64               `json:"total"`      // 总记录数
	TotalPages int                 `json:"totalPages"` // 总页数
}

// TransactionRecord 交易记录
type TransactionRecord struct {
	TransactionID   string  `json:"transactionId"`   // 交易流水号
	OrderID         string  `json:"orderId"`         // 订单 ID
	Type            string  `json:"type"`            // 类型：Recharge, Consumption, Refund, Adjustment, Transfer
	Amount          float64 `json:"amount"`          // 金额（正数为收入，负数为支出）
	BalanceAfter    float64 `json:"balanceAfter"`    // 交易后余额
	Currency        string  `json:"currency"`        // 币种
	Status          string  `json:"status"`          // 状态：Success, Pending, Failed, Cancelled
	Description     string  `json:"description"`     // 交易描述
	TransactionTime int64   `json:"transactionTime"` // 交易时间
	PaymentMethod   string  `json:"paymentMethod"`   // 支付方式（仅充值）
	Remarks         string  `json:"remarks"`         // 备注
}

// --- 发票管理 ---

// InvoiceRequest 发票请求
type InvoiceRequest struct {
	InvoiceID string `json:"invoiceId"` // 发票 ID（查询/下载用）
	Month     string `json:"month"`     // 开票月份：2024-01
}

// InvoiceInfo 发票信息
type InvoiceInfo struct {
	InvoiceID      string  `json:"invoiceId"`      // 发票 ID
	InvoiceCode    string  `json:"invoiceCode"`    // 发票代码
	InvoiceNumber  string  `json:"invoiceNumber"`  // 发票号码
	InvoiceType    string  `json:"invoiceType"`    // 类型：Electronic, Paper
	Amount         float64 `json:"amount"`         // 开票金额
	TaxAmount      float64 `json:"taxAmount"`      // 税额
	Status         string  `json:"status"`         // 状态：Requested, Issued, Delivered
	IssueDate      int64   `json:"issueDate"`      // 开票日期
	DownloadURL    string  `json:"downloadUrl"`    // 电子发票下载地址
	DeliveryStatus string  `json:"deliveryStatus"` // 物流状态（纸质发票）
	TrackingNumber string  `json:"trackingNumber"` // 物流单号
}
