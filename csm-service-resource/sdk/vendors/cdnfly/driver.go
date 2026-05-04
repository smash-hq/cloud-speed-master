package cdnfly

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// Driver CDNfly 驱动实现
type Driver struct {
	Endpoint  string
	ApiKey    string
	ApiSecret string
	PackageID int // 套餐 ID
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	endpoint, ok := config["endpoint"].(string)
	if !ok || endpoint == "" {
		return nil, fmt.Errorf("cdnfly: missing or invalid 'endpoint'")
	}

	apiKey, ok := config["apiKey"].(string)
	if !ok || apiKey == "" {
		return nil, fmt.Errorf("cdnfly: missing or invalid 'apiKey'")
	}

	apiSecret, ok := config["apiSecret"].(string)
	if !ok || apiSecret == "" {
		return nil, fmt.Errorf("cdnfly: missing or invalid 'apiSecret'")
	}

	i := config["packageId"]
	if i == nil {
		return nil, fmt.Errorf("cdnfly: missing or invalid 'packageId'")
	}
	var packageIDInt int
	// 多类型转换尝试
	packageIDFloat, ok := i.(float64)
	if ok {
		packageIDInt = int(packageIDFloat)
	} else {
		s := i.(string)
		ii, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("cdnfly: missing or invalid 'packageId'")
		}
		packageIDInt = int(ii)
	}

	return &Driver{
		Endpoint:  endpoint,
		ApiKey:    apiKey,
		ApiSecret: apiSecret,
		PackageID: packageIDInt,
	}, nil
}

// Register 注册 CDNfly 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeCdnfly), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeCdnfly)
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
	log.GetLogger().InfoF("[CDNfly] Validate called with config:\n%s", d.ToJSONRaw())

	type GetAccountSummaryRequest struct{}
	var resp = internal.GenericResponse[internal.UserInfo]{}
	client := internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)
	err := client.Get(ctx, "/v1/user", &resp)
	if err != nil {
		log.GetLogger().ErrorF("[CDNfly] Validate failed: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("cdnfly: account is invalid, failed to get account summary: %s", err)
	}
	if !utils.IsZeroCode(resp.Code) {
		log.GetLogger().ErrorF("[CDNfly] Validate failed: %v", resp.Msg)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("cdnfly: account is invalid, failed to get account summary: %s", resp.Msg)
	}
	if resp.Data.Id <= 0 {
		log.GetLogger().ErrorF("[CDNfly] Validate failed: invalid user id")
		return sdk.AccountValidate{Valid: false}, nil
	}
	if resp.Data.Email == "" {
		log.GetLogger().ErrorF("[CDNfly] Validate failed: empty user email")
		return sdk.AccountValidate{Valid: false}, nil
	}
	return sdk.AccountValidate{Valid: true}, nil
	//var response = internal.GenericResponse[any]{}
	//err = client.Get(ctx, "/v1/user-packages/"+strconv.Itoa(d.PackageID), &response)
	//if err != nil {
	//	log.GetLogger().ErrorF("[CDNfly] Validate failed: %v", err)
	//	return sdk.AccountValidate{Valid: false}, fmt.Errorf("cdnfly: account is invalid, failed to get package info: %s", err)
	//}
	//if utils.IsZeroCode(response.Code) {
	//	log.GetLogger().InfoF("[CDNfly] Validate succeeded")
	//	return sdk.AccountValidate{Valid: true}, nil
	//}
	//
	//log.GetLogger().ErrorF("[CDNfly] Validate failed: %v", response.Msg)
	//return sdk.AccountValidate{Valid: false}, fmt.Errorf("%s", response.Msg)
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[CDNfly] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[CDNfly] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[CDNfly] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[CDNfly] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)}
}

// Finance 获取财务管理接口
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().Info("[CDNfly] Driver.Finance called")
	return &financeService{client: internal.NewClient(d.Endpoint, d.ApiKey, d.ApiSecret, d.PackageID)}
}
