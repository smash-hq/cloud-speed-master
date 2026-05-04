package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"csm-common/enums"
	"csm-common/log"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"go.uber.org/zap"
)

// 元数据键名常量
const (
	metadataLastVendor = "last_vendor"
	suffixID           = "_CDN_ID"
	suffixCNAME        = "_CNAME"
	suffixZone         = "_ZONE_ID"
	suffixCert         = "_CERT_ID"
	suffixDNSRecord    = "_DNS_RECORD_ID" // 按 vendor 区分的 DNS 记录 ID
)

// Resource 资源标识（用于定位资源）
type Resource struct {
	ID   string `json:"id"`   // 资源 ID（如 zone_id, site_id, cert_id）
	Name string `json:"name"` // 资源名称（如 domain）
}

// DeployStep 部署步骤
type DeployStep struct {
	Vendor    enums.CloudVendorType `json:"vendor"`         // 步骤执行厂家
	AccountID string                `json:"accountId"`      // 账号
	Operation enums.Operation       `json:"operation"`      // 步骤名称
	Resource  Resource              `json:"resource"`       // 操作资源单元
	Data      *string               `json:"data,omitempty"` // 执行数据，根据不同步骤动态解析，也可以直接传输特定资源的 ID
}

// DeployTask 任务
type DeployTask struct {
	// 步骤列表（有序）
	Steps    []DeployStep       `json:"steps"`
	Metadata *map[string]string `json:"metadata"`

	// 当前执行的步骤索引
	currentStepIndex int
	// 当前执行的步骤（运行时使用）
	Step DeployStep `json:"-"`

	// 轮询配置
	NeedPoll bool          // 是否需要轮询等待部署完成
	SiteInfo *sdk.SiteInfo // 当前站点信息（用于轮询）
}

func (t *DeployTask) String() string {
	indent, _ := json.MarshalIndent(t, "", "  ")
	return string(indent)
}

// executeSingleStep 执行单个步骤（内部方法）
// 返回 siteInfo 用于支持轮询
func (t *DeployTask) executeSingleStep(ctx context.Context) (*sdk.SiteInfo, error) {
	stepDetail := t.Step
	resourceType := stepDetail.Operation.GetResourceType()

	driver, err := sdk.GetManager().GetDriver(ctx, stepDetail.AccountID, resourceType)
	if err != nil {
		return nil, fmt.Errorf("get driver failed: %v", err)
	}
	if stepDetail.Vendor.String() != driver.Name() {
		return nil, fmt.Errorf("vendor mismatch: expected %s, got %s, account id: %s", stepDetail.Vendor.String(), driver.Name(), stepDetail.AccountID)
	}

	var siteInfo *sdk.SiteInfo
	var result error
	switch resourceType {
	case enums.ResourceTypeCDN:
		siteInfo, result = t.executeCDNStep(ctx, driver)
	case enums.ResourceTypeDNS:
		_, result = t.executeDNSStep(ctx, driver)
	case enums.ResourceTypeZone:
		_, result = t.executeZonesStep(ctx, driver)
	case enums.ResourceTypeCert:
		_, result = t.executeCertStep(ctx, driver)
	case enums.ResourceTypeOSS, enums.ResourceTypeNAS, enums.ResourceTypeECS, enums.ResourceTypeRDS:
		result = fmt.Errorf("unsupported resource type: %s", resourceType)
	default:
		result = fmt.Errorf("unsupported resource type: %s", resourceType)
	}

	if result == nil {
		// 步骤执行成功，记录元数据
		t.SetMetadata(fmt.Sprintf("last_step_%s_status", resourceType), "success")
	} else {
		// 步骤执行失败，记录错误信息
		t.SetMetadata(fmt.Sprintf("last_step_%s_error", resourceType), result.Error())
	}

	return siteInfo, result
}

// Rollback 回滚操作（逆序回滚已执行的步骤）
// RollbackResult 单个步骤的回滚结果
type RollbackResult struct {
	StepIndex int
	Operation enums.Operation
	Success   bool
	Error     error
}

// Rollback 回滚任务，返回每个步骤的回滚结果
func (t *DeployTask) Rollback(ctx context.Context) []RollbackResult {
	if len(t.Steps) == 0 {
		return nil
	}

	var results []RollbackResult

	// 从当前步骤开始，逆序回滚已执行的步骤
	for i := t.currentStepIndex; i >= 0; i-- {
		step := t.Steps[i]
		t.Step = step

		result := RollbackResult{
			StepIndex: i,
			Operation: step.Operation,
		}

		// 获取对应资源的回滚方法
		resourceType := step.Operation.GetResourceType()
		driver, err := sdk.GetManager().GetDriver(ctx, step.AccountID, resourceType)
		if err != nil {
			result.Success = false
			result.Error = fmt.Errorf("get driver failed: %v", err)
			results = append(results, result)
			continue
		}

		if err := t.rollbackSingleStep(ctx, driver, step.Operation); err != nil {
			log.GetLogger().ErrorF("rollback step %d (%s) failed: %v", i, step.Operation, err)
			result.Success = false
			result.Error = err
		} else {
			result.Success = true
		}
		results = append(results, result)
	}

	return results
}

// rollbackSingleStep 回滚单个步骤
func (t *DeployTask) rollbackSingleStep(ctx context.Context, driver sdk.Driver, step enums.Operation) error {
	resourceType := step.GetResourceType()

	switch resourceType {
	case enums.ResourceTypeCDN:
		return t.rollbackCDNStep(ctx, driver, step)
	case enums.ResourceTypeDNS:
		return t.rollbackDNSStep(ctx, driver, step)
	case enums.ResourceTypeZone:
		return t.rollbackZoneStep(ctx, driver, step)
	case enums.ResourceTypeCert:
		return t.rollbackCertStep(ctx, driver, step)
	default:
		return fmt.Errorf("unsupported resource type for rollback: %s", resourceType)
	}
}

// rollbackZoneStep 回滚 Zone 步骤
func (t *DeployTask) rollbackZoneStep(ctx context.Context, driver sdk.Driver, step enums.Operation) error {
	stepDetail := t.Step

	switch step {
	case enums.OpZoneCreate:
		// 使用 metadata 中保存的创建后返回的区域 ID
		vendorStr := string(stepDetail.Vendor)
		zoneID := t.GetMetadata(vendorStr + suffixZone)
		var ident = sdk.ZoneIdent{
			ID:   zoneID,
			Name: stepDetail.Resource.Name,
		}
		iZone := driver.Zone(ident)
		return iZone.Delete(ctx)
	case enums.OpZoneUpdate, enums.OpZoneDelete:
		return fmt.Errorf("rollback %s not supported, manual intervention required", step)
	default:
		return fmt.Errorf("unsupported zone step for rollback: %s", step)
	}
}

// rollbackCertStep 回滚证书步骤
func (t *DeployTask) rollbackCertStep(ctx context.Context, driver sdk.Driver, step enums.Operation) error {
	stepDetail := t.Step

	switch step {
	case enums.OpCertApply:
		return fmt.Errorf("rollback apply certificate not supported, manual intervention required")
	case enums.OpCertUpload:
		// 使用 metadata 中保存的创建后返回的证书 ID
		vendorStr := string(stepDetail.Vendor)
		certID := t.GetMetadata(vendorStr + suffixCert)
		var ident = sdk.CertIdent{
			ID:   certID,
			Name: stepDetail.Resource.Name,
		}
		iCert := driver.Cert(ident)
		return iCert.Delete(ctx)
	case enums.OpCertUpdate:
		return fmt.Errorf("rollback update certificate not supported, manual intervention required")
	case enums.OpCertDelete:
		return fmt.Errorf("rollback delete certificate not supported, manual intervention required")
	default:
		return fmt.Errorf("unsupported cert step for rollback: %s", step)
	}
}

// rollbackCDNStep 回滚 CDN 步骤
func (t *DeployTask) rollbackCDNStep(ctx context.Context, driver sdk.Driver, step enums.Operation) error {
	stepDetail := t.Step

	switch step {
	case enums.OpCDNCreate:
		// 使用 metadata 中保存的创建后返回的资源 ID
		vendorStr := string(stepDetail.Vendor)
		resourceID := t.GetMetadata(vendorStr + suffixID)
		var ident = sdk.CDNIdent{
			ID:   resourceID,
			Name: stepDetail.Resource.Name,
		}
		iCDN := driver.CDN(ident)

		// 先禁用站点
		if err := iCDN.Disable(ctx); err != nil {
			return fmt.Errorf("disable site failed: %v", err)
		}

		// 轮询等待站点禁用完成（每 2 秒检查一次）
		if err := t.pollUntilDisabled(ctx, iCDN, 60); err != nil {
			return err
		}

		// 禁用完成后执行删除
		return iCDN.Delete(ctx)
	case enums.OpCDNUpdate:
		return fmt.Errorf("rollback update site not supported, manual intervention required")
	case enums.OpCDNDelete:
		return fmt.Errorf("rollback delete site not supported, manual intervention required")
	default:
		return fmt.Errorf("unsupported CDN step for rollback: %s", step)
	}
}

// pollUntilDisabled 轮询等待站点禁用完成
// maxWaitSeconds: 最大等待秒数
// 至少轮询 2 次，确保禁用状态已稳定
func (t *DeployTask) pollUntilDisabled(ctx context.Context, iCDN sdk.ICDNManager, maxWaitSeconds int) error {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	timeout := time.After(time.Duration(maxWaitSeconds) * time.Second)
	minPollCount := 2
	pollCount := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			return fmt.Errorf("poll timeout: site not disabled after %d seconds", maxWaitSeconds)
		case <-ticker.C:
			pollCount++
			site, err := iCDN.Get(ctx)
			if err != nil {
				log.GetLogger().Warn("poll check failed, retrying...", zap.Error(err))
				continue
			}
			if site.Status == enums.DeployStateTypePaused {
				if pollCount >= minPollCount {
					log.GetLogger().Info("site disabled successfully", zap.Int("poll_count", pollCount))
					return nil
				}
				// 未达到最小轮询次数，继续等待确认
				log.GetLogger().Info("site appears disabled, waiting for confirmation...",
					zap.Int("poll_count", pollCount))
				continue
			}
			if pollCount < minPollCount {
				log.GetLogger().Info("site not yet disabled, retrying...",
					zap.Int("poll_count", pollCount),
					zap.String("status", string(site.Status)))
				continue
			}
			return fmt.Errorf("site is not disabled after %d polls (status: %s)", pollCount, site.Status)
		}
	}
}

// rollbackDNSStep 回滚 DNS 步骤
func (t *DeployTask) rollbackDNSStep(ctx context.Context, driver sdk.Driver, step enums.Operation) error {
	stepDetail := t.Step
	var ident = sdk.DNSIdent{
		ID:   stepDetail.Resource.ID,
		Name: stepDetail.Resource.Name,
	}
	iDNS := driver.DNS(ident)

	switch step {
	case enums.OpDNSCreate:
		vendorStr := string(stepDetail.Vendor)
		recordID := t.GetMetadata(vendorStr + suffixDNSRecord)
		if recordID == "" {
			return fmt.Errorf("cannot rollback create DNS: record ID not found in metadata for vendor %s", vendorStr)
		}
		return iDNS.Delete(ctx, recordID)
	case enums.OpDNSUpdate:
		return fmt.Errorf("rollback update DNS record not supported, manual intervention required")
	case enums.OpDNSDelete:
		return fmt.Errorf("rollback delete DNS record not supported, manual intervention required")
	default:
		return fmt.Errorf("unsupported DNS step for rollback: %s", step)
	}
}

// Cancel 取消操作（停止执行后续步骤）
// SetMetadata 设置元数据键值对
func (t *DeployTask) SetMetadata(key, value string) {
	if t.Metadata == nil {
		t.Metadata = &map[string]string{}
	}
	(*t.Metadata)[key] = value
}

// GetMetadata 获取元数据值
func (t *DeployTask) GetMetadata(key string) string {
	if t.Metadata == nil {
		return ""
	}
	value, ok := (*t.Metadata)[key]
	if !ok {
		return ""
	}
	return value
}

// unmarshalStepData 解析步骤数据为指定类型
func unmarshalStepData[T any](data *string, target *T) error {
	if data == nil {
		return fmt.Errorf("step data is nil")
	}
	if err := json.Unmarshal([]byte(*data), target); err != nil {
		return fmt.Errorf("unmarshal step data failed: %v", err)
	}
	return nil
}

// executeCDNStep 执行 CDN 相关步骤
func (t *DeployTask) executeCDNStep(ctx context.Context, driver sdk.Driver) (*sdk.SiteInfo, error) {
	stepDetail := t.Step
	vendor := stepDetail.Vendor

	// 获取云厂商资源 ID（优先从 metadata 中的 site_id，只有创建时 metadata 才有）
	resourceID := stepDetail.Resource.ID
	if resourceID == "" && t.Metadata != nil {
		if id, ok := (*t.Metadata)["site_id"]; ok && id != "" {
			resourceID = id
		}
	}

	ident := sdk.CDNIdent{
		ID:   resourceID,
		Name: stepDetail.Resource.Name,
	}

	iCDN := driver.CDN(ident)

	switch stepDetail.Operation {
	case enums.OpCDNCreate, enums.OpCDNUpdate:
		site, err := t.createOrUpdateSite(ctx, iCDN, stepDetail.Operation)
		if err != nil {
			return nil, err
		}
		t.setSiteMetadata(site, vendor)
		return site, nil

	case enums.OpCDNDelete:
		return nil, iCDN.Delete(ctx)

	default:
		return nil, fmt.Errorf("unsupported CDN step: %s", stepDetail.Operation)
	}
}

// createOrUpdateSite 创建或更新站点（提取公共逻辑）
func (t *DeployTask) createOrUpdateSite(ctx context.Context, iCDN sdk.ICDNManager, operation enums.Operation) (*sdk.SiteInfo, error) {
	vendor := t.Step.Vendor

	data := t.Step.Data
	var sc sdk.SiteConfig

	if data != nil {
		if err := json.Unmarshal([]byte(*data), &sc); err != nil {
			return nil, fmt.Errorf("unmarshal site config failed: %v", err)
		}
	}

	// AWS 需要设置 CNAME
	if vendor == enums.CloudVendorTypeAWS {
		lastVendor := t.GetMetadata(metadataLastVendor)
		if cname := t.GetMetadata(lastVendor + suffixCNAME); cname != "" {
			sc.CNAME = &cname
		}
	}

	if operation == enums.OpCDNCreate {
		return iCDN.Create(ctx, &sc)
	}
	return iCDN.Update(ctx, &sc)
}

// setSiteMetadata 设置站点元数据
func (t *DeployTask) setSiteMetadata(site *sdk.SiteInfo, vendor enums.CloudVendorType) {
	if site == nil {
		log.GetLogger().Warn("site is nil, cannot set metadata")
		return
	}
	vendorStr := string(vendor)
	t.SetMetadata(vendorStr+suffixID, site.ID)
	t.SetMetadata(vendorStr+suffixCNAME, site.CNAME)
	t.SetMetadata(metadataLastVendor, vendorStr)
	// 同时设置通用的 site_id 和 cname，供 Notifier 更新 CDN 状态使用
	t.SetMetadata("site_id", site.ID)
	t.SetMetadata("cname", site.CNAME)
}

// executeDNSStep 执行 DNS 相关步骤
func (t *DeployTask) executeDNSStep(ctx context.Context, driver sdk.Driver) (*sdk.SiteInfo, error) {
	stepDetail := t.Step
	var ident = sdk.DNSIdent{
		ID:   stepDetail.Resource.ID,
		Name: stepDetail.Resource.Name,
	}
	iDNS := driver.DNS(ident)

	switch stepDetail.Operation {
	case enums.OpDNSCreate:
		return nil, t.createDNSRecord(ctx, iDNS)

	case enums.OpDNSUpdate:
		return nil, t.updateDNSRecord(ctx, iDNS)

	case enums.OpDNSDelete:
		if stepDetail.Data == nil {
			return nil, fmt.Errorf("delete DNS record failed: data is nil")
		}
		return nil, iDNS.Delete(ctx, *stepDetail.Data)

	default:
		return nil, fmt.Errorf("unsupported DNS step: %s", stepDetail.Operation)
	}
}

// createDNSRecord 创建 DNS 记录
func (t *DeployTask) createDNSRecord(ctx context.Context, iDNS sdk.IDNSManager) error {
	var record sdk.DNSRecord
	if err := unmarshalStepData(t.Step.Data, &record); err != nil {
		return fmt.Errorf("create DNS record failed: %w", err)
	}

	recordID, err := iDNS.Create(ctx, &record)
	if err != nil {
		return fmt.Errorf("create DNS record failed: %w", err)
	}

	// 保存创建的记录 ID 到 metadata，用于回滚删除
	vendorStr := string(t.Step.Vendor)
	t.SetMetadata(vendorStr+suffixDNSRecord, recordID)

	return nil
}

// updateDNSRecord 更新 DNS 记录
func (t *DeployTask) updateDNSRecord(ctx context.Context, iDNS sdk.IDNSManager) error {
	var record sdk.DNSRecord
	if err := unmarshalStepData(t.Step.Data, &record); err != nil {
		return fmt.Errorf("update DNS record failed: %w", err)
	}

	if err := iDNS.Update(ctx, &record); err != nil {
		return fmt.Errorf("update DNS record failed: %w", err)
	}
	return nil
}

func (t *DeployTask) executeZonesStep(ctx context.Context, driver sdk.Driver) (*sdk.SiteInfo, error) {
	stepDetail := t.Step
	var ident = sdk.ZoneIdent{
		ID:   stepDetail.Resource.ID,
		Name: stepDetail.Resource.Name,
	}
	iZone := driver.Zone(ident)
	switch stepDetail.Operation {
	case enums.OpZoneCreate:
		create, err := iZone.Create(ctx)
		if err != nil {
			return nil, fmt.Errorf("create zone failed: %w", err)
		}
		t.SetMetadata(string(stepDetail.Vendor)+suffixZone, create.ID)
		return nil, nil
	case enums.OpZoneUpdate:
		return nil, fmt.Errorf("update zone not supported")
	case enums.OpZoneDelete:
		return nil, iZone.Delete(ctx)
	default:
		return nil, fmt.Errorf("unsupported zones step: %s", stepDetail.Operation)
	}
}

func (t *DeployTask) executeCertStep(ctx context.Context, driver sdk.Driver) (*sdk.SiteInfo, error) {
	stepDetail := t.Step
	var ident = sdk.CertIdent{
		ID:   stepDetail.Resource.ID,
		Name: stepDetail.Resource.Name,
	}
	iCert := driver.Cert(ident)

	switch stepDetail.Operation {
	case enums.OpCertUpload, enums.OpCertUpdate:
		certInfo, err := t.uploadOrUpdateCert(ctx, iCert, stepDetail.Operation)
		if err != nil {
			return nil, err
		}
		t.setCertMetadata(certInfo)
		return nil, nil

	case enums.OpCertDelete:
		return nil, iCert.Delete(ctx)

	case enums.OpCertApply:
		certInfo, err := iCert.Apply(ctx)
		if err != nil {
			return nil, fmt.Errorf("apply certificate failed: %w", err)
		}
		t.setCertMetadata(certInfo)
		return nil, nil

	default:
		return nil, fmt.Errorf("unsupported cert step: %s", stepDetail.Operation)
	}
}

// uploadOrUpdateCert 上传或更新证书（提取公共逻辑）
func (t *DeployTask) uploadOrUpdateCert(ctx context.Context, iCert sdk.ICertManager, operation enums.Operation) (*sdk.CertInfo, error) {
	var cert sdk.CertificateRequest
	if err := unmarshalStepData(t.Step.Data, &cert); err != nil {
		return nil, fmt.Errorf("%s certificate failed: %w", operation, err)
	}

	var certInfo *sdk.CertInfo
	var err error

	if operation == enums.OpCertUpload {
		certInfo, err = iCert.Upload(ctx, &cert)
		if err != nil {
			return nil, fmt.Errorf("upload certificate failed: %w", err)
		}
	} else {
		certInfo, err = iCert.Update(ctx, &cert)
		if err != nil {
			return nil, fmt.Errorf("update certificate failed: %w", err)
		}
	}

	return certInfo, nil
}

// setCertMetadata 设置证书元数据
func (t *DeployTask) setCertMetadata(certInfo *sdk.CertInfo) {
	if certInfo != nil && certInfo.ID != nil {
		t.SetMetadata(string(t.Step.Vendor)+suffixCert, *certInfo.ID)
	}
}

// ============================================================================
// 轮询支持
// ============================================================================

// WaitForComplete 等待资源部署完成（用于异步部署场景如 AWS CloudFront）
func (t *DeployTask) WaitForComplete(ctx context.Context, timeoutSeconds int) (*sdk.SiteInfo, error) {
	if !t.NeedPoll || t.SiteInfo == nil {
		return t.SiteInfo, nil
	}

	ident := sdk.CDNIdent{
		ID:   t.SiteInfo.ID,
		Name: t.SiteInfo.Domain,
	}

	driver, err := sdk.GetManager().GetDriver(ctx, t.Step.AccountID, enums.ResourceTypeCDN)
	if err != nil {
		return nil, fmt.Errorf("get driver failed: %v", err)
	}

	iCDN := driver.CDN(ident)

	siteInfo, err := iCDN.WaitForReady(ctx, timeoutSeconds, t.SiteInfo)
	if err != nil {
		return nil, fmt.Errorf("wait for ready failed: %w", err)
	}

	return siteInfo, nil
}
