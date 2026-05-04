package tencent

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"fmt"
	"strings"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	cdn "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdn/v20180606"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident  sdk.CDNIdent
	client *cdn.Client
}

// ===== 站点管理 =====

func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Tencent] CDN.Get - name: %s", s.ident.Name)

	if s.ident.Name == "" {
		return nil, fmt.Errorf("tencent: domain is empty")
	}

	domainInfo, err := s.getDomainInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get domain info: %w", err)
	}

	siteInfo := s.convertToSiteInfo(domainInfo)
	log.GetLogger().InfoF("[Tencent] CDN.Get success - name: %s, status: %s", siteInfo.Domain, siteInfo.Status)
	return siteInfo, nil
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Tencent] CDN.Create - name: %s", config.Domain)

	if config.Domain == "" {
		return nil, fmt.Errorf("tencent: domain is empty")
	}

	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("tencent: origins cannot be empty")
	}

	existingDomain, err := s.getDomainInfo(ctx)
	if err == nil && existingDomain != nil {
		log.GetLogger().InfoF("[Tencent] CDN.Create - already exists: %s", config.Domain)
		return s.convertToSiteInfo(existingDomain), nil
	}

	req := s.buildAddDomainRequest(config)
	_, err = s.client.AddCdnDomain(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to create cdn domain: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] CDN.Create success - name: %s", config.Domain)

	s.ident.Name = config.Domain
	siteInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get created domain: %w", err)
	}

	return siteInfo, nil
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Tencent] CDN.Update - name: %s", config.Domain)

	if s.ident.Name == "" {
		return nil, fmt.Errorf("tencent: domain is empty")
	}

	req := s.buildUpdateDomainRequest(config)
	_, err := s.client.UpdateDomainConfig(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to update domain config: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] CDN.Update success - name: %s", config.Domain)
	return s.Get(ctx)
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] CDN.Delete - name: %s", s.ident.Name)

	if s.ident.Name == "" {
		return fmt.Errorf("tencent: domain is empty")
	}

	req := cdn.NewDeleteCdnDomainRequest()
	req.Domain = common.StringPtr(s.ident.Name)

	_, err := s.client.DeleteCdnDomain(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to delete cdn domain: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] CDN.Delete success - name: %s", s.ident.Name)
	return nil
}

func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] CDN.Enable - name: %s", s.ident.Name)
	return s.setDomainStatus(ctx, "start")
}

func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] CDN.Disable - name: %s", s.ident.Name)
	return s.setDomainStatus(ctx, "stop")
}

// ===== 缓存管理 =====

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Tencent] CDN.Refresh - name: %s, url_count: %d", s.ident.Name, len(urls))

	if len(urls) == 0 {
		return "", fmt.Errorf("tencent: refresh urls cannot be empty")
	}

	req := cdn.NewPurgeUrlsCacheRequest()
	req.Urls = common.StringPtrs(urls)

	resp, err := s.client.PurgeUrlsCache(req)
	if err != nil {
		return "", fmt.Errorf("tencent: failed to refresh cache: %w", err)
	}

	taskID := ""
	if resp.Response.TaskId != nil {
		taskID = *resp.Response.TaskId
	}

	log.GetLogger().InfoF("[Tencent] CDN.Refresh success - task_id: %s", taskID)
	return taskID, nil
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Tencent] CDN.Preload - name: %s, url_count: %d", s.ident.Name, len(urls))

	if len(urls) == 0 {
		return "", fmt.Errorf("tencent: preload urls cannot be empty")
	}

	req := cdn.NewPushUrlsCacheRequest()
	req.Urls = common.StringPtrs(urls)

	resp, err := s.client.PushUrlsCache(req)
	if err != nil {
		return "", fmt.Errorf("tencent: failed to preload cache: %w", err)
	}

	taskID := ""
	if resp.Response.TaskId != nil {
		taskID = *resp.Response.TaskId
	}

	log.GetLogger().InfoF("[Tencent] CDN.Preload success - task_id: %s", taskID)
	return taskID, nil
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[Tencent] CDN.SSLGet - name: %s", s.ident.Name)

	if s.ident.Name == "" {
		return nil, fmt.Errorf("tencent: domain is empty")
	}

	hasHTTPS := false
	log.GetLogger().InfoF("[Tencent] CDN.SSLGet - https detection not supported for BriefDomain")
	return &hasHTTPS, nil
}

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] CDN.SSLSet - name: %s, enabled: %v", s.ident.Name, enabled)

	if s.ident.Name == "" {
		return fmt.Errorf("tencent: domain is empty")
	}

	status := "off"
	if enabled {
		status = "on"
	}

	req := cdn.NewUpdateDomainConfigRequest()
	req.Domain = common.StringPtr(s.ident.Name)
	req.Https = &cdn.Https{}
	req.Https.Switch = common.StringPtr(status)

	_, err := s.client.UpdateDomainConfig(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to update https config: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] CDN.SSLSet success - enabled: %v", enabled)
	return nil
}

// ===== 安全策略 =====

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[Tencent] CDN.SecurityPolicyGet - name: %s", s.ident.Name)
	return nil, fmt.Errorf("tencent: security policy not implemented")
}

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] CDN.SecurityPolicyUpdate - name: %s", s.ident.Name)
	return fmt.Errorf("tencent: security policy not implemented")
}

// ===== 监控指标 =====

func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident}
}

// ===== 访问日志 =====

func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident}
}

// WaitForReady 腾讯云 CDN 是同步的，直接返回
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Tencent] CDN.WaitForReady - name: %s", siteInfo.Domain)
	// 腾讯云 CDN 操作是同步的，无需等待
	return siteInfo, nil
}

// ============================================================================
// 辅助函数 - 域名信息获取
// ============================================================================

func (s *cdnService) getDomainInfo(ctx context.Context) (*cdn.BriefDomain, error) {
	req := cdn.NewDescribeDomainsRequest()
	req.Filters = []*cdn.DomainFilter{
		{
			Name:  common.StringPtr("domain"),
			Value: common.StringPtrs([]string{s.ident.Name}),
			Fuzzy: common.BoolPtr(false),
		},
	}
	req.Limit = common.Int64Ptr(1)

	resp, err := s.client.DescribeDomains(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to describe domains: %w", err)
	}

	if resp.Response.Domains == nil || len(resp.Response.Domains) == 0 {
		return nil, fmt.Errorf("tencent: domain %s not found", s.ident.Name)
	}

	return resp.Response.Domains[0], nil
}

// ============================================================================
// 辅助函数 - 状态设置
// ============================================================================

func (s *cdnService) setDomainStatus(ctx context.Context, action string) error {
	if s.ident.Name == "" {
		return fmt.Errorf("tencent: domain is empty")
	}

	var err error
	switch action {
	case "start":
		req := cdn.NewStartCdnDomainRequest()
		req.Domain = common.StringPtr(s.ident.Name)
		_, err = s.client.StartCdnDomain(req)
		if err != nil {
			return fmt.Errorf("tencent: failed to start domain: %w", err)
		}
	case "stop":
		req := cdn.NewStopCdnDomainRequest()
		req.Domain = common.StringPtr(s.ident.Name)
		_, err = s.client.StopCdnDomain(req)
		if err != nil {
			return fmt.Errorf("tencent: failed to stop domain: %w", err)
		}
	default:
		return fmt.Errorf("tencent: invalid action %s", action)
	}

	log.GetLogger().InfoF("[Tencent] CDN.%s: success", strings.Title(action))
	return nil
}

// ============================================================================
// 辅助函数 - 请求构建
// ============================================================================

func (s *cdnService) buildAddDomainRequest(config *sdk.SiteConfig) *cdn.AddCdnDomainRequest {
	req := cdn.NewAddCdnDomainRequest()
	req.Domain = common.StringPtr(config.Domain)

	serviceType := "web"
	req.ServiceType = common.StringPtr(serviceType)

	req.Origin = &cdn.Origin{}
	origins := s.buildOrigins(config.Origins)
	req.Origin.Origins = common.StringPtrs(origins)
	req.Origin.OriginType = common.StringPtr("ip")

	return req
}

func (s *cdnService) buildUpdateDomainRequest(config *sdk.SiteConfig) *cdn.UpdateDomainConfigRequest {
	req := cdn.NewUpdateDomainConfigRequest()
	req.Domain = common.StringPtr(config.Domain)

	if len(config.Origins) > 0 {
		req.Origin = &cdn.Origin{}
		origins := s.buildOrigins(config.Origins)
		req.Origin.Origins = common.StringPtrs(origins)
		req.Origin.OriginType = common.StringPtr("ip")
	}

	return req
}

func (s *cdnService) buildOrigins(origins []sdk.Origin) []string {
	var originList []string
	for _, origin := range origins {
		if origin.Address != "" {
			originList = append(originList, origin.Address)
		}
	}
	return originList
}

// ============================================================================
// 辅助函数 - 数据转换
// ============================================================================

func (s *cdnService) convertToSiteInfo(domain *cdn.BriefDomain) *sdk.SiteInfo {
	if domain == nil {
		return nil
	}

	status := enums.DeployStateTypeFailed
	if domain.Status != nil {
		status = convertDomainStatus(*domain.Status)
	}

	var origins []sdk.Origin
	if domain.Origin != nil && domain.Origin.Origins != nil {
		for _, addr := range domain.Origin.Origins {
			if addr != nil {
				origins = append(origins, sdk.Origin{
					Address:  *addr,
					Type:     enums.DNSRecordTypeA,
					Priority: 0,
				})
			}
		}
	}

	return &sdk.SiteInfo{
		ID:        *domain.ResourceId,
		Domain:    s.ident.Name,
		CNAME:     getCNAME(domain),
		Status:    status,
		CreatedOn: time.Now(),
		OriginIps: origins,
	}
}

func convertDomainStatus(status string) enums.DeployStateType {
	switch status {
	case "online":
		return enums.DeployStateTypeActivate
	case "offline", "forbidden":
		return enums.DeployStateTypeFailed
	case "auditing", "checking":
		return enums.DeployStateTypePending
	case "rejected":
		return enums.DeployStateTypeFailed
	default:
		return enums.DeployStateTypePending
	}
}

func getCNAME(domain *cdn.BriefDomain) string {
	if domain == nil || domain.Cname == nil {
		return ""
	}
	return *domain.Cname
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
