package dnsla

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla/internal"
)

// Driver DNSLA 驱动实现
type Driver struct {
	ApiID     string `json:"apiId,omitempty"`
	APISecret string `json:"apiSecret,omitempty"`
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	apiId, ok := config["apiId"].(string)
	if !ok || apiId == "" {
		return nil, fmt.Errorf("dnsla: missing or invalid 'apiId'")
	}
	apiSecret, ok := config["apiSecret"].(string)
	if !ok || apiSecret == "" {
		return nil, fmt.Errorf("dnsla: missing or invalid 'apiSecret'")
	}

	return &Driver{
		ApiID:     apiId,
		APISecret: apiSecret,
	}, nil
}

// Register 注册 DNSLA 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeDNSLA), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeDNSLA)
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
	log.GetLogger().InfoF("[DNSLA] Validate called with config:\n%s", d.ToJSONRaw())

	client := internal.NewClient(d.ApiID, d.APISecret)
	var response internal.Response[string]
	err := client.Get(ctx, "", &response)
	if err != nil {
		log.GetLogger().ErrorF("[DNSLA] Validate failed: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("dnsla: validation failed: %w", err)
	}

	if response.Code == 200 {
		log.GetLogger().InfoF("[DNSLA] Validate succeeded")
		return sdk.AccountValidate{Valid: true}, nil
	}

	log.GetLogger().ErrorF("[DNSLA] Validate failed: API returned non-200 status")
	return sdk.AccountValidate{Valid: false}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[DNSLA] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: internal.NewClient(d.ApiID, d.APISecret)}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[DNSLA] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: internal.NewClient(d.ApiID, d.APISecret)}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[DNSLA] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: internal.NewClient(d.ApiID, d.APISecret)}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[DNSLA] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: internal.NewClient(d.ApiID, d.APISecret)}
}

// Finance 获取财务管理接口
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().Info("[DNSLA] Driver.Finance called")
	return &financeService{client: internal.NewClient(d.ApiID, d.APISecret)}
}
