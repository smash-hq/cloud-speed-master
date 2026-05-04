package cdnetworks

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks/internal"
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
	id := s.ident.ID
	domain := s.ident.Name
	log.GetLogger().InfoF("[CDNetworks] CDN.Get - id: %s, name: %s", id, domain)

	// 优先使用 ID 查询
	if id != "" {
		domain = id
	}

	response := &internal.DomainInfo{}
	_, err := s.client.Get(ctx, "/cdnw/api/domain/"+domain, response)
	if err != nil {
		if strings.Contains(err.Error(), "NoSuchDomain") || strings.Contains(err.Error(), "The specified domain does not exist") {
			return nil, nil
		}
		return nil, fmt.Errorf("cdnetworks: failed to get domain %s: %w", domain, err)
	}

	if response.DomainId == nil {
		msg := "failed to get domain list"
		if response.Message != nil {
			msg = *response.Message
		}
		return nil, fmt.Errorf("cdnetworks: code=%s, message=%s", *response.Code, msg)
	}

	// 解析创建时间
	var createdAt time.Time
	if response.CreatedDate != nil {
		createdAt, err = time.Parse("Mon, 02 Jan 2006 15:04:05 MST -07:00", *response.CreatedDate)
		if err != nil {
			log.GetLogger().WarnF("cdnetworks: failed to parse time: %v", err)
		}
	}

	// 解析溯源 IPs
	var origins []sdk.Origin
	if response.OriginConfig != nil && response.OriginConfig.OriginIps != nil {
		port, _ := strconv.Atoi(response.OriginConfig.OriginPort)
		ips := strings.Split(*response.OriginConfig.OriginIps, ",")
		for _, ip := range ips {
			origins = append(origins, sdk.Origin{
				Address: ip,
				Port:    &port,
				Type:    enums.DNSRecordTypeA,
			})
		}
	}

	// 解析状态
	state := enums.DeployStateTypeDeleted
	if *response.Enabled != "false" {
		switch strings.ToLower(*response.Status) {
		case "deployed":
			state = enums.DeployStateTypeActivate
		case "inprogress":
			state = enums.DeployStateTypeDeploying
		}
	}

	info := &sdk.SiteInfo{
		ID:        *response.DomainId,
		Domain:    *response.DomainName,
		CNAME:     *response.Cname,
		Status:    state,
		OriginIps: origins,
		CreatedOn: createdAt,
	}

	if response.Ssl != nil {
		info.SslID = *response.Ssl.SslCertificateId
		info.SSLStatus = *response.Ssl.UseSsl
	}

	log.GetLogger().InfoF("[CDNetworks] CDN.Get success - id: %s, name: %s", info.ID, info.Domain)
	return info, nil
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.Create - name: %s", config.Domain)

	// 构建溯源 IP 和端口
	origins := config.Origins
	var ips string
	var port string
	for _, origin := range origins {
		ips += origin.Address
		port = strconv.Itoa(*origin.Port)
	}

	domain := s.ident.Name
	request := &internal.AddCdnDomainRequest{
		Version:           &internal.Version,
		DomainName:        &domain,
		AccelerateNoChina: utils.StringToPointer("false"),
		ServiceType:       utils.StringToPointer("1115"),
		ContractId:        &s.client.ContractID,
		ItemId:            &s.client.ItemID,
		OriginConfig: &internal.AddCdnDomainRequestOriginConfig{
			OriginIps:  &ips,
			OriginPort: &port,
		},
		LiveConfig: &internal.AddCdnDomainRequestLiveConfig{
			StreamType: utils.StringToPointer("push"),
		},
	}

	response := &internal.AddCdnDomainResponse{}
	_, err := s.client.Post(ctx, "/cdnw/api/domain", request, response)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to create domain: %w", err)
	}

	// 成功响应
	if response.Message != nil && *response.Message == "success" {
		log.GetLogger().InfoF("[CDNetworks] CDN.Create success - name: %s", domain)
		return s.Get(ctx)
	}

	// 错误响应
	if response.Code != nil {
		msg := "failed to create domain"
		if response.Message != nil && *response.Message != "" {
			msg = *response.Message
		}
		return nil, fmt.Errorf("cdnetworks: code=%s, message=%s", *response.Code, msg)
	}

	return s.Get(ctx)
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.Update - name: %s", s.ident.Name)

	// 构建溯源 IP 和端口
	origins := config.Origins
	var ips string
	var port string
	for _, origin := range origins {
		ips += origin.Address
		port = strconv.Itoa(*origin.Port)
	}

	request := internal.UpdateCdnDomainRequest{
		Version: &internal.Version,
		Comment: &config.Remark,
		OriginConfig: &internal.UpdateCdnDomainRequestOriginConfig{
			OriginIps:  &ips,
			OriginPort: &port,
		},
	}

	response := &internal.UpdateCdnDomainResponse{}
	_, err := s.client.Put(ctx, "/cdnw/api/domain/"+s.ident.Name, request, response)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to update domain: %w", err)
	}

	// 成功响应
	if response.Message != nil && *response.Message == "success" {
		log.GetLogger().InfoF("[CDNetworks] CDN.Update success - name: %s", s.ident.Name)
		return s.Get(ctx)
	}

	// 错误响应
	if response.Code != nil {
		msg := "failed to update domain"
		if response.Message != nil && *response.Message != "" {
			msg = *response.Message
		}
		return nil, fmt.Errorf("cdnetworks: code=%s, message=%s", *response.Code, msg)
	}

	return s.Get(ctx)
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] CDN.Delete - name: %s", s.ident.Name)
	domain := s.ident.Name

	response := map[string]string{}
	_, err := s.client.Delete(ctx, "/api/domain/"+domain, response)
	if err != nil {
		return fmt.Errorf("cdnetworks: failed to delete domain: %w", err)
	}

	if code := response["code"]; code != "" {
		msg := response["message"]
		if code == "DELETEING_DOMAIN" {
			msg = "Name name has been deleted"
		} else if msg == "" {
			msg = "failed to delete domain"
		}
		return fmt.Errorf("cdnetworks: code=%s, message=%s", code, msg)
	}

	log.GetLogger().InfoF("[CDNetworks] CDN.Delete success - name: %s", domain)
	return nil
}

func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] CDN.Enable - name: %s", s.ident.Name)
	domain := s.ident.Name

	response := map[string]string{}
	_, err := s.client.Put(ctx, "/api/domain/"+domain+"/enable", nil, response)
	if err != nil {
		return fmt.Errorf("cdnetworks: failed to enable domain: %w", err)
	}

	if code := response["code"]; code != "" {
		msg := response["message"]
		if code == "DOMAIN_NOT_EXIST" {
			msg = "Name name does not exist"
		} else if msg == "" {
			msg = "failed to enable domain"
		}
		return fmt.Errorf("cdnetworks: code=%s, message=%s", code, msg)
	}

	log.GetLogger().InfoF("[CDNetworks] CDN.Enable success - name: %s", domain)
	return nil
}

func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] CDN.Disable - name: %s", s.ident.Name)
	domain := s.ident.Name

	response := map[string]string{}
	_, err := s.client.Put(ctx, "/api/domain/"+domain+"/disable", nil, response)
	if err != nil {
		return fmt.Errorf("cdnetworks: failed to disable domain: %w", err)
	}

	if code := response["code"]; code != "" {
		msg := response["message"]
		if code == "DOMAIN_NOT_EXIST" {
			msg = "Name name does not exist"
		} else if msg == "" {
			msg = "failed to disable domain"
		}
		return fmt.Errorf("cdnetworks: code=%s, message=%s", code, msg)
	}

	log.GetLogger().InfoF("[CDNetworks] CDN.Disable success - name: %s", domain)
	return nil
}

// ===== 缓存管理 =====

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.Refresh - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Refresh not implemented")
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.Preload - name: %s, url_count: %d", s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Preload not implemented")
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.SSLGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SSLGet not implemented")
}

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] CDN.SSLSet - id: %s, name: %s, enabled: %v", s.ident.ID, s.ident.Name, enabled)
	return fmt.Errorf("CDN.SSLSet not implemented")
}

// ===== 安全策略 =====

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[CDNetworks] CDN.SecurityPolicyGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SecurityPolicyGet not implemented")
}

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] CDN.SecurityPolicyUpdate - id: %s, name: %s", s.ident.ID, s.ident.Name)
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

// WaitForReady CDNetworks 是同步的，直接返回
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
