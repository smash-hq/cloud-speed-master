package aliyun

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	alidns20150109 "github.com/alibabacloud-go/alidns-20150109/v5/client"
	bssopenapi20171214 "github.com/alibabacloud-go/bssopenapi-20171214/v6/client"
	cas20200407 "github.com/alibabacloud-go/cas-20200407/v3/client"
	cdn20180510 "github.com/alibabacloud-go/cdn-20180510/v4/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// Driver 阿里云驱动实现
type Driver struct {
	AccessKeyID     string `json:"accessKeyId,omitempty"`
	AccessKeySecret string `json:"accessKeySecret,omitempty"`
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	accessKeyId, ok := config["accessKeyId"].(string)
	if !ok || accessKeyId == "" {
		return nil, fmt.Errorf("aliyun: missing or invalid 'accessKeyId'")
	}
	accessKeySecret, ok := config["accessKeySecret"].(string)
	if !ok || accessKeySecret == "" {
		return nil, fmt.Errorf("aliyun: missing or invalid 'accessKeySecret'")
	}

	return &Driver{
		AccessKeyID:     accessKeyId,
		AccessKeySecret: accessKeySecret,
	}, nil
}

// Register 注册阿里云驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeAliyun), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeAliyun)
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
	log.GetLogger().InfoF("[Aliyun] Validate called with config:\n%s", d.ToJSONRaw())

	// 使用 DescribeDomains API 来验证账户凭证是否有效
	// 这是一个基本的 API 调用，不需要特定权限，可以用来验证账户
	client := d.createClient()
	if client == nil {
		log.GetLogger().ErrorF("[Aliyun] Validate failed: unable to create client")
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("aliyun: failed to create client")
	}

	// 创建一个简单的请求来测试连接，只获取一个域名以减少响应数据
	describeDomainsRequest := &alidns20150109.DescribeDomainsRequest{
		Lang:       tea.String("zh"),
		PageNumber: tea.Int64(1),
		PageSize:   tea.Int64(1), // 只获取一个域名，减少响应数据
	}

	runtime := &util.RuntimeOptions{}
	var isValid bool
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		// 尝试调用 API
		_, _err := client.DescribeDomainsWithOptions(describeDomainsRequest, runtime)
		if _err != nil {
			// 检查错误类型，如果是认证错误则返回无效
			var err = &tea.SDKError{}
			var _t *tea.SDKError
			if errors.As(_err, &_t) {
				err = _t
				// 检查错误码，如果是认证相关的错误则返回无效
				if strings.Contains(tea.StringValue(err.Code), "InvalidAccessKeyId") ||
					strings.Contains(tea.StringValue(err.Code), "SignatureDoesNotMatch") ||
					strings.Contains(tea.StringValue(err.Code), "Forbidden") {
					log.GetLogger().ErrorF("[Aliyun] Validate failed: %s", tea.StringValue(err.Message))
					isValid = false
					return nil
				}
			}

			log.GetLogger().ErrorF("[Aliyun] Validate failed: %v", _err)
			return _err
		}

		// 如果没有错误，则验证成功
		isValid = true
		return nil
	}()

	if tryErr != nil {
		log.GetLogger().ErrorF("[Aliyun] Validate failed: %v", tryErr)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("aliyun: validation request failed: %w", tryErr)
	}

	if !isValid {
		log.GetLogger().ErrorF("[Aliyun] Validate failed: account credentials invalid")
		return sdk.AccountValidate{Valid: false}, nil
	}

	log.GetLogger().InfoF("[Aliyun] Validate succeeded")
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[Aliyun] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: d.createClient()}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[Aliyun] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: d.createClient()}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[Aliyun] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: d.createCdnClient()}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[Aliyun] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, casClient: d.createCasClient()}
}

// Finance 获取证书管理接口
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().InfoF("[Aliyun] Driver.Finance called")
	return &financeService{d.createBss()}
}

func (d *Driver) createClient() *alidns20150109.Client {
	cfg := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(d.AccessKeyID).
		SetAccessKeySecret(d.AccessKeySecret)
	akCredential, err := credentials.NewCredential(cfg)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create client, %v", err)
		return nil
	}
	c := &openapi.Config{
		Endpoint:   tea.String("alidns.aliyuncs.com"),
		Credential: akCredential,
	}
	client := &alidns20150109.Client{}
	client, err = alidns20150109.NewClient(c)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create DNS client, %v", err)
		return nil
	}
	return client
}

func (d *Driver) createCdnClient() *cdn20180510.Client {
	cfg := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(d.AccessKeyID).
		SetAccessKeySecret(d.AccessKeySecret)
	akCredential, err := credentials.NewCredential(cfg)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create CDN client, %v", err)
		return nil
	}
	c := &openapi.Config{
		Endpoint:   tea.String("cdn.aliyuncs.com"),
		Credential: akCredential,
	}
	client := &cdn20180510.Client{}
	client, err = cdn20180510.NewClient(c)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create CDN client, %v", err)
		return nil
	}
	return client
}

func (d *Driver) createCasClient() *cas20200407.Client {
	cfg := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(d.AccessKeyID).
		SetAccessKeySecret(d.AccessKeySecret)
	akCredential, err := credentials.NewCredential(cfg)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create CAS client, %v", err)
		return nil
	}
	c := &openapi.Config{
		Endpoint:   tea.String("cas.aliyuncs.com"),
		Credential: akCredential,
	}
	client := &cas20200407.Client{}
	client, err = cas20200407.NewClient(c)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create CAS client, %v", err)
		return nil
	}
	return client
}

func (d *Driver) createBss() *bssopenapi20171214.Client {
	cfg := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(d.AccessKeyID).
		SetAccessKeySecret(d.AccessKeySecret)
	akCredential, err := credentials.NewCredential(cfg)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create CAS client, %v", err)
		return nil
	}
	c := &openapi.Config{
		Endpoint:   tea.String("cas.aliyuncs.com"),
		Credential: akCredential,
	}
	// Endpoint 请参考 https://api.aliyun.com/product/BssOpenApi
	c.Endpoint = tea.String("business.aliyuncs.com")
	client := &bssopenapi20171214.Client{}
	client, err = bssopenapi20171214.NewClient(c)
	if err != nil {
		log.GetLogger().ErrorF("aliyun: unable to create BSS client, %v", err)
		return nil
	}
	return client
}
