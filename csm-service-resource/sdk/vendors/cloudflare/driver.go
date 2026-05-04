package cloudflare

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/option"
)

// Driver Cloudflare 驱动实现
type Driver struct {
	ApiKey    string `json:"apiKey,omitempty"`
	AccountId string `json:"accountId,omitempty"`
	Email     string `json:"email,omitempty"` // 可选，Cloudflare API Token 模式通常不需要
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	token, ok := config["apiKey"].(string)
	if !ok || token == "" {
		return nil, fmt.Errorf("cloudflare: missing or invalid 'ApiKey'")
	}

	email, ok := config["email"].(string)
	if !ok || email == "" {
		return nil, fmt.Errorf("cloudflare: missing or invalid 'Email'")
	}
	// 添加 AccountId 的处理
	accountId, _ := config["accountId"].(string) // 可选

	return &Driver{
		ApiKey:    token,
		Email:     email,
		AccountId: accountId,
	}, nil
}

// createClient 创建新的客户端实例（每次调用返回新实例）
func (d *Driver) createClient() *cloudflare.Client {
	return cloudflare.NewClient(
		option.WithAPIKey(d.ApiKey),
		option.WithAPIEmail(d.Email),
	)
}

// Register 注册 Cloudflare 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeCloudflare), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeCloudflare)
}

// Types 返回支持的资源类型
func (d *Driver) Types() []enums.ResourceType {
	return []enums.ResourceType{
		enums.ResourceTypeCDN,
		enums.ResourceTypeDNS,
		enums.ResourceTypeZone,
	}
}

func (d *Driver) ToJSONRaw() string {
	indent, _ := json.MarshalIndent(d, "", "  ")
	return string(indent)
}

// Validate 验证账号
func (d *Driver) Validate(ctx context.Context) (sdk.AccountValidate, error) {
	log.GetLogger().InfoF("[Cloudflare] Validate called with config:\n%s", d.ToJSONRaw())

	client := d.createClient()
	res, err := client.User.Get(ctx)
	if err != nil {
		log.GetLogger().ErrorF("[Cloudflare] Validate failed: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("cloudflare: failed to verify api key: %w", err)
	}

	if res.ID == "" {
		log.GetLogger().ErrorF("[Cloudflare] Validate failed: token is not active")
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("cloudflare: token is not active")
	}

	log.GetLogger().InfoF("[Cloudflare] Validate succeeded, UserId: %s", res.ID)
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[Cloudflare] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)

	return &zoneService{ident: ident, client: d.createClient()}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[Cloudflare] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: d.createClient()}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[Cloudflare] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: d.createClient()}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[Cloudflare] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: d.createClient()}
}

// Finance 获取财务管理接口
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().InfoF("[Cloudflare] Driver.Finance called")
	return &financeService{client: d.createClient()}
}
