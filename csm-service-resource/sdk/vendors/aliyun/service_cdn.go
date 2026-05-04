package aliyun

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"fmt"
	"strings"
	"time"

	cdn20180510 "github.com/alibabacloud-go/cdn-20180510/v4/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident  sdk.CDNIdent
	client *cdn20180510.Client
}

// ===== 站点管理 =====

func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Get - name: %s", s.ident.Name)

	domain := s.ident.Name
	client := s.client

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 获取 CDN 域名详情
	req := &cdn20180510.DescribeCdnDomainDetailRequest{
		DomainName: tea.String(domain),
	}

	runtime := &util.RuntimeOptions{}

	var siteInfo *sdk.SiteInfo
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeCdnDomainDetailWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil || body.GetDomainDetailModel == nil {
			return fmt.Errorf("aliyun: empty response body or domain details")
		}

		model := body.GetDomainDetailModel

		// 解析源站信息
		var originIps []sdk.Origin
		if model.SourceModels != nil && len(model.SourceModels.SourceModel) > 0 {
			for _, source := range model.SourceModels.SourceModel {
				if source != nil {
					port := int(tea.Int32Value(source.Port))
					var portPtr *int
					if port > 0 {
						portPtr = &port
					}

					originIps = append(originIps, sdk.Origin{
						Address:  tea.StringValue(source.Content),
						Port:     portPtr,
						Type:     enums.DNSRecordType(tea.StringValue(source.Type)),
						Priority: 1, // 默认优先级
					})
				}
			}
		}

		// 解析创建时间和激活时间
		createdTime, _ := parseAliyunCDNTime(tea.StringValue(model.GmtCreated))
		modifiedTime, _ := parseAliyunCDNTime(tea.StringValue(model.GmtModified))

		// 判断状态
		status := tea.StringValue(model.DomainStatus)
		var deployStatus enums.DeployStateType
		switch status {
		case "online":
			deployStatus = enums.DeployStateTypeActivate
		case "offline":
			deployStatus = enums.DeployStateTypeUnspecified // 或者 PENDING
		case "configuring", "checking":
			deployStatus = enums.DeployStateTypePending
		case "configure_failed", "checkFailed":
			deployStatus = enums.DeployStateTypeFailed
		case "deleting", "stopping":
			deployStatus = enums.DeployStateTypeDeleted
		default:
			deployStatus = enums.DeployStateTypeUnspecified
		}

		// 判断 HTTPS 状态
		httpsStatus := tea.StringValue(model.ServerCertificateStatus)
		sslStatus := "disabled"
		if httpsStatus == "on" {
			sslStatus = "enabled"
		}

		siteInfo = &sdk.SiteInfo{
			ID:          domain,
			Domain:      domain,
			CNAME:       tea.StringValue(model.Cname),
			Status:      deployStatus,
			SSLStatus:   sslStatus,
			CreatedOn:   createdTime,
			ActivatedOn: modifiedTime,
			OriginIps:   originIps,
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] CDN.Get failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Get success - name: %s, status: %s", domain, siteInfo.Status)
	return siteInfo, nil
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Create - name: %s", config.Domain)

	domain := config.Domain
	client := s.client

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("aliyun: origins cannot be empty")
	}

	// 构建回源地址字符串（多个用逗号分隔）
	var sourceBuilder strings.Builder
	for i, origin := range config.Origins {
		if i > 0 {
			sourceBuilder.WriteString(",")
		}
		sourceBuilder.WriteString(origin.Address)
	}

	// 添加 CDN 域名
	req := &cdn20180510.AddCdnDomainRequest{
		DomainName: tea.String(domain),
		Sources:    tea.String(sourceBuilder.String()),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.AddCdnDomainWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] CDN.Create failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Create success - name: %s", domain)
	return s.Get(ctx)
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Update - name: %s", config.Domain)

	domain := config.Domain
	client := s.client

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("aliyun: origins cannot be empty")
	}

	// 构建回源地址字符串
	var sourceBuilder strings.Builder
	for i, origin := range config.Origins {
		if i > 0 {
			sourceBuilder.WriteString(",")
		}
		sourceBuilder.WriteString(origin.Address)
	}

	// 修改 CDN 域名配置
	req := &cdn20180510.ModifyCdnDomainRequest{
		DomainName: tea.String(domain),
		Sources:    tea.String(sourceBuilder.String()),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.ModifyCdnDomainWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] CDN.Update failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Update success - name: %s", domain)
	return s.Get(ctx)
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] CDN.Delete - name: %s", s.ident.Name)

	domain := s.ident.Name
	client := s.client

	if domain == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 删除 CDN 域名
	req := &cdn20180510.DeleteCdnDomainRequest{
		DomainName: tea.String(domain),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.DeleteCdnDomainWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] CDN.Delete failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Delete success - name: %s", domain)
	return nil
}

func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] CDN.Enable - name: %s", s.ident.Name)

	domain := s.ident.Name
	client := s.client

	if domain == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 启动 CDN 域名
	req := &cdn20180510.StartCdnDomainRequest{
		DomainName: tea.String(domain),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.StartCdnDomainWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] CDN.Enable failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Enable success - name: %s", domain)
	return nil
}

func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] CDN.Disable - name: %s", s.ident.Name)

	domain := s.ident.Name
	client := s.client

	if domain == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 停用 CDN 域名
	req := &cdn20180510.StopCdnDomainRequest{
		DomainName: tea.String(domain),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.StopCdnDomainWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] CDN.Disable failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Disable success - name: %s", domain)
	return nil
}

// ===== 缓存管理 =====

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Refresh - name: %s, url_count: %d", s.ident.Name, len(urls))

	client := s.client

	if len(urls) == 0 {
		return "", fmt.Errorf("aliyun: refresh URLs cannot be empty")
	}

	// 刷新缓存
	req := &cdn20180510.RefreshObjectCachesRequest{
		ObjectPath: tea.String(strings.Join(urls, "\n")),
	}

	runtime := &util.RuntimeOptions{}
	var refreshId string

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.RefreshObjectCachesWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		refreshId = tea.StringValue(resp.Body.RefreshTaskId)
		return nil
	}()

	if tryErr != nil {
		return "", fmt.Errorf("[Aliyun] CDN.Refresh failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Refresh success - task_id: %s", refreshId)
	return refreshId, nil
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Preload - name: %s, url_count: %d", s.ident.Name, len(urls))

	client := s.client

	if len(urls) == 0 {
		return "", fmt.Errorf("aliyun: preload URLs cannot be empty")
	}

	// 预热缓存
	req := &cdn20180510.PushObjectCacheRequest{
		ObjectPath: tea.String(strings.Join(urls, "\n")),
	}

	runtime := &util.RuntimeOptions{}
	var preloadId string

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.PushObjectCacheWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		preloadId = tea.StringValue(resp.Body.PushTaskId)
		return nil
	}()

	if tryErr != nil {
		return "", fmt.Errorf("[Aliyun] CDN.Preload failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.Preload success - task_id: %s", preloadId)
	return preloadId, nil
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.SSLGet - name: %s", s.ident.Name)

	// 直接通过 Get 获取 HTTPS 状态
	siteInfo, err := s.Get(ctx)
	if err != nil {
		// 如果域名不存在或其他错误，默认返回 false
		enabled := false
		return &enabled, nil
	}

	// 从 SSLStatus 判断是否启用 HTTPS
	httpsEnabled := siteInfo.SSLStatus == "enabled"
	log.GetLogger().InfoF("[Aliyun] CDN.SSLGet success - enabled: %v", httpsEnabled)
	return &httpsEnabled, nil
}

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] CDN.SSLSet - name: %s, enabled: %v", s.ident.Name, enabled)

	domain := s.ident.Name
	client := s.client

	if domain == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 注意：完整实现需要证书名称和内容，这些应该通过 opts 或配置传入
	// 这里仅实现禁用功能，启用需要额外参数
	if enabled {
		log.GetLogger().WarnF("[Aliyun] CDN.SSLSet: enabling HTTPS requires certName and certContent via options")
		return fmt.Errorf("[Aliyun] CDN.SSLSet: enabling HTTPS requires certificate name and content, please provide via options")
	}

	// 禁用 HTTPS - 使用 BatchSetCdnDomainServerCertificate API
	req := &cdn20180510.BatchSetCdnDomainServerCertificateRequest{
		DomainName:  tea.String(domain),
		SSLProtocol: tea.String("off"),
		ForceSet:    tea.String("1"),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.BatchSetCdnDomainServerCertificateWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		// 检查响应状态
		if resp.StatusCode == nil || *resp.StatusCode != 200 {
			return fmt.Errorf("aliyun: SSL disable failed with status code %d", tea.Int32Value(resp.StatusCode))
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] CDN.SSLSet failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] CDN.SSLSet success - name: %s", domain)
	return nil
}

// ===== 安全策略 =====

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.SecurityPolicyGet - name: %s", s.ident.Name)

	// TODO: 实现获取安全策略（IP 黑名单等）
	return nil, fmt.Errorf("[Aliyun] CDN.SecurityPolicyGet not implemented")
}

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] CDN.SecurityPolicyUpdate - name: %s", s.ident.Name)

	// TODO: 实现更新安全策略
	return fmt.Errorf("[Aliyun] CDN.SecurityPolicyUpdate not implemented")
}

// ===== 监控指标 =====

func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident, client: s.client}
}

// ===== 访问日志 =====

func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident, client: s.client}
}

// ============================================================================
// Metrics Service 实现
// ============================================================================

type metricsService struct {
	ident  sdk.CDNIdent
	client *cdn20180510.Client
}

func (m *metricsService) Get(ctx context.Context, metricType string, startTime, endTime int64) ([]sdk.MetricData, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Metrics.Get - name: %s, type: %s", m.ident.Name, metricType)

	domain := m.ident.Name

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 根据指标类型选择不同的 API
	var metrics []sdk.MetricData

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		// TODO: 根据 metricType 选择正确的 API
		// 例如：DescribeDomainBpsDataRequest, DescribeDomainTrafficDataRequest 等
		// 目前返回空结果，需要后续完善具体实现

		log.GetLogger().WarnF("[Aliyun] CDN.Metrics.Get: not fully implemented for type: %s", metricType)

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] CDN.Metrics.Get failed: %v", tryErr)
	}

	return metrics, nil
}

// ============================================================================
// Logs Service 实现
// ============================================================================

type logsService struct {
	ident  sdk.CDNIdent
	client *cdn20180510.Client
}

func (l *logsService) Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]sdk.LogEntry, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.Logs.Get - name: %s, start: %d, end: %d", l.ident.Name, startTime, endTime)

	domain := l.ident.Name
	client := l.client

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 转换时间戳
	startTimeStr := formatAliyunCDNTime(time.Unix(startTime, 0))
	endTimeStr := formatAliyunCDNTime(time.Unix(endTime, 0))

	// 获取日志下载链接
	req := &cdn20180510.DescribeCdnDomainLogsRequest{
		DomainName: tea.String(domain),
		StartTime:  tea.String(startTimeStr),
		EndTime:    tea.String(endTimeStr),
	}

	runtime := &util.RuntimeOptions{}
	var logEntries []sdk.LogEntry

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeCdnDomainLogsWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		// TODO: 解析日志信息（返回的是下载链接，需要进一步处理）
		// 这里需要根据实际的 API 响应结构来解析

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] CDN.Logs.Get failed: %v", tryErr)
	}

	return logEntries, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// parseAliyunCDNTime 解析阿里云 CDN 时间格式
func parseAliyunCDNTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Now(), fmt.Errorf("empty time string")
	}

	// 阿里云 CDN 时间格式：2015-12-12T09:23Z
	formats := []string{
		"2006-01-02T15:04Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	return time.Now(), fmt.Errorf("unknown time format: %s", timeStr)
}

// formatAliyunCDNTime 格式化为阿里云 CDN 时间格式
func formatAliyunCDNTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// WaitForReady 阿里云 CDN 是同步的，直接返回
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Aliyun] CDN.WaitForReady - name: %s", siteInfo.Domain)
	// 阿里云 CDN 操作是同步的，无需等待
	return siteInfo, nil
}
