package dnsla

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla/internal"
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident  sdk.CDNIdent
	client *internal.Client
}

// ===== 站点管理 =====

func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[DNSla] CDN.Get - name: %s", s.ident.Name)
	return nil, fmt.Errorf("CDN.Get not implemented")
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[DNSla] CDN.Create - name: %s", config.Domain)
	return nil, fmt.Errorf("CDN.Create not implemented")
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[DNSla] CDN.Update - name: %s", config.Domain)
	return nil, fmt.Errorf("CDN.Update not implemented")
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] CDN.Delete - name: %s", s.ident.Name)
	return fmt.Errorf("CDN.Delete not implemented")
}

func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] CDN.Enable - name: %s", s.ident.Name)
	return fmt.Errorf("CDN.Enable not implemented")
}

func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] CDN.Disable - name: %s", s.ident.Name)
	return fmt.Errorf("CDN.Disable not implemented")
}

// ===== 缓存管理 =====

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[DNSla] CDN.Refresh - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Refresh not implemented")
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[DNSla] CDN.Preload - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Preload not implemented")
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[DNSla] CDN.SSLGet - name: %s", s.ident.Name)
	return nil, fmt.Errorf("CDN.SSLGet not implemented")
}

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] CDN.SSLSet - name: %s, enabled: %v", s.ident.Name, enabled)
	return fmt.Errorf("CDN.SSLSet not implemented")
}

// ===== 安全策略 =====

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[DNSla] CDN.SecurityPolicyGet - name: %s", s.ident.Name)
	return nil, fmt.Errorf("CDN.SecurityPolicyGet not implemented")
}

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] CDN.SecurityPolicyUpdate - name: %s", s.ident.Name)
	return fmt.Errorf("CDN.SecurityPolicyUpdate not implemented")
}

// ===== 监控指标 =====

func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident}
}

// ===== 访问日志 =====

func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident}
}

// WaitForReady DNSLA 是同步的，直接返回
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	return siteInfo, nil
}

// ============================================================================
// Metrics Service 实现（占位）
// ============================================================================

type metricsService struct {
	ident sdk.CDNIdent
}

func (m *metricsService) Get(ctx context.Context, metricType string, startTime, endTime int64) ([]sdk.MetricData, error) {
	return nil, fmt.Errorf("Get not implemented")
}

// ============================================================================
// Logs Service 实现（占位）
// ============================================================================

type logsService struct {
	ident sdk.CDNIdent
}

func (l *logsService) Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]sdk.LogEntry, error) {
	return nil, fmt.Errorf("Log not implemented")
}
