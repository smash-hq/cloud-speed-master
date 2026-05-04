// Package sdk provides a unified interface for cloud resource operations across multiple vendors.
package sdk

import (
	"context"
	"csm-common/enums"
)

// ============================================================================
// Driver 基础接口
// ============================================================================

// Driver 是所有云资源驱动的顶层接口
// 每个厂商实现此接口，提供获取各种资源实例的方法
type Driver interface {
	Name() string
	Types() []enums.ResourceType
	Validate(ctx context.Context) (AccountValidate, error)
	ToJSONRaw() string

	// Zone 获取 Zone 资源管理接口
	Zone(ident ZoneIdent) IZoneManager

	// DNS 获取 DNS 记录管理接口
	DNS(ident DNSIdent) IDNSManager

	// CDN 获取 CDN 站点管理接口
	CDN(ident CDNIdent) ICDNManager

	// Cert 获取证书管理接口
	Cert(ident CertIdent) ICertManager

	// Finance 获取财务管理接口（新增）
	Finance() IFinanceManager
}

// ============================================================================
// Zone 接口（域名区域管理）
// ============================================================================

// IZoneManager Zone 管理器接口
// 负责 Zone 的生命周期管理和配置
type IZoneManager interface {
	// Get 获取 Zone 详细信息
	Get(ctx context.Context, opts ...Option) (*ZoneInfo, error)

	// Create 创建 Zone
	Create(ctx context.Context, opts ...Option) (*ZoneInfo, error)

	// Delete 删除 Zone
	Delete(ctx context.Context, opts ...Option) error

	// GetNS 获取 Nameserver 信息
	GetNS(ctx context.Context, opts ...Option) (*ZoneNSStatus, error)

	// Enable 启用 Zone
	Enable(ctx context.Context, opts ...Option) error

	// Disable 停用 Zone
	Disable(ctx context.Context, opts ...Option) error

	// Update 更新 Zone 配置
	Update(ctx context.Context, config *ZoneConfig, opts ...Option) (*ZoneInfo, error)
}

// ============================================================================
// DNS 接口（DNS 记录管理）
// ============================================================================

// IDNSManager DNS 记录管理器接口
// 统一管理 DNS 记录，包含单条和批量操作
type IDNSManager interface {
	// List 获取记录列表
	List(ctx context.Context, opts *ListRecordsOptions, extraOpts ...Option) ([]*DNSRecord, error)

	// Create 创建单条记录
	Create(ctx context.Context, record *DNSRecord, opts ...Option) (string, error)

	// Get 获取单条记录详情
	Get(ctx context.Context, recordID string, opts ...Option) (*DNSRecord, error)

	// Update 更新单条记录
	Update(ctx context.Context, record *DNSRecord, opts ...Option) error

	// Delete 删除单条记录
	Delete(ctx context.Context, recordID string, opts ...Option) error

	// Import 批量导入记录
	Import(ctx context.Context, records []*DNSRecord, overwrite bool, opts ...Option) error

	// DeleteAll 删除所有记录（可按条件过滤）
	DeleteAll(ctx context.Context, filter *DeleteAllRecordsInput, opts ...Option) error
}

// ============================================================================
// CDN 接口（CDN 站点管理）
// ============================================================================

// ICDNManager CDN 站点管理器接口
// 统一管理 CDN 站点的所有操作
type ICDNManager interface {
	/*
		===== 站点管理 =====
	*/
	Get(ctx context.Context, opts ...Option) (*SiteInfo, error)
	Create(ctx context.Context, config *SiteConfig, opts ...Option) (*SiteInfo, error)
	Update(ctx context.Context, config *SiteConfig, opts ...Option) (*SiteInfo, error)
	Delete(ctx context.Context, opts ...Option) error
	Enable(ctx context.Context, opts ...Option) error
	Disable(ctx context.Context, opts ...Option) error

	// WaitForReady 等待资源部署完成（用于异步部署场景如 AWS CloudFront）
	// timeout: 超时时间，siteInfo: 当前站点信息
	WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *SiteInfo) (*SiteInfo, error)

	/*
		===== 缓存管理 =====
	*/
	Refresh(ctx context.Context, urls []string, opts ...Option) (string, error)
	Preload(ctx context.Context, urls []string, opts ...Option) (string, error)

	/*
		===== SSL/HTTPS 配置 =====
	*/
	SSLGet(ctx context.Context, opts ...Option) (*bool, error)
	SSLSet(ctx context.Context, enabled bool, opts ...Option) error

	/*
		===== 安全策略（属于 CDN 子功能）=====
	*/
	SecurityPolicyGet(ctx context.Context, opts ...Option) (*PolicyRule, error)
	SecurityPolicyUpdate(ctx context.Context, policy *PolicyRule, opts ...Option) error

	/*
		===== 监控指标 =====
	*/
	Metrics() IMetricsManager

	/*
		===== 访问日志 =====
	*/
	Logs() ILogsManager
}

// IMetricsManager 监控指标管理器接口
type IMetricsManager interface {
	Get(ctx context.Context, metricType string, startTime, endTime int64) ([]MetricData, error)
}

// ILogsManager 访问日志管理器接口
type ILogsManager interface {
	Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]LogEntry, error)
}

// ============================================================================
// Cert 接口（证书管理）
// ============================================================================

// ICertManager 证书管理器接口
// 独立管理证书（不依赖 CDN）
type ICertManager interface {
	// Upload 上传证书
	Upload(ctx context.Context, cert *CertificateRequest, opts ...Option) (*CertInfo, error)

	// Update 更新证书
	Update(ctx context.Context, cert *CertificateRequest, opts ...Option) (*CertInfo, error)

	// Get 获取证书信息
	Get(ctx context.Context, opts ...Option) (*CertInfo, error)

	// Delete 删除证书
	Delete(ctx context.Context, opts ...Option) error

	// List 列出证书列表
	List(ctx context.Context, opts ...Option) ([]*CertInfo, error)

	// Apply 证书申请接口
	Apply(ctx context.Context, opts ...Option) (*CertInfo, error)
}

// ============================================================================
// Finance 接口（财务管理）
// ============================================================================

// IFinanceManager 财务管理器接口
// 统一管理云厂商账号的余额、充值、消费等财务操作
type IFinanceManager interface {
	/*
		===== 账户余额 =====
	*/
	// GetBalance 获取账户余额信息
	GetBalance(ctx context.Context, opts ...Option) (*AccountBalance, error)
}
