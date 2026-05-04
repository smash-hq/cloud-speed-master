package tencent

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cloud-speed/csm-service-resource/sdk"
	billing "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/billing/v20180709"
	cdn "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cdn/v20180606"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	qerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
	ssl "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"
)

// Driver 腾讯云驱动实现
type Driver struct {
	SecretID  string `json:"secretId,omitempty"`
	SecretKey string `json:"secretKey,omitempty"`
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	secretId, ok := config["secretId"].(string)
	if !ok || secretId == "" {
		return nil, fmt.Errorf("[Tencent] missing or invalid 'secretId'")
	}
	secretKey, ok := config["secretKey"].(string)
	if !ok || secretKey == "" {
		return nil, fmt.Errorf("[Tencent] missing or invalid 'secretKey'")
	}

	return &Driver{
		SecretID:  secretId,
		SecretKey: secretKey,
	}, nil
}

// Register 注册腾讯云驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeTencent), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeTencent)
}

// Types 返回支持的资源类型
func (d *Driver) Types() []enums.ResourceType {
	return []enums.ResourceType{
		enums.ResourceTypeCDN,
		enums.ResourceTypeDNS,
		enums.ResourceTypeCert,
		enums.ResourceTypeZone,
	}
}

func (d *Driver) ToJSONRaw() string {
	indent, _ := json.MarshalIndent(d, "", "  ")
	return string(indent)
}

// Validate 验证账号
func (d *Driver) Validate(ctx context.Context) (sdk.AccountValidate, error) {
	log.GetLogger().InfoF("[Tencent] Validate called with config:\n%s", d.ToJSONRaw())

	// 使用 DescribeDomainList API 来验证账户凭证是否有效
	// 这是一个基本的 API 调用，不需要特定权限，可以用来验证账户
	client := d.getDNSPodClient()

	// 创建一个简单的请求来测试连接
	request := dnspod.NewDescribeDomainListRequest()
	request.Limit = common.Int64Ptr(1) // 只请求一个域名，减少响应数据
	request.Offset = common.Int64Ptr(0)

	_, err := client.DescribeDomainList(request)
	if err != nil {
		if tencentCloudSDKError, ok := errors.AsType[*qerr.TencentCloudSDKError](err); ok {
			// 检查错误码，如果是认证相关的错误则返回无效
			if strings.Contains(tencentCloudSDKError.Code, "AuthFailure") ||
				strings.Contains(tencentCloudSDKError.Code, "Unauthorized") ||
				strings.Contains(tencentCloudSDKError.Code, "InvalidCredential") {
				log.GetLogger().ErrorF("[Tencent] Validate failed: %v", tencentCloudSDKError)
				return sdk.AccountValidate{Valid: false}, nil
			}
		}
		log.GetLogger().ErrorF("[Tencent] Validate failed: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("tencent: validation request failed: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] Validate succeeded")
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[Tencent] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: d.getDNSPodClient()}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[Tencent] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: d.getDNSPodClient()}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[Tencent] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: d.getCdnClient()}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[Tencent] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: d.getSSLClient()}
}

func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().Info("[Tencent] Driver.Finance called")
	return &financeService{
		client: d.getBillingClient(),
	}
}

func (d *Driver) getDNSPodClient() *dnspod.Client {
	credential := common.NewCredential(
		d.SecretID,
		d.SecretKey,
	)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "dnspod.tencentcloudapi.com"
	client, err := dnspod.NewClient(credential, "", cpf)
	if err != nil {
		log.GetLogger().ErrorF("[Tencent] failed to create dnspod client: %v", err)
		return nil
	}
	return client
}

func (d *Driver) getBillingClient() *billing.Client {

	credential := common.NewCredential(
		d.SecretID,
		d.SecretKey,
	)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "dnspod.tencentcloudapi.com"
	client, err := billing.NewClient(credential, "", cpf)
	if err != nil {
		log.GetLogger().ErrorF("[Tencent] failed to create dnspod client: %v", err)
		return nil
	}
	return client
}

func (d *Driver) getCdnClient() *cdn.Client {
	credential := common.NewCredential(
		d.SecretID,
		d.SecretKey,
	)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "cdn.tencentcloudapi.com"
	client, err := cdn.NewClient(credential, "", cpf)
	if err != nil {
		log.GetLogger().ErrorF("[Tencent] failed to create cdn client: %v", err)
		return nil
	}
	return client
}

func (d *Driver) getSSLClient() *ssl.Client {
	credential := common.NewCredential(
		d.SecretID,
		d.SecretKey,
	)
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "ssl.tencentcloudapi.com"
	client, err := ssl.NewClient(credential, "", cpf)
	if err != nil {
		log.GetLogger().ErrorF("[Tencent] failed to create ssl client: %v", err)
		return nil
	}
	return client
}
