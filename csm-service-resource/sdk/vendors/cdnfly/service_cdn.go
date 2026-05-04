package cdnfly

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident  sdk.CDNIdent
	client *internal.Client
}

// ===== 站点管理 =====

// Get 获取 CDN 站点信息
func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)

	id := s.ident.ID
	var response internal.GenericResponse[internal.SiteConfig]
	err := s.client.Get(ctx, "/v1/sites/"+id, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to get site: %w", err)
	}

	// 查询不存在网站可能存在该情况
	if response.Code == "need_admin" {
		log.GetLogger().WarnF("[CDNfly] CDN.Get - site not found, code: %s, msg: %s", response.Code, response.Msg)
		return nil, nil
	}

	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to get site info: %s", response.Msg)
	}

	data := response.Data

	// 转换站点状态
	var state enums.DeployStateType
	if *data.Enable == 0 {
		state = enums.DeployStateTypePaused
	} else if *data.Enable == 1 {
		state = enums.DeployStateTypeActivate
	}

	// 解析回源 IP 配置
	originIps := parseBackends(data.Backend, data.BackendHTTPPort)

	// 解析创建时间
	createOn, err := time.Parse("2006-01-02 15:04:05", *data.CreateAt2)
	if err != nil {
		log.GetLogger().WarnF("[CDNfly] CDN.Get - failed to parse create time: %v", err)
		createOn = time.Time{}
	}

	info := &sdk.SiteInfo{
		ID:        id,
		Domain:    *data.Domain,
		CNAME:     fmt.Sprintf("%s.%s", *data.CnameHostname, *data.CnameDomain),
		Status:    state,
		CreatedOn: createOn,
		OriginIps: originIps,
	}

	log.GetLogger().InfoF("[CDNfly] CDN.Get success - id: %s, name: %s, status: %s", id, *data.Domain, state)
	return info, nil
}

// Create 创建 CDN 站点
func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.Create - id: %s, name: %s", s.ident.ID, s.ident.Name)

	domain := s.ident.Name
	if domain == "" {
		log.GetLogger().ErrorF("[CDNfly] CDN.Create - missing or invalid 'domain'")
		return nil, fmt.Errorf("cdnfly: missing or invalid 'domain'")
	}

	originIps := config.Origins
	if len(originIps) == 0 {
		log.GetLogger().ErrorF("[CDNfly] CDN.Create - missing or invalid 'origins'")
		return nil, fmt.Errorf("cdnfly: missing or invalid 'origins'")
	}

	// 构建请求
	request := buildSiteRequest(domain, originIps, s.client.PackageID, true)

	var response internal.GenericResponse[string]
	err := s.client.Post(ctx, "/v1/sites", request, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to create site %s: %w", domain, err)
	}

	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to create site %s: %s", domain, response.Msg)
	}

	log.GetLogger().InfoF("[CDNfly] CDN.Create success - name: %s, msg: %s", domain, response.Msg)
	s.ident.ID = response.Data
	return s.Get(ctx)
}

// Update 更新 CDN 站点配置
func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)

	id := s.ident.ID
	if id == "" {
		log.GetLogger().ErrorF("[CDNfly] CDN.Update - missing or invalid 'id'")
		return nil, fmt.Errorf("cdnfly: missing or invalid 'id'")
	}

	domain := s.ident.Name
	if domain == "" {
		log.GetLogger().ErrorF("[CDNfly] CDN.Update - missing or invalid 'domain'")
		return nil, fmt.Errorf("cdnfly: missing or invalid 'domain'")
	}

	originIps := config.Origins
	if len(originIps) == 0 {
		log.GetLogger().ErrorF("[CDNfly] CDN.Update - missing or invalid 'origins'")
		return nil, fmt.Errorf("cdnfly: missing or invalid 'origins'")
	}

	// 构建请求
	request := buildSiteRequest(domain, originIps, s.client.PackageID, true)

	var response internal.GenericResponse[string]
	err := s.client.Put(ctx, "/v1/sites/"+id, request, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to update site %s: %w", domain, err)
	}

	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to update site %s: %s", domain, response.Msg)
	}

	log.GetLogger().InfoF("[CDNfly] CDN.Update success - name: %s, msg: %s", domain, response.Msg)
	return s.Get(ctx)
}

// Delete 删除 CDN 站点
func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] CDN.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	id := s.ident.ID
	if id == "" {
		log.GetLogger().ErrorF("[CDNfly] CDN.Delete - missing or invalid 'id'")
		return fmt.Errorf("cdnfly: missing or invalid 'id'")
	}

	var response internal.GenericResponse[string]
	err := s.client.Delete(ctx, "/v1/sites/"+id, &response)
	if err != nil {
		return fmt.Errorf("cdnfly: failed to delete site: %w", err)
	}

	if !utils.IsZeroCode(response.Code) {
		return fmt.Errorf("cdnfly: failed to delete site: %s", response.Msg)
	}

	log.GetLogger().InfoF("[CDNfly] CDN.Delete success - msg: %s", response.Msg)
	return nil
}

// Enable 启用 CDN 站点
func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] CDN.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setSiteEnabled(ctx, true)
}

// Disable 停用 CDN 站点
func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] CDN.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setSiteEnabled(ctx, false)
}

// ===== 缓存管理 =====

// Refresh 刷新缓存
func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.Refresh - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("cdnfly: CDN.Refresh not implemented")
}

// Preload 预加载缓存
func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.Preload - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("cdnfly: CDN.Preload not implemented")
}

// ===== SSL/HTTPS 配置 =====

// SSLGet 获取 SSL 配置状态
func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.SSLGet - name: %s", s.ident.Name)
	return nil, fmt.Errorf("cdnfly: CDN.SSLGet not implemented")
}

// SSLSet 设置 SSL 配置
func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] CDN.SSLSet - name: %s, enabled: %v", s.ident.Name, enabled)
	return fmt.Errorf("cdnfly: CDN.SSLSet not implemented")
}

// ===== 安全策略 =====

// SecurityPolicyGet 获取安全策略
func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[CDNfly] CDN.SecurityPolicyGet - name: %s", s.ident.Name)
	return nil, fmt.Errorf("cdnfly: CDN.SecurityPolicyGet not implemented")
}

// SecurityPolicyUpdate 更新安全策略
func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] CDN.SecurityPolicyUpdate - name: %s", s.ident.Name)
	return fmt.Errorf("cdnfly: CDN.SecurityPolicyUpdate not implemented")
}

// ===== 监控指标 =====

// Metrics 获取监控指标管理器
func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident}
}

// ===== 访问日志 =====

// Logs 获取访问日志管理器
func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident}
}

// WaitForReady CDNfly 是同步的，直接返回
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	return siteInfo, nil
}

// ============================================================================
// Metrics Service 实现（占位）
// ============================================================================

type metricsService struct {
	ident sdk.CDNIdent
}

// Get 获取监控指标数据
func (m *metricsService) Get(ctx context.Context, metricType string, startTime, endTime int64) ([]sdk.MetricData, error) {
	log.GetLogger().InfoF("[CDNfly] Metrics.Get - name: %s, type: %s", m.ident.Name, metricType)
	return nil, fmt.Errorf("cdnfly: Metrics.Get not implemented")
}

// ============================================================================
// Logs Service 实现（占位）
// ============================================================================

type logsService struct {
	ident sdk.CDNIdent
}

// Log 获取访问日志
func (l *logsService) Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]sdk.LogEntry, error) {
	log.GetLogger().InfoF("[CDNfly] Logs.Log - name: %s", l.ident.Name)
	return nil, fmt.Errorf("cdnfly: Logs.Log not implemented")
}

// ============================================================================
// 辅助函数
// ============================================================================

// getSiteConfig 获取站点配置
func (s *cdnService) getSiteConfig(ctx context.Context) (*internal.SiteConfig, error) {
	id := s.ident.ID
	if id == "" {
		return nil, fmt.Errorf("cdnfly: missing or invalid 'id'")
	}

	var response internal.GenericResponse[internal.SiteConfig]
	err := s.client.Get(ctx, "/v1/sites/"+id, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to get site: %w", err)
	}

	// 查询不存在网站可能存在该情况
	if response.Code == "need_admin" {
		return nil, fmt.Errorf("cdnfly: site not found")
	}

	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to get site info: %s", response.Msg)
	}

	return &response.Data, nil
}

// setSiteEnabled 设置站点启用/停用状态
func (s *cdnService) setSiteEnabled(ctx context.Context, enabled bool) error {
	// 获取当前站点配置
	data, err := s.getSiteConfig(ctx)
	if err != nil {
		return err
	}

	// 解析后端配置
	var backend []internal.BackendItem
	err = json.Unmarshal([]byte(*data.Backend), &backend)
	if err != nil {
		log.GetLogger().WarnF("[CDNfly] setSiteEnabled: failed to unmarshal backend: %v", err)
	}
	var weight int
	for i, item := range backend {
		if weight <= item.Weight {
			weight = weight + 1
		}
		backend[i].Weight = weight
	}

	// 构建请求
	request := internal.AddDomainRequest{
		Enable:  utils.BoolToPointer(enabled),
		Backend: &backend,
	}

	// 更新站点状态
	var response internal.GenericResponse[string]
	err = s.client.Put(ctx, "/v1/sites/"+s.ident.ID, request, &response)
	if err != nil {
		action := "enable"
		if !enabled {
			action = "disable"
		}
		return fmt.Errorf("cdnfly: failed to %s site: %w", action, err)
	}

	if !utils.IsZeroCode(response.Code) {
		action := "enable"
		if !enabled {
			action = "disable"
		}
		return fmt.Errorf("cdnfly: failed to %s site: %s", action, response.Msg)
	}

	action := "Enable"
	if !enabled {
		action = "Disable"
	}
	log.GetLogger().InfoF("[CDNfly] CDN.%s success - msg: %s", action, response.Msg)
	return nil
}

// buildSiteRequest 构建站点请求
func buildSiteRequest(domain string, originIps []sdk.Origin, packageID int, enable bool) internal.AddDomainRequest {
	// 构建回源配置
	httpListen := &internal.HTTPListen{
		Port: utils.StringToPointer("80"), // 该端口与 aws 的回源监听端口保持一致，aws --> cdnfly
	}

	port := 80
	if len(originIps) > 0 && originIps[0].Port != nil {
		port = *originIps[0].Port
	}

	return internal.AddDomainRequest{
		Backend:         new(buildBackends(originIps)),
		Domain:          &domain,
		UserPackage:     packageID,
		HTTPListen:      httpListen,
		BackendHTTPPort: utils.StringToPointer(strconv.Itoa(port)),
		Enable:          utils.BoolToPointer(enable),
	}
}

// buildBackends 构建回源配置列表
func buildBackends(originIps []sdk.Origin) []internal.BackendItem {
	var backends []internal.BackendItem
	for i, ip := range originIps {
		backends = append(backends, internal.BackendItem{
			Addr:   ip.Address,
			Weight: i + 1,
			State:  "up",
		})
	}
	return backends
}

// parseBackends 解析后端配置为回源 IP 列表
func parseBackends(backendJSON *string, backendHTTPPort *string) []sdk.Origin {
	var originIps []sdk.Origin

	if backendJSON == nil {
		return originIps
	}

	var backend []internal.BackendItem
	err := json.Unmarshal([]byte(*backendJSON), &backend)
	if err != nil {
		log.GetLogger().WarnF("[CDNfly] parseBackends: failed to unmarshal backend: %v", err)
	}

	// 解析端口
	portInt := 80 // 默认端口
	if backendHTTPPort != nil {
		port, err := strconv.Atoi(*backendHTTPPort)
		if err != nil {
			log.GetLogger().WarnF("[CDNfly] parseBackends: failed to convert backend port: %v", err)
		} else {
			portInt = port
		}
	}
	var weight int
	for _, ip := range backend {
		if weight <= ip.Weight {
			weight = weight + 1
		}
		originIps = append(originIps, sdk.Origin{
			Address:  ip.Addr,
			Port:     &portInt,
			Type:     enums.DNSRecordTypeA,
			Priority: ip.Weight,
		})
	}

	return originIps
}
