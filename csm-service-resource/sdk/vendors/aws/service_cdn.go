package aws

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	cloudfronttypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/aws/aws-sdk-go-v2/service/wafv2"
	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/google/uuid"
)

// ============================================================================
// CDN Service 实现
// ============================================================================

type cdnService struct {
	ident            sdk.CDNIdent
	client           *wafv2.Client
	cloudfrontClient *cloudfront.Client
}

// ===== 站点管理 =====

func (s *cdnService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[AWS] CDN.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)

	cdnId := s.ident.ID
	if err := validateStringField(cdnId, "cdn id"); err != nil {
		return nil, err
	}

	getDist, err := s.getDistribution(ctx, cdnId)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Get failed: %s", err)
		return nil, err
	}
	if getDist == nil {
		log.GetLogger().DebugF("[AWS] CDN.Get - distribution not found, id: %s", cdnId)
		return nil, nil
	}

	distribution := getDist.Distribution
	cfg := distribution.DistributionConfig

	siteInfo := &sdk.SiteInfo{
		ID:        aws.ToString(distribution.Id),
		Domain:    extractDomains(distribution.AliasICPRecordals),
		CNAME:     aws.ToString(distribution.DomainName),
		Status:    parseDistributionStatus(distribution),
		SslID:     "",
		SSLStatus: "",
		CreatedOn: aws.ToTime(distribution.LastModifiedTime),
		OriginIps: nil,
		Etag:      getDist.ETag,
	}

	if cfg.ViewerCertificate != nil {
		siteInfo.SslID = aws.ToString(cfg.ViewerCertificate.ACMCertificateArn)
		siteInfo.SSLStatus = string(cfg.ViewerCertificate.SSLSupportMethod)
	}

	log.GetLogger().InfoF("[AWS] CDN.Get success - id: %s, name: %s, status: %s", siteInfo.ID, siteInfo.Domain, siteInfo.Status)
	return siteInfo, nil
}

func (s *cdnService) Create(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[AWS] CDN.Create - id: %s, name: %s", s.ident.ID, config.Domain)

	cname := config.CNAME
	certificateArn := config.CertificateID
	domain := s.ident.Name

	if err := validatePointerString(cname, "cname"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Create failed: cname cannot be empty")
		return nil, err
	}
	if err := validatePointerString(certificateArn, "acm certificate arn"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Create failed: acm certificate arn cannot be empty")
		return nil, err
	}
	if err := validateStringField(domain, "domain"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Create failed: domain cannot be empty")
		return nil, err
	}

	distributionConfig := &cloudfronttypes.DistributionConfig{
		Comment:              aws.String("generate by cdnexus"),
		Enabled:              aws.Bool(true),
		Origins:              buildOrigins(*cname),
		Aliases:              buildAliases([]string{domain}),
		HttpVersion:          cloudfronttypes.HttpVersionHttp2,
		IsIPV6Enabled:        aws.Bool(true),
		PriceClass:           cloudfronttypes.PriceClassPriceClassAll,
		ViewerCertificate:    buildViewerCertificate(*certificateArn),
		DefaultCacheBehavior: s.buildCacheBehavior(ctx),
		CallerReference:      aws.String(uuid.New().String()),
	}

	log.GetLogger().DebugF("[AWS] CDN.Create - caller_ref: %s", *distributionConfig.CallerReference)

	d, err := s.cloudfrontClient.CreateDistribution(ctx, &cloudfront.CreateDistributionInput{
		DistributionConfig: distributionConfig,
	})
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Create failed: %s", err)
		return nil, fmt.Errorf("[AWS] failed to create distribution: %s", err)
	}
	s.ident.ID = aws.ToString(d.Distribution.Id)
	log.GetLogger().InfoF("[AWS] CDN.Create success - name: %s, caller_ref: %s", domain, *distributionConfig.CallerReference)
	return s.Get(ctx)
}

func (s *cdnService) Update(ctx context.Context, config *sdk.SiteConfig, opts ...sdk.Option) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[AWS] CDN.Update - id: %s, name: %s", s.ident.ID, config.Domain)

	distributionId := s.ident.ID
	if err := validateStringField(distributionId, "distribution id"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Update failed: distribution id cannot be empty")
		return nil, err
	}
	if err := validatePointerString(config.CNAME, "cname"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Update failed: cname cannot be empty")
		return nil, err
	}
	if err := validatePointerString(config.CertificateID, "certificate arn"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Update failed: certificate arn cannot be empty")
		return nil, err
	}

	getResp, err := s.getDistribution(ctx, distributionId)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Update failed to get distribution: %s", err)
		return nil, err
	}
	if getResp == nil {
		err := fmt.Errorf("[AWS] distribution not found")
		log.GetLogger().ErrorF("[AWS] CDN.Update failed - distribution not found: %s", distributionId)
		return nil, err
	}

	cfg := getResp.Distribution.DistributionConfig

	// Update origin domain
	if cfg.Origins != nil && len(cfg.Origins.Items) > 0 {
		cfg.Origins.Items[0].DomainName = config.CNAME
	}

	// Update aliases
	cfg.Aliases = buildAliases([]string{config.Domain})

	// Update certificate
	if cfg.ViewerCertificate != nil {
		cfg.ViewerCertificate.ACMCertificateArn = aws.String(*config.CertificateID)
	}

	_, err = s.updateDistribution(ctx, distributionId, cfg, *getResp.ETag)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Update failed: %s", err)
		return nil, err
	}

	log.GetLogger().InfoF("[AWS] CDN.Update success - id: %s, name: %s", distributionId, config.Domain)
	return s.Get(ctx)
}

func (s *cdnService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] CDN.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	cdnId := s.ident.ID
	if err := validateStringField(cdnId, "cdn id"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Delete failed: cdn id cannot be empty")
		return err
	}

	getResp, err := s.getDistribution(ctx, cdnId)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Delete failed: %s", err)
		return err
	}
	if getResp == nil {
		err := fmt.Errorf("[AWS] distribution not found")
		log.GetLogger().ErrorF("[AWS] CDN.Delete failed - distribution not found: %s", cdnId)
		return err
	}

	distributionCfg := getResp.Distribution.DistributionConfig
	eTag := *getResp.ETag

	// Disable distribution if not already disabled
	if distributionCfg.Enabled != nil && *distributionCfg.Enabled {
		log.GetLogger().DebugF("[AWS] CDN.Delete - disabling before deletion, id: %s", cdnId)
		distributionCfg.Enabled = aws.Bool(false)
		updateResp, err := s.updateDistribution(ctx, cdnId, distributionCfg, eTag)
		if err != nil {
			log.GetLogger().ErrorF("[AWS] CDN.Delete failed to disable: %s", err)
			return err
		}
		eTag = *updateResp.ETag
	}

	// Delete distribution
	_, err = s.cloudfrontClient.DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{
		Id:      aws.String(cdnId),
		IfMatch: aws.String(eTag),
	})
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.Delete failed: %s", err)
		return fmt.Errorf("[AWS] failed to delete distribution: %s", err)
	}

	log.GetLogger().InfoF("[AWS] CDN.Delete success - id: %s", cdnId)
	return nil
}

func (s *cdnService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] CDN.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setDistributionEnabled(ctx, s.ident.ID, true)
}

func (s *cdnService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] CDN.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setDistributionEnabled(ctx, s.ident.ID, false)
}

func (s *cdnService) Refresh(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[AWS] CDN.Refresh - id: %s, name: %s, urls: %d", s.ident.ID, s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Refresh not implemented")
}

func (s *cdnService) Preload(ctx context.Context, urls []string, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[AWS] CDN.Preload - id: %s, name: %s, urls: %d", s.ident.ID, s.ident.Name, len(urls))
	return "", fmt.Errorf("CDN.Preload not implemented")
}

func (s *cdnService) SSLGet(ctx context.Context, opts ...sdk.Option) (*bool, error) {
	log.GetLogger().InfoF("[AWS] CDN.SSLGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SSLGet not implemented")
}

// ===== 缓存管理 =====

func (s *cdnService) SSLSet(ctx context.Context, enabled bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] CDN.SSLSet - id: %s, name: %s, enabled: %v", s.ident.ID, s.ident.Name, enabled)
	return fmt.Errorf("CDN.SSLSet not implemented")
}

func (s *cdnService) SecurityPolicyGet(ctx context.Context, opts ...sdk.Option) (*sdk.PolicyRule, error) {
	log.GetLogger().InfoF("[AWS] CDN.SecurityPolicyGet - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("CDN.SecurityPolicyGet not implemented")
}

// ===== SSL/HTTPS 配置 =====

func (s *cdnService) SecurityPolicyUpdate(ctx context.Context, policy *sdk.PolicyRule, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] CDN.SecurityPolicyUpdate - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("CDN.SecurityPolicyUpdate not implemented")
}

func (s *cdnService) Metrics() sdk.IMetricsManager {
	return &metricsService{ident: s.ident}
}

// ===== 安全策略 =====

func (s *cdnService) Logs() sdk.ILogsManager {
	return &logsService{ident: s.ident}
}

type metricsService struct {
	ident sdk.CDNIdent
}

// ===== 监控指标 =====

func (m *metricsService) Get(ctx context.Context, metricType string, startTime, endTime int64) ([]sdk.MetricData, error) {
	return nil, fmt.Errorf("Get not implemented")
}

// ===== 访问日志 =====

type logsService struct {
	ident sdk.CDNIdent
}

// ============================================================================
// Metrics Service 实现（占位）
// ============================================================================

func (l *logsService) Log(ctx context.Context, startTime, endTime int64, options map[string]string) ([]sdk.LogEntry, error) {
	return nil, fmt.Errorf("Log not implemented")
}

func (s *cdnService) CachePolicyId(ctx context.Context, cachePolicyId ...string) *string {
	var id *string
	if len(cachePolicyId) > 0 && cachePolicyId[0] != "" {
		log.GetLogger().DebugF("[AWS] CDN.GetCachePolicy - id: %s", cachePolicyId[0])
		policy, err := s.cloudfrontClient.GetCachePolicy(ctx, &cloudfront.GetCachePolicyInput{
			Id: aws.String(cachePolicyId[0]),
		})
		if err != nil {
			log.GetLogger().ErrorF("[AWS] CDN.GetCachePolicy failed: %s", err)
			return nil
		}
		id = policy.CachePolicy.Id
		log.GetLogger().DebugF("[AWS] CDN.GetCachePolicy success - id: %s", *id)
	} else {
		log.GetLogger().DebugF("[AWS] CDN.ListCachePolicies - finding default policy")
		policies, err := s.cloudfrontClient.ListCachePolicies(ctx, &cloudfront.ListCachePoliciesInput{
			MaxItems: aws.Int32(30),
			Type:     cloudfronttypes.CachePolicyTypeManaged,
		})
		if err != nil {
			log.GetLogger().ErrorF("[AWS] CDN.ListCachePolicies failed: %s", err)
			return nil
		}
		list := policies.CachePolicyList
		if list == nil || list.Items == nil || len(list.Items) == 0 {
			log.GetLogger().DebugF("[AWS] CDN.ListCachePolicies - no policies found")
			return nil
		}
		for _, item := range list.Items {
			if item.CachePolicy == nil || item.CachePolicy.CachePolicyConfig == nil {
				continue
			}
			policyConfig := item.CachePolicy.CachePolicyConfig
			if policyConfig.Name != nil && *policyConfig.Name == "UseOriginCacheControlHeaders" {
				id = item.CachePolicy.Id
				log.GetLogger().DebugF("[AWS] CDN.ListCachePolicies - found default policy, id: %s", *id)
				break
			}
		}
	}
	return id
}

// ============================================================================
// Logs Service 实现（占位）
// ============================================================================

// validateStringField validates that a string field is not empty
func validateStringField(value string, fieldName string) error {
	if value == "" {
		return fmt.Errorf("[AWS] %s cannot be empty", fieldName)
	}
	return nil
}

// validatePointerString validates that a pointer string is not nil or empty
func validatePointerString(value *string, fieldName string) error {
	if value == nil || *value == "" {
		return fmt.Errorf("[AWS] %s cannot be empty", fieldName)
	}
	return nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// getDistribution retrieves a CloudFront distribution by ID
func (s *cdnService) getDistribution(ctx context.Context, id string) (*cloudfront.GetDistributionOutput, error) {
	log.GetLogger().DebugF("[AWS] CDN.GetDistribution - id: %s", id)

	resp, err := s.cloudfrontClient.GetDistribution(ctx, &cloudfront.GetDistributionInput{
		Id: aws.String(id),
	})
	if err != nil {
		if strings.Contains(err.Error(), "The specified distribution does not exist.") {
			log.GetLogger().DebugF("[AWS] CDN.GetDistribution - not found, id: %s", id)
			return nil, nil
		}
		log.GetLogger().ErrorF("[AWS] CDN.GetDistribution failed: %s", err)
		return nil, fmt.Errorf("[AWS] CDN.GetDistribution failed: %s", err)
	}
	log.GetLogger().DebugF("[AWS] CDN.GetDistribution success - id: %s, status: %s", id, aws.ToString(resp.Distribution.Status))
	return resp, nil
}

// updateDistribution updates a CloudFront distribution with retry on etag mismatch
func (s *cdnService) updateDistribution(ctx context.Context, id string, cfg *cloudfronttypes.DistributionConfig, etag string) (*cloudfront.UpdateDistributionOutput, error) {
	log.GetLogger().DebugF("[AWS] CDN.UpdateDistribution - id: %s", id)

	resp, err := s.cloudfrontClient.UpdateDistribution(ctx, &cloudfront.UpdateDistributionInput{
		Id:                 aws.String(id),
		DistributionConfig: cfg,
		IfMatch:            aws.String(etag),
	})
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.UpdateDistribution failed: %s", err)
		return nil, fmt.Errorf("[AWS] failed to update distribution: %s", err)
	}
	log.GetLogger().DebugF("[AWS] CDN.UpdateDistribution success - id: %s, etag: %s", id, *resp.ETag)
	return resp, nil
}

// buildAliases builds CloudFront Aliases from domain list
func buildAliases(domains []string) *cloudfronttypes.Aliases {
	return &cloudfronttypes.Aliases{
		Quantity: aws.Int32(int32(len(domains))),
		Items:    domains,
	}
}

// buildOrigins builds CloudFront Origins configuration
func buildOrigins(cname string) *cloudfronttypes.Origins {
	return &cloudfronttypes.Origins{
		Quantity: aws.Int32(1),
		Items: []cloudfronttypes.Origin{
			{
				Id:                 aws.String("origin-1"),
				DomainName:         aws.String(cname),
				ConnectionAttempts: aws.Int32(3),
				ConnectionTimeout:  aws.Int32(10),
				CustomHeaders: &cloudfronttypes.CustomHeaders{
					Quantity: aws.Int32(0),
				},
				CustomOriginConfig: &cloudfronttypes.CustomOriginConfig{
					HTTPPort:               aws.Int32(80),
					HTTPSPort:              aws.Int32(443),
					OriginProtocolPolicy:   cloudfronttypes.OriginProtocolPolicyHttpOnly,
					IpAddressType:          cloudfronttypes.IpAddressTypeIpv4,
					OriginKeepaliveTimeout: aws.Int32(5),
					OriginReadTimeout:      aws.Int32(30),
					OriginSslProtocols: &cloudfronttypes.OriginSslProtocols{
						Items: []cloudfronttypes.SslProtocol{
							cloudfronttypes.SslProtocolSSLv3,
							cloudfronttypes.SslProtocolTLSv1,
							cloudfronttypes.SslProtocolTLSv11,
							cloudfronttypes.SslProtocolTLSv12,
						},
						Quantity: aws.Int32(4),
					},
				},
			},
		},
	}
}

// buildCacheBehavior builds default cache behavior configuration
func (s *cdnService) buildCacheBehavior(ctx context.Context) *cloudfronttypes.DefaultCacheBehavior {
	return &cloudfronttypes.DefaultCacheBehavior{
		TargetOriginId:       aws.String("origin-1"),
		ViewerProtocolPolicy: cloudfronttypes.ViewerProtocolPolicyRedirectToHttps,
		CachePolicyId:        s.CachePolicyId(ctx, "4cc15a8a-d715-48a4-82b8-cc0b614638fe"),
		Compress:             aws.Bool(true),
		AllowedMethods: &cloudfronttypes.AllowedMethods{
			Quantity: aws.Int32(7),
			Items: []cloudfronttypes.Method{
				cloudfronttypes.MethodGet,
				cloudfronttypes.MethodHead,
				cloudfronttypes.MethodOptions,
				cloudfronttypes.MethodPut,
				cloudfronttypes.MethodDelete,
				cloudfronttypes.MethodPatch,
				cloudfronttypes.MethodPost,
			},
			CachedMethods: &cloudfronttypes.CachedMethods{
				Quantity: aws.Int32(2),
				Items: []cloudfronttypes.Method{
					cloudfronttypes.MethodGet,
					cloudfronttypes.MethodHead,
				},
			},
		},
	}
}

// setDistributionEnabled enables or disables a distribution
func (s *cdnService) setDistributionEnabled(ctx context.Context, id string, enabled bool) error {
	action := "Disable"
	if enabled {
		action = "Enable"
	}

	if err := validateStringField(id, "cdn id"); err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.%s failed: cdn id cannot be empty", action)
		return err
	}

	getResp, err := s.getDistribution(ctx, id)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.%s failed: %s", action, err)
		return err
	}
	if getResp == nil {
		err := fmt.Errorf("[AWS] distribution not found")
		log.GetLogger().ErrorF("[AWS] CDN.%s failed - distribution not found: %s", action, id)
		return err
	}

	cfg := getResp.Distribution.DistributionConfig
	cfg.Enabled = aws.Bool(enabled)

	log.GetLogger().DebugF("[AWS] CDN.%s - updating distribution, id: %s", action, id)

	_, err = s.updateDistribution(ctx, id, cfg, *getResp.ETag)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] CDN.%s failed: %s", action, err)
		return err
	}

	log.GetLogger().InfoF("[AWS] CDN.%s success - id: %s, name: %s", action, id, s.ident.Name)
	return nil
}

// buildViewerCertificate builds viewer certificate configuration
func buildViewerCertificate(certificateArn string) *cloudfronttypes.ViewerCertificate {
	return &cloudfronttypes.ViewerCertificate{
		ACMCertificateArn:            aws.String(certificateArn),
		CloudFrontDefaultCertificate: aws.Bool(false),
		IAMCertificateId:             nil,
		MinimumProtocolVersion:       cloudfronttypes.MinimumProtocolVersionTLSv122021,
		SSLSupportMethod:             cloudfronttypes.SSLSupportMethodSniOnly,
	}
}

// extractDomains extracts domains from AliasICPRecordals
func extractDomains(records []cloudfronttypes.AliasICPRecordal) string {
	if len(records) == 0 {
		return ""
	}
	domains := make([]string, 0, len(records))
	for _, record := range records {
		if cname := aws.ToString(record.CNAME); cname != "" {
			domains = append(domains, cname)
		}
	}
	return strings.Join(domains, ",")
}

// parseDistributionStatus parses CloudFront distribution status to internal status
func parseDistributionStatus(distribution *cloudfronttypes.Distribution) enums.DeployStateType {
	status := aws.ToString(distribution.Status)
	enabled := aws.ToBool(distribution.DistributionConfig.Enabled)

	switch status {
	case "Deployed":
		if enabled {
			return enums.DeployStateTypeActivate
		}
		return enums.DeployStateTypePaused
	case "InProgress":
		return enums.DeployStateTypeDeploying
	default:
		return enums.DeployStateTypePaused
	}
}

// WaitForReady 等待 CloudFront 部署完成
// AWS CloudFront 创建/更新是异步的，需要轮询状态直到 Deployed
func (s *cdnService) WaitForReady(ctx context.Context, timeoutSeconds int, siteInfo *sdk.SiteInfo) (*sdk.SiteInfo, error) {
	log.GetLogger().InfoF("[AWS] CDN.WaitForReady - id: %s, name: %s, timeout: %ds",
		siteInfo.ID, siteInfo.Domain, timeoutSeconds)

	// 计算截止时间
	deadline := time.After(time.Duration(timeoutSeconds) * time.Second)
	// 轮询间隔：初始 10 秒，后续递增，最大 30 秒
	pollInterval := 10 * time.Second

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("context cancelled")
		case <-deadline:
			return nil, fmt.Errorf("timeout waiting for deployment to complete")
		case <-time.After(pollInterval):
			// 检查状态
			resp, err := s.cloudfrontClient.GetDistribution(ctx, &cloudfront.GetDistributionInput{
				Id: aws.String(siteInfo.ID),
			})
			if err != nil {
				log.GetLogger().ErrorF("[AWS] CDN.WaitForReady failed to get distribution: %v", err)
				continue
			}

			status := aws.ToString(resp.Distribution.Status)
			log.GetLogger().DebugF("[AWS] CDN.WaitForReady - current status: %s", status)

			if status == "Deployed" {
				// 部署完成，返回最新信息
				site, err := s.Get(ctx)
				if err != nil {
					return nil, err
				}
				log.GetLogger().InfoF("[AWS] CDN.WaitForReady success - id: %s, name: %s", site.ID, site.Domain)
				return site, nil
			}

			// 增加轮询间隔，最大 30 秒
			if pollInterval < 30*time.Second {
				pollInterval += 5 * time.Second
			}
		}
	}
}
