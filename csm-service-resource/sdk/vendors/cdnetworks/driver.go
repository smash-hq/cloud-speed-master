package cdnetworks

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks/internal"
)

// Driver CDNetworks 驱动实现
type Driver struct {
	accessKey  string
	secretKey  string
	contractID string
	itemID     string
}

// newDriver 构造函数
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	accessKey, ok := config["accessKey"].(string)
	if !ok || accessKey == "" {
		return nil, fmt.Errorf("cdnetworks: missing or invalid 'accessKey'")
	}
	secretKey, ok := config["secretKey"].(string)
	if !ok || secretKey == "" {
		return nil, fmt.Errorf("cdnetworks: missing or invalid 'secretKey'")
	}
	contractId, ok := config["contractId"].(string)
	if !ok || contractId == "" {
		log.GetLogger().Info("cdnetworks: missing or invalid 'contractId'")
	}
	itemId, ok := config["itemId"].(string)
	if !ok || itemId == "" {
		log.GetLogger().Info("cdnetworks: missing or invalid 'itemId'")
	}

	return &Driver{
		accessKey:  accessKey,
		secretKey:  secretKey,
		contractID: contractId,
		itemID:     itemId,
	}, nil
}

// Register 注册 CDNetworks 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeCdnetworks), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeCdnetworks)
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
	log.GetLogger().InfoF("[CDNetworks] Validate called with config:\n%s", d.ToJSONRaw())

	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	type GetAccountSummaryRequest struct{}
	var request = GetAccountSummaryRequest{}
	resp := internal.GetAccountSummaryResponse{}
	reqId, err := client.Post(ctx, "/user/summary", request, &resp)

	if err != nil {
		log.GetLogger().ErrorF("[CDNetworks] Validate failed: %v, requestId: %s", err, reqId)
		errorMsg := fmt.Sprintf("cdnetworks: account is invalid, failed to get account summary: %s", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("%s", errorMsg)
	}

	if resp.Code != nil && *resp.Code != "0" {
		log.GetLogger().ErrorF("[CDNetworks] Validate failed: %s, requestId: %s", *resp.Msg, reqId)
		errorMsg := fmt.Sprintf("cdnetworks: account is invalid, failed to get account summary: %s", *resp.Msg)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("%s", errorMsg)
	}

	log.GetLogger().InfoF("[CDNetworks] Validate succeeded")
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[CDNetworks] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	return &zoneService{ident: ident, client: client}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[CDNetworks] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	return &dnsService{ident: ident, client: client}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[CDNetworks] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	return &cdnService{ident: ident, client: client}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[CDNetworks] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	// 创建复用的客户端实例
	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	return &certService{ident: ident, client: client}
}

// Finance 财务管理服务实现
func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().InfoF("[CDNetworks] Driver.Finance called")
	// 创建复用的客户端实例
	client := internal.NewClient(d.accessKey, d.secretKey, d.contractID, d.itemID)
	return &financeService{client: client}
}
