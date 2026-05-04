package cloudflare

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/zones"
)

// ============================================================================
// 常量定义
// ============================================================================

const (
	// defaultTTL DNS 记录默认 TTL 值（1 = Auto）
	defaultTTL = dns.TTL1
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident  sdk.CDNIdent
	client *cloudflare.Client
}

// ===== 站点管理 =====

func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)
	zoneID := s.ident.ID
	domain := s.ident.Name
	client := s.client
	zone, err := client.Zones.Get(ctx, zones.ZoneGetParams{ZoneID: cloudflare.String(zoneID)})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed: %v", err)
	}
	status := zone.Status
	var state = enums.DeployStateTypeFailed
	if status == zones.ZoneStatusActive {
		state = enums.DeployStateTypeActivate
	} else if status == zones.ZoneStatusPending || status == zones.ZoneStatusInitializing {
		state = enums.DeployStateTypePending
	} else if status == zones.ZoneStatusMoved {
		state = enums.DeployStateTypeDeleted
	}
	// 查询该域名下的所有 A 记录作为回源 IP
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:    cloudflare.String(zoneID),
		Order:     cloudflare.F(dns.RecordListParamsOrderName),
		Direction: cloudflare.F(dns.SortDirectionAsc),
		PerPage:   cloudflare.Float(200),
	})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed to list records: %v", err)
	}

	var origins []sdk.Origin
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == domain {
			origins = append(origins, sdk.Origin{
				Address:  record.Content,
				Type:     enums.DNSRecordTypeA,
				Priority: int(record.Priority),
			})
		}
	}

	siteInfo := &sdk.SiteInfo{
		ID:          zoneID,
		Domain:      domain,
		CNAME:       zone.CNAMESuffix,
		Status:      state,
		CreatedOn:   zone.CreatedOn,
		ActivatedOn: zone.ActivatedOn,
		NameServers: zone.OriginalNameServers,
		OriginIps:   origins,
	}
	return siteInfo, nil
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	zoneID := s.ident.ID
	domain := s.ident.Name
	log.GetLogger().InfoF("[Cloudflare] CDN.Create - id: %s, name: %s", zoneID, config.Domain)
	client := s.client

	// 验证回源配置
	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("[Cloudflare] CDN.Create failed: origins cannot be empty")
	}

	// 验证 Zone 是否存在
	zone, err := client.Zones.Get(ctx, zones.ZoneGetParams{ZoneID: cloudflare.String(zoneID)})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed: %v", err)
	}
	if zone == nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed: zone %s not found", zoneID)
	}

	// 查询该域名下现有的所有 A 记录
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:    cloudflare.String(zoneID),
		Order:     cloudflare.F(dns.RecordListParamsOrderName),
		Direction: cloudflare.F(dns.SortDirectionAsc),
		PerPage:   cloudflare.Float(200),
	})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Create failed to list records: %v", err)
	}

	// 删除该域名下所有现有的 A 记录（先删后建，确保配置干净）
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == domain {
			_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
			if err != nil {
				return nil, fmt.Errorf("[Cloudflare] CDN.Create failed to delete record: %v", err)
			}
			log.GetLogger().InfoF("[Cloudflare] CDN.Create - deleted record %s, name: %s", record.ID, domain)
		}
	}

	// 根据回源配置批量创建 A 记录（支持多回源）
	for _, origin := range config.Origins {
		recordResponse, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.ARecordParam{
				Name:    cloudflare.String(domain),
				TTL:     cloudflare.F(defaultTTL),
				Type:    cloudflare.F(dns.ARecordTypeA),
				Comment: cloudflare.String(config.Remark),
				Content: cloudflare.String(origin.Address),
				Proxied: cloudflare.Bool(true),
			},
		})
		if err != nil {
			return nil, fmt.Errorf("[Cloudflare] CDN.Create failed to create record: %v", err)
		}
		log.GetLogger().InfoF("[Cloudflare] CDN.Create success - record_id: %s, name: %s", recordResponse.ID, domain)
	}

	return s.Get(ctx)
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.Update - id: %s, name: %s", s.ident.ID, config.Domain)

	zoneID := s.ident.ID
	oldDomain := s.ident.Name
	newDomain := config.Domain
	client := s.client

	// 验证 Zone 是否存在
	zone, err := client.Zones.Get(ctx, zones.ZoneGetParams{ZoneID: cloudflare.String(zoneID)})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed: %v", err)
	}
	if zone == nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Get failed: zone %s not found", zoneID)
	}

	// 场景 1: 域名变更 - 删除旧记录，创建新记录
	if oldDomain != newDomain {
		return s.updateWithDomainChange(ctx, oldDomain, newDomain, config)
	}

	// 场景 2: 域名不变 - 比对并更新有变化的 records
	return s.updateWithoutDomainChange(ctx, oldDomain, config)
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] CDN.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	zoneID := s.ident.ID
	domain := s.ident.Name
	client := s.client

	// 获取该域名下所有的 DNS records
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:  cloudflare.String(zoneID),
		PerPage: cloudflare.Float(200),
	})
	if err != nil {
		return fmt.Errorf("[Cloudflare] CDN.Delete failed to list records: %v", err)
	}

	// 删除该域名下所有的 A 记录
	deletedCount := 0
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == domain {
			_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
			if err != nil {
				return fmt.Errorf("[Cloudflare] CDN.Delete failed to delete record %s: %v", record.ID, err)
			}
			deletedCount++
			log.GetLogger().InfoF("[Cloudflare] CDN.Delete - deleted record %s, name: %s", record.ID, domain)
		}
	}

	log.GetLogger().InfoF("[Cloudflare] CDN.Delete success - count: %d, name: %s", deletedCount, domain)
	return nil
}

// SiteEnable 启用 CDN 加速（设置 Proxied=true）
func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] CDN.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setProxiedStatus(ctx, true)
}

// SiteDisable 禁用 CDN 加速（设置 Proxied=false），仅保留 DNS 解析
func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] CDN.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setProxiedStatus(ctx, false)
}

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.Refresh - id: %s, name: %s, url_count: %d", s.ident.ID, s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Refresh not implemented")
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.Preload - id: %s, name: %s, url_count: %d", s.ident.ID, s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Preload not implemented")
}

// ===== 缓存管理 =====

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.SSLGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SSLGet not implemented")
}

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] CDN.SSLSet - id: %s, name: %s, enabled: %v", s.ident.ID, s.ident.Name, enabled)
	return fmt.Errorf("CDN.SSLSet not implemented")
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.SecurityPolicyGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SecurityPolicyGet not implemented")
}

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] CDN.SecurityPolicyUpdate - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("CDN.SecurityPolicyUpdate not implemented")
}

// ===== 安全策略 =====

func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident}
}

func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident}
}

// WaitForReady Cloudflare 是同步的，直接返回
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] CDN.WaitForReady - name: %s", siteInfo.Domain)
	// Cloudflare 操作是同步的，无需等待
	return siteInfo, nil
}

// ===== 监控指标 =====

type metricsService struct {
	ident sdk.CDNIdent
}

// ===== 访问日志 =====

func (m *metricsService) Get(ctx context.Context, metricType string, startTime, endTime int64) ([]sdk.MetricData, error) {
	return nil, fmt.Errorf("Get not implemented")
}

// ============================================================================
// Metrics Service 实现（占位）
// ============================================================================

type logsService struct {
	ident sdk.CDNIdent
}

func (l *logsService) Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]sdk.LogEntry, error) {
	return nil, fmt.Errorf("Log not implemented")
}

// ============================================================================
// Logs Service 实现（占位）
// ============================================================================

// updateWithDomainChange 处理域名变更的更新操作（支持多回源）
func (s *cdnService) updateWithDomainChange(ctx context.Context, oldDomain, newDomain string, config *sdk.SiteConfig) (*sdk.SiteInfo, error) {
	client := s.client
	zoneID := s.ident.ID

	// 验证回源配置
	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("[Cloudflare] CDN.Update failed: origins cannot be empty")
	}

	// 获取该 zone 下所有的 DNS records
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:  cloudflare.String(zoneID),
		PerPage: cloudflare.Float(200),
	})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to list records: %v", err)
	}

	// 删除所有与旧域名相关的 A 记录
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == oldDomain {
			_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
			if err != nil {
				return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to delete record: %v", err)
			}
			log.GetLogger().InfoF("[Cloudflare] CDN.Update - deleted record %s, old_name: %s", record.ID, oldDomain)
		}
	}

	// 为新域名批量创建 DNS records（支持多回源）
	for _, origin := range config.Origins {
		recordResponse, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.ARecordParam{
				Name:    cloudflare.String(newDomain),
				TTL:     cloudflare.F(defaultTTL),
				Type:    cloudflare.F(dns.ARecordTypeA),
				Comment: cloudflare.String(config.Remark),
				Content: cloudflare.String(origin.Address),
				Proxied: cloudflare.Bool(true),
			},
		})
		if err != nil {
			return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to create record: %v", err)
		}
		log.GetLogger().InfoF("[Cloudflare] CDN.Update success - record_id: %s, name: %s", recordResponse.ID, newDomain)
	}

	return s.Get(ctx)
}

// updateWithoutDomainChange 处理域名不变的更新操作（支持多回源）
func (s *cdnService) updateWithoutDomainChange(ctx context.Context, domain string, config *sdk.SiteConfig) (*sdk.SiteInfo, error) {
	client := s.client
	zoneID := s.ident.ID

	// 验证回源配置
	if len(config.Origins) == 0 {
		return nil, fmt.Errorf("[Cloudflare] CDN.Update failed: origins cannot be empty")
	}

	// 获取当前 DNS records
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:  cloudflare.String(zoneID),
		PerPage: cloudflare.Float(200),
	})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to list records: %v", err)
	}

	// 收集该域名下所有的 A 记录
	var domainRecords []dns.RecordResponse
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == domain {
			domainRecords = append(domainRecords, record)
		}
	}

	// 构建期望的 origin 地址集合
	expectedAddresses := make(map[string]bool, len(config.Origins))
	for _, origin := range config.Origins {
		expectedAddresses[origin.Address] = true
	}

	// 构建现有 IP 地址集合
	existingAddresses := make(map[string]string) // address -> recordID
	for _, record := range domainRecords {
		existingAddresses[record.Content] = record.ID
	}

	// 1. 更新已存在但内容不同的记录（保持记录数量一致）
	for i, origin := range config.Origins {
		if i < len(domainRecords) {
			record := domainRecords[i]
			if record.Content != origin.Address {
				// 更新现有记录
				_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
					ZoneID: cloudflare.String(zoneID),
					Body: dns.ARecordParam{
						Name:    cloudflare.String(domain),
						TTL:     cloudflare.F(defaultTTL),
						Type:    cloudflare.F(dns.ARecordTypeA),
						Content: cloudflare.String(origin.Address),
						Comment: cloudflare.String(config.Remark),
						Proxied: cloudflare.Bool(true),
					},
				})
				if err != nil {
					return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to update record: %v", err)
				}
				log.GetLogger().InfoF("[Cloudflare] CDN.Update - updated record %s, name: %s", record.ID, domain)
			}
		} else {
			// 需要新增记录（多回源场景）
			recordResponse, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
				ZoneID: cloudflare.String(zoneID),
				Body: dns.ARecordParam{
					Name:    cloudflare.String(domain),
					TTL:     cloudflare.F(defaultTTL),
					Type:    cloudflare.F(dns.ARecordTypeA),
					Comment: cloudflare.String(config.Remark),
					Content: cloudflare.String(origin.Address),
					Proxied: cloudflare.Bool(true),
				},
			})
			if err != nil {
				return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to create record: %v", err)
			}
			log.GetLogger().InfoF("[Cloudflare] CDN.Update success - record_id: %s, name: %s",
				recordResponse.ID, domain)
		}
	}

	// 2. 删除多余的记录（当 origins 数量减少时）
	if len(config.Origins) < len(domainRecords) {
		for i := len(config.Origins); i < len(domainRecords); i++ {
			record := domainRecords[i]
			_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
			if err != nil {
				return nil, fmt.Errorf("[Cloudflare] CDN.Update failed to delete extra record: %v", err)
			}
			log.GetLogger().InfoF("[Cloudflare] CDN.Update - deleted extra record %s, name: %s",
				record.ID, domain)
		}
	}

	return s.Get(ctx)
}

// setProxiedStatus 设置 DNS 记录的 Proxied 状态
func (s *cdnService) setProxiedStatus(ctx context.Context, proxied bool) error {
	zoneID := s.ident.ID
	domain := s.ident.Name
	client := s.client

	// 获取该域名下所有的 A 记录
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:  cloudflare.String(zoneID),
		PerPage: cloudflare.Float(200),
	})
	if err != nil {
		return fmt.Errorf("[Cloudflare] CDN.setProxiedStatus failed to list records: %v", err)
	}

	// 更新所有匹配的 A 记录的 Proxied 状态
	updatedCount := 0
	for _, record := range records.Result {
		if record.Type == dns.RecordResponseTypeA && record.Name == domain {
			// 检查当前 Proxied 状态是否与目标状态一致
			if record.Proxied == proxied {
				continue // 状态一致，跳过
			}

			// 更新 Proxied 状态
			_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
				ZoneID: cloudflare.String(zoneID),
				Body: dns.ARecordParam{
					Name:    cloudflare.String(domain),
					TTL:     cloudflare.F(defaultTTL),
					Type:    cloudflare.F(dns.ARecordTypeA),
					Content: cloudflare.String(record.Content),
					Comment: cloudflare.String(record.Comment),
					Proxied: cloudflare.Bool(proxied),
				},
			})
			if err != nil {
				return fmt.Errorf("[Cloudflare] CDN.setProxiedStatus failed to update record %s: %v", record.ID, err)
			}
			updatedCount++
			log.GetLogger().InfoF("[Cloudflare] CDN.setProxiedStatus - updated record %s, name: %s, proxied: %v",
				record.ID, domain, proxied)
		}
	}

	status := "enabled"
	if !proxied {
		status = "disabled"
	}
	log.GetLogger().InfoF("[Cloudflare] CDN.%s success - count: %d, name: %s",
		status, updatedCount, domain)
	return nil
}
