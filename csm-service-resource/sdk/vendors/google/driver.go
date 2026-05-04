package google

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"encoding/json"
	"errors"
	"fmt"

	billing "cloud.google.com/go/billing/apiv1"
	computev1 "cloud.google.com/go/compute/apiv1"
	"cloud.google.com/go/compute/apiv1/computepb"
	"github.com/cloud-speed/csm-service-resource/sdk"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// Driver Google 驱动实现
type Driver struct {
	Account   string `json:"account,omitempty"`
	ProjectID string `json:"projectId,omitempty"`
}

// 构造函数：从通用配置中提取所需字段
func newDriver(config map[string]interface{}) (sdk.Driver, error) {
	token, ok := config["account"].(string)
	if !ok || token == "" {
		return nil, fmt.Errorf("google: missing or invalid 'account'")
	}
	projectId, ok := config["projectId"].(string)
	if !ok || projectId == "" {
		return nil, fmt.Errorf("google: missing or invalid 'projectId'")
	}

	return &Driver{
		Account:   token,
		ProjectID: projectId,
	}, nil
}

// Register 注册 Google 驱动
func Register() {
	sdk.Register(string(enums.CloudVendorTypeGCP), newDriver)
}

// Name 返回驱动名称
func (d *Driver) Name() string {
	return string(enums.CloudVendorTypeGCP)
}

// Types 返回支持的资源类型
func (d *Driver) Types() []enums.ResourceType {
	return []enums.ResourceType{
		enums.ResourceTypeCDN,
		enums.ResourceTypeDNS,
	}
}

func (d *Driver) ToJSONRaw() string {
	indent, _ := json.MarshalIndent(d, "", "  ")
	return string(indent)
}

// Validate 验证账号
func (d *Driver) Validate(ctx context.Context) (sdk.AccountValidate, error) {
	log.GetLogger().InfoF("[Google] Validate called with config:\n%s", d.ToJSONRaw())

	opts := option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(d.Account))

	client, err := computev1.NewBackendServicesRESTClient(ctx, opts)
	if err != nil {
		log.GetLogger().ErrorF("[Google] Validate failed: unable to create client: %v", err)
		return sdk.AccountValidate{Valid: false}, fmt.Errorf("google: failed to create client: %w", err)
	}
	defer func(client *computev1.BackendServicesClient) {
		err := client.Close()
		if err != nil {
			log.GetLogger().ErrorF("[Google] Failed to close client: %v", err)
		}
	}(client)

	req := &computepb.ListBackendServicesRequest{
		Project: d.ProjectID,
	}

	log.GetLogger().InfoF("[Google] Checking account validity...")
	it := client.List(ctx, req)
	for {
		_, err := it.Next()
		if errors.Is(err, iterator.Done) {
			break
		}
		if err != nil {
			log.GetLogger().ErrorF("[Google] Validate failed: %v", err)
			return sdk.AccountValidate{Valid: false}, fmt.Errorf("google: failed to list backend services: %w", err)
		}
	}

	log.GetLogger().InfoF("[Google] Validate succeeded")
	return sdk.AccountValidate{Valid: true}, nil
}

// Zone 获取 Zone 资源管理接口
func (d *Driver) Zone(ident sdk.ZoneIdent) sdk.IZoneManager {
	log.GetLogger().InfoF("[Google] Driver.Zone called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &zoneService{ident: ident, client: d.createService(context.Background())}
}

// DNS 获取 DNS 记录管理接口
func (d *Driver) DNS(ident sdk.DNSIdent) sdk.IDNSManager {
	log.GetLogger().InfoF("[Google] Driver.DNS called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &dnsService{ident: ident, client: d.createService(context.Background())}
}

// CDN 获取 CDN 站点管理接口
func (d *Driver) CDN(ident sdk.CDNIdent) sdk.ICDNManager {
	log.GetLogger().InfoF("[Google] Driver.CDN called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &cdnService{ident: ident, client: d.createService(context.Background())}
}

// Cert 获取证书管理接口
func (d *Driver) Cert(ident sdk.CertIdent) sdk.ICertManager {
	log.GetLogger().InfoF("[Google] Driver.Cert called - ID: %s, Name: %s", ident.ID, ident.Name)
	return &certService{ident: ident, client: d.createService(context.Background())}
}

func (d *Driver) Finance() sdk.IFinanceManager {
	log.GetLogger().Info("[Google] Driver.Finance called")
	return &financeService{d.createBilling(context.Background())}
}

func (d *Driver) createService(ctx context.Context) *compute.Service {
	service, err := compute.NewService(ctx, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(d.Account)))
	if err != nil {
		log.GetLogger().ErrorF("[Google] failed to create service: %v", err)
		return nil
	}
	return service
}
func (d *Driver) createBilling(ctx context.Context) *billing.CloudBillingClient {
	service, err := billing.NewCloudBillingClient(ctx, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(d.Account)))
	if err != nil {
		log.GetLogger().ErrorF("[Google] failed to create service: %v", err)
		return nil
	}
	return service
}
