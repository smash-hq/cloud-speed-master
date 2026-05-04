package aws

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/aws-sdk-go-v2/service/wafv2"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// Driver AWS 驱动实现
type Driver struct {
	Region          string `json:"region,omitempty"`
	AccessKeyID     string `json:"accessKeyId,omitempty"`
	SecretAccessKey string `json:"secretAccessKey,omitempty"`
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	region, ok := config["region"].(string)
	if !ok || region == "" {
		region = "us-east-1"
	}

	accessKeyId, ok := config["accessKeyId"].(string)
	if !ok || accessKeyId == "" {
		return nil, fmt.Errorf("[AWS] missing or invalid 'accessKeyId'")
	}
	// 添加 AccountId 的处理
	secretAccessKey, ok := config["secretAccessKey"].(string)
	if !ok || secretAccessKey == "" {
		return nil, fmt.Errorf("[AWS] missing or invalid 'secretAccessKey'")
	}
	return &Driver{
		Region:          region,
		AccessKeyID:     accessKeyId,
		SecretAccessKey: secretAccessKey,
	}, nil
}

// Register 注册 AWS 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeAWS), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeAWS)
}

// Types 返回支持的资源类型
func (d *Driver) Types() []enums.ResourceType {
	return []enums.ResourceType{
		enums.ResourceTypeCDN,
		enums.ResourceTypeDNS,
		enums.ResourceTypeCert,
	}
}

func (d *Driver) ToJSONRaw() string {
	indent, _ := json.MarshalIndent(d, "", "  ")
	return string(indent)
}

// Validate 验证账号
func (d *Driver) Validate(ctx context.Context) (sdk.AccountValidate, error) {
	log.GetLogger().InfoF("[AWS] Validate called with config:\n%s", d.ToJSONRaw())

	identity, err := d.createSTSClient().GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Validate failed: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("[AWS] failed to get caller identity: %w", err)
	}

	log.GetLogger().InfoF("[AWS] Validate succeeded, UserId: %s", *identity.UserId)
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[AWS] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: d.createRoute53Client()}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[AWS] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: d.createRoute53Client()}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[AWS] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, cloudfrontClient: d.createCloudfrontClient()}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[AWS] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: d.createAcmClient()}
}

// Finance 获取财务管理接口
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().Info("[AWS] Driver.Finance called")
	return &financeService{client: d.createBillingClient()}
}

func (d *Driver) config() (aws.Config, error) {
	var region string
	if d.Region == "" {
		region = "us-east-1"
	} else {
		region = d.Region
	}
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(region), // CloudFront 是全局服务，但 SDK 要求设一个 region，通常用 us-east-1
		config.WithCredentialsProvider(
			aws.NewCredentialsCache(
				aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
					return aws.Credentials{
						AccessKeyID:     d.AccessKeyID,
						SecretAccessKey: d.SecretAccessKey,
					}, nil
				}),
			),
		),
	)
	return cfg, err
}

func (d *Driver) createCloudfrontClient() *cloudfront.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
		return nil
	}
	return cloudfront.NewFromConfig(cfg)
}

func (d *Driver) createBillingClient() *costexplorer.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
		return nil
	}
	return costexplorer.NewFromConfig(cfg)
}

func (d *Driver) createAcmClient() *acm.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
		return nil
	}
	return acm.NewFromConfig(cfg)
}

func (d *Driver) createWafv2Client() *wafv2.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
		return nil
	}
	return wafv2.NewFromConfig(cfg)
}

func (d *Driver) createRoute53Client() *route53.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
		return nil
	}
	return route53.NewFromConfig(cfg)
}

func (d *Driver) createSTSClient() *sts.Client {
	cfg, err := d.config()
	if err != nil {
		log.GetLogger().InfoF("unable to load SDK config, %v", err)
	}

	return sts.NewFromConfig(cfg)
}
