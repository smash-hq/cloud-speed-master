package service

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	resourcetask "csm-common/task"
	"encoding/json"

	"github.com/cloud-speed/csm-service-resource/internal/model"
	"gorm.io/gorm"
)

// ParamExtract 参数提取配置
type ParamExtract struct {
	From string `json:"from"` // task.Params 中的参数名
	To   string `json:"to"`   // 目标字段名：ID/Name 或其他（放入 Data）
}

// isResourceField 判断是否是 Resource 的核心字段
func isResourceField(to string) bool {
	switch to {
	case "R_id", "R_name":
		return true
	}
	return false
}

// DeployStepBuilder 步骤构建器函数类型
type DeployStepBuilder func(*resourcetask.Task) []DeployStep

// ResourceBuilders 按资源类型分组的构建器映射
// 结构：ResourceType -> Operation -> Builder
// 对齐 driver 接口设计：Driver.Zone().Create(), Driver.DNS().List(), Driver.CDN().Get(), Driver.Cert().Upload()
var ResourceBuilders = map[enums.ResourceType]map[enums.Operation]DeployStepBuilder{
	enums.ResourceTypeZone: ZoneBuilders,
	enums.ResourceTypeDNS:  DNSBuilders,
	enums.ResourceTypeCDN:  CDNBuilders,
	enums.ResourceTypeCert: CertBuilders,
}

// ZoneBuilders Zone 资源操作构建器（对应 IZoneManager 接口）
var ZoneBuilders = map[enums.Operation]DeployStepBuilder{
	enums.OpZoneCreate:  buildZoneCreate,
	enums.OpZoneGet:     buildZoneGet,
	enums.OpZoneDelete:  buildZoneDelete,
	enums.OpZoneGetNS:   buildZoneGetNS,
	enums.OpZoneEnable:  buildZoneEnable,
	enums.OpZoneDisable: buildZoneDisable,
	enums.OpZoneUpdate:  buildZoneUpdate,
}

// DNSBuilders DNS 资源操作构建器（对应 IDNSManager 接口）
var DNSBuilders = map[enums.Operation]DeployStepBuilder{
	enums.OpDNSList:      buildDNSList,
	enums.OpDNSCreate:    buildDNSCreate,
	enums.OpDNSGet:       buildDNSGet,
	enums.OpDNSUpdate:    buildDNSUpdate,
	enums.OpDNSDelete:    buildDNSDelete,
	enums.OpDNSImport:    buildDNSImport,
	enums.OpDNSDeleteAll: buildDNSDeleteAll,
}

// CDNBuilders CDN 资源操作构建器（对应 ICDNManager 接口）
var CDNBuilders = map[enums.Operation]DeployStepBuilder{
	// 站点管理
	enums.OpCDNCreate:  buildCDNCreate,
	enums.OpCDNGet:     buildCDNGet,
	enums.OpCDNUpdate:  buildCDNUpdate,
	enums.OpCDNDelete:  buildCDNDelete,
	enums.OpCDNEnable:  buildCDNEnable,
	enums.OpCDNDisable: buildCDNDisable,

	// 缓存管理
	enums.OpCDNRefresh: buildCDNRefresh,
	enums.OpCDNPreload: buildCDNPreload,

	// SSL/HTTPS 配置
	enums.OpCDNSSLGet: buildCDNSSLGet,
	enums.OpCDNSSLSet: buildCDNSSLSet,

	// 安全策略
	enums.OpCDNSecurityPolicyGet:    buildCDNSecurityPolicyGet,
	enums.OpCDNSecurityPolicyCreate: buildCDNSecurityPolicyCreate,
	enums.OpCDNSecurityPolicyUpdate: buildCDNSecurityPolicyUpdate,
	enums.OpCDNSecurityPolicyDelete: buildCDNSecurityPolicyDelete,
}

// CertBuilders 证书资源操作构建器（对应 ICertManager 接口）
var CertBuilders = map[enums.Operation]DeployStepBuilder{
	enums.OpCertUpload: buildCertUpload,
	enums.OpCertUpdate: buildCertUpdate,
	enums.OpCertGet:    buildCertGet,
	enums.OpCertDelete: buildCertDelete,
	enums.OpCertList:   buildCertList,
	enums.OpCertApply:  buildCertApply,
}

// buildTask 构建 Task 对象
// 流程：根据 task 的资源类型找到对应 builder 组，再根据 operation 找到具体构建器
func (w *DeployWorker) buildTask(qt *resourcetask.Task) *DeployTask {
	resourceType := getOperationResourceType(qt.Operation)
	if resourceType == "" {
		log.GetLogger().WarnF("[DeployWorker] unsupported operation: %s", qt.Operation)
		return nil
	}

	builders, ok := ResourceBuilders[resourceType]
	if !ok {
		log.GetLogger().WarnF("[DeployWorker] unsupported resource type: %s", resourceType)
		return nil
	}

	builder, ok := builders[qt.Operation]
	if !ok {
		log.GetLogger().WarnF("[DeployWorker] unsupported operation %s for resource type %s", qt.Operation, resourceType)
		return nil
	}

	metadata := &map[string]string{}
	// 如果有内部 CDN 记录 ID，设置到 metadata 中供后续更新 CDN 状态使用
	if cdnID, ok := qt.Params["cdn_id"].(string); ok && cdnID != "" {
		(*metadata)["cdn_id"] = cdnID
	}

	// 为需要 db 的 builder 传入上下文（目前只有 CDN 创建需要）
	steps := builder(qt)

	// 如果是 CDN 创建且尚未设置 vendor/account，尝试注入 CDNfly 账号
	if resourceType == enums.ResourceTypeCDN && qt.Vendor == enums.CloudVendorTypeAWS {
		steps = injectCDNflyAccount(context.Background(), w.db, qt, steps)
	}

	return &DeployTask{
		Steps:    steps,
		Metadata: metadata,
	}
}

// injectCDNflyAccount 为 AWS CDN 创建步骤注入 CDNfly 账号信息
func injectCDNflyAccount(ctx context.Context, db *gorm.DB, qt *resourcetask.Task, steps []DeployStep) []DeployStep {
	if len(steps) == 0 {
		return steps
	}
	cdnflyAccountID := findCDNflyAccount(ctx, db, qt.UserID)
	if cdnflyAccountID == "" {
		log.GetLogger().WarnF("[injectCDNflyAccount] no available CDNfly account for user %s", qt.UserID)
		return nil
	}
	// 第一步使用 CDNfly 账号
	steps[0].Vendor = enums.CloudVendorTypeCdnfly
	steps[0].AccountID = cdnflyAccountID
	return steps
}

// getOperationResourceType 根据 operation 获取对应的资源类型
func getOperationResourceType(op enums.Operation) enums.ResourceType {
	switch op {
	case enums.OpZoneCreate, enums.OpZoneGet, enums.OpZoneDelete, enums.OpZoneGetNS,
		enums.OpZoneEnable, enums.OpZoneDisable, enums.OpZoneUpdate:
		return enums.ResourceTypeZone

	case enums.OpDNSList, enums.OpDNSCreate, enums.OpDNSGet, enums.OpDNSUpdate,
		enums.OpDNSDelete, enums.OpDNSImport, enums.OpDNSDeleteAll:
		return enums.ResourceTypeDNS

	case enums.OpCDNCreate, enums.OpCDNGet, enums.OpCDNUpdate, enums.OpCDNDelete,
		enums.OpCDNEnable, enums.OpCDNDisable, enums.OpCDNRefresh, enums.OpCDNPreload,
		enums.OpCDNSSLGet, enums.OpCDNSSLSet,
		enums.OpCDNSecurityPolicyGet, enums.OpCDNSecurityPolicyCreate,
		enums.OpCDNSecurityPolicyUpdate, enums.OpCDNSecurityPolicyDelete:
		return enums.ResourceTypeCDN

	case enums.OpCertUpload, enums.OpCertUpdate, enums.OpCertGet,
		enums.OpCertDelete, enums.OpCertList, enums.OpCertApply:
		return enums.ResourceTypeCert

	default:
		return ""
	}
}

// ============================================================================
// Zone 操作构建器（对应 IZoneManager 接口）
// ============================================================================

func buildZoneCreate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneCreate, getVendorZoneCreateParams(qt.Vendor))}
}

func buildZoneGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneGet, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildZoneDelete(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneDelete, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildZoneGetNS(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneGetNS, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildZoneEnable(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneEnable, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildZoneDisable(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneDisable, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildZoneUpdate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpZoneUpdate, []ParamExtract{
		{From: "zone_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "status", To: "Status"},
		{From: "remark", To: "Remark"},
	})}
}

// getVendorZoneCreateParams 不同厂商的 Zone 创建参数
func getVendorZoneCreateParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeCloudflare:
		return []ParamExtract{
			{From: "domain", To: "Name"},
		}
	case enums.CloudVendorTypeAWS:
		return []ParamExtract{
			{From: "domain", To: "Name"},
			{From: "comment", To: "Comment"},
		}
	default:
		return []ParamExtract{
			{From: "domain", To: "Name"},
		}
	}
}

// ============================================================================
// DNS 操作构建器（对应 IDNSManager 接口）
// ============================================================================

func buildDNSList(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSList, []ParamExtract{
		{From: "zone_id", To: "ZoneID"},
		{From: "domain", To: "Name"},
		{From: "type", To: "Type"},
		{From: "page", To: "Page"},
		{From: "per_page", To: "PerPage"},
	})}
}

func buildDNSCreate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSCreate, getVendorDNSCreateParams(qt.Vendor))}
}

func buildDNSGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSGet, []ParamExtract{
		{From: "zone_id", To: "ZoneID"},
		{From: "domain", To: "Name"},
		{From: "record_id", To: "RecordID"},
	})}
}

func buildDNSUpdate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSUpdate, getVendorDNSUpdateParams(qt.Vendor))}
}

func buildDNSDelete(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSDelete, []ParamExtract{
		{From: "zone_id", To: "ZoneID"},
		{From: "domain", To: "Name"},
		{From: "record_id", To: "RecordID"},
	})}
}

func buildDNSImport(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSImport, []ParamExtract{
		{From: "zone_id", To: "ZoneID"},
		{From: "domain", To: "Name"},
		{From: "overwrite", To: "Overwrite"},
	})}
}

func buildDNSDeleteAll(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpDNSDeleteAll, []ParamExtract{
		{From: "zone_id", To: "ZoneID"},
		{From: "domain", To: "Name"},
	})}
}

// getVendorDNSCreateParams 不同厂商的 DNS 创建参数
func getVendorDNSCreateParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeCloudflare:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
			{From: "proxied", To: "Proxied"},
		}
	case enums.CloudVendorTypeAliyun:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
			{From: "line", To: "Line"},
		}
	default:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
		}
	}
}

// getVendorDNSUpdateParams 不同厂商的 DNS 更新参数
func getVendorDNSUpdateParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeCloudflare:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "record_id", To: "RecordID"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
			{From: "proxied", To: "Proxied"},
		}
	case enums.CloudVendorTypeAliyun:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "record_id", To: "RecordID"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
			{From: "line", To: "Line"},
		}
	default:
		return []ParamExtract{
			{From: "zone_id", To: "ZoneID"},
			{From: "domain", To: "Name"},
			{From: "record_id", To: "RecordID"},
			{From: "name", To: "Name"},
			{From: "type", To: "Type"},
			{From: "content", To: "Content"},
			{From: "ttl", To: "TTL"},
			{From: "priority", To: "Priority"},
		}
	}
}

// ============================================================================
// CDN 操作构建器（对应 ICDNManager 接口）
// ============================================================================

// --- 站点管理 ---

func buildCDNCreate(qt *resourcetask.Task) []DeployStep {
	// 不同厂商的 CDN 创建可能需要多步骤
	return buildCDNCreateSteps(qt)
}

// buildCDNCreateSteps 构建 CDN 创建步骤（支持多步骤场景）
// AWS 场景：先在 CDNfly 创建站点（HTTP 回源），获取 CNAME，再用 CNAME 创建 AWS CDN
// 其他厂商：单步骤创建
func buildCDNCreateSteps(qt *resourcetask.Task) []DeployStep {
	params := getVendorCDNCreateParams(qt.Vendor)

	switch qt.Vendor {
	case enums.CloudVendorTypeAWS:
		cdnflyStep := buildStep(qt, enums.OpCDNCreate, []ParamExtract{
			{From: "domain", To: "R_name"},
			{From: "id", To: "R_id"},
			{From: "origins", To: "origins"},
			{From: "cname", To: "cname"},
			{From: "remark", To: "remark"},
		})

		awsStep := buildStep(qt, enums.OpCDNCreate, []ParamExtract{
			{From: "domain", To: "R_name"},
			{From: "certificateID", To: "certificateID"},
			{From: "remark", To: "remark"},
		})
		awsStep.Vendor = enums.CloudVendorTypeAWS

		cfStep := buildStep(qt, enums.OpDNSCreate, []ParamExtract{
			{From: "domain", To: "R_name"},
			{From: "certificateID", To: "certificateID"},
			{From: "remark", To: "remark"},
			{From: "origin", To: "origin"},
		})
		return []DeployStep{cdnflyStep, awsStep, cfStep}

	default:
		return []DeployStep{buildStep(qt, enums.OpCDNCreate, params)}
	}
}

// findCDNflyAccount 查询用户可用的 CDNfly 账户 ID
func findCDNflyAccount(ctx context.Context, db *gorm.DB, userID string) string {
	var account model.CloudVendorAccount
	err := db.WithContext(ctx).Where("user_id = ? AND vendor_type = ? AND status = ?",
		userID, enums.CloudVendorTypeCdnfly, enums.AccountStatusEnabled).
		Order("created_at ASC").
		First(&account).Error
	if err != nil {
		log.GetLogger().ErrorF("[findCDNflyAccount] query failed for user %s: %v", userID, err)
		return ""
	}
	return account.ID.String()
}

func buildCDNGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNGet, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCDNUpdate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNUpdate, getVendorCDNUpdateParams(qt.Vendor))}
}

func buildCDNDelete(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNDelete, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCDNEnable(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNEnable, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCDNDisable(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNDisable, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

// --- 缓存管理 ---

func buildCDNRefresh(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNRefresh, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "urls", To: "URLs"},
	})}
}

func buildCDNPreload(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNPreload, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "urls", To: "URLs"},
	})}
}

// --- SSL/HTTPS 配置 ---

func buildCDNSSLGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSSLGet, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCDNSSLSet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSSLSet, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "enabled", To: "Enabled"},
	})}
}

// --- 安全策略 ---

func buildCDNSecurityPolicyGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSecurityPolicyGet, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCDNSecurityPolicyCreate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSecurityPolicyCreate, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "action", To: "Action"},
		{From: "field", To: "Field"},
		{From: "operator", To: "Operator"},
		{From: "value", To: "Value"},
	})}
}

func buildCDNSecurityPolicyUpdate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSecurityPolicyUpdate, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "rule_id", To: "RuleID"},
		{From: "action", To: "Action"},
		{From: "field", To: "Field"},
		{From: "operator", To: "Operator"},
		{From: "value", To: "Value"},
	})}
}

func buildCDNSecurityPolicyDelete(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCDNSecurityPolicyDelete, []ParamExtract{
		{From: "site_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "rule_id", To: "RuleID"},
	})}
}

// getVendorCDNCreateParams 不同厂商的 CDN 创建参数
func getVendorCDNCreateParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeCloudflare:
		return []ParamExtract{
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_port", To: "OriginPort"},
			{From: "certificate_id", To: "CertificateID"},
			{From: "remark", To: "Remark"},
		}
	case enums.CloudVendorTypeAliyun:
		return []ParamExtract{
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_type", To: "OriginType"},
			{From: "scope", To: "Scope"},
			{From: "certificate_id", To: "CertificateID"},
		}
	default:
		return []ParamExtract{
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_port", To: "OriginPort"},
			{From: "origin_type", To: "OriginType"},
			{From: "certificate_id", To: "CertificateID"},
			{From: "remark", To: "Remark"},
		}
	}
}

// getVendorCDNUpdateParams 不同厂商的 CDN 更新参数
func getVendorCDNUpdateParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeCloudflare:
		return []ParamExtract{
			{From: "site_id", To: "ID"},
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_port", To: "OriginPort"},
			{From: "certificate_id", To: "CertificateID"},
			{From: "status", To: "Status"},
			{From: "remark", To: "Remark"},
		}
	case enums.CloudVendorTypeAliyun:
		return []ParamExtract{
			{From: "site_id", To: "ID"},
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_type", To: "OriginType"},
			{From: "scope", To: "Scope"},
			{From: "certificate_id", To: "CertificateID"},
		}
	default:
		return []ParamExtract{
			{From: "site_id", To: "ID"},
			{From: "domain", To: "Name"},
			{From: "origin", To: "Origin"},
			{From: "origin_port", To: "OriginPort"},
			{From: "origin_type", To: "OriginType"},
			{From: "certificate_id", To: "CertificateID"},
			{From: "status", To: "Status"},
			{From: "remark", To: "Remark"},
		}
	}
}

// ============================================================================
// 证书操作构建器（对应 ICertManager 接口）
// ============================================================================

func buildCertUpload(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertUpload, getVendorCertUploadParams(qt.Vendor))}
}

func buildCertUpdate(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertUpdate, []ParamExtract{
		{From: "cert_id", To: "ID"},
		{From: "domain", To: "Name"},
		{From: "name", To: "Name"},
		{From: "certificate", To: "Certificate"},
		{From: "private_key", To: "PrivateKey"},
		{From: "comment", To: "Comment"},
	})}
}

func buildCertGet(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertGet, []ParamExtract{
		{From: "cert_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCertDelete(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertDelete, []ParamExtract{
		{From: "cert_id", To: "ID"},
		{From: "domain", To: "Name"},
	})}
}

func buildCertList(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertList, []ParamExtract{
		{From: "domain", To: "Name"},
	})}
}

func buildCertApply(qt *resourcetask.Task) []DeployStep {
	return []DeployStep{buildStep(qt, enums.OpCertApply, []ParamExtract{
		{From: "domain", To: "Name"},
	})}
}

// getVendorCertUploadParams 不同厂商的证书上传参数
func getVendorCertUploadParams(vendor enums.CloudVendorType) []ParamExtract {
	switch vendor {
	case enums.CloudVendorTypeAliyun:
		return []ParamExtract{
			{From: "name", To: "Name"},
			{From: "certificate", To: "Certificate"},
			{From: "private_key", To: "PrivateKey"},
			{From: "language", To: "Language"},
		}
	default:
		return []ParamExtract{
			{From: "name", To: "Name"},
			{From: "certificate", To: "Certificate"},
			{From: "private_key", To: "PrivateKey"},
			{From: "comment", To: "Comment"},
		}
	}
}

// ============================================================================
// 通用构建逻辑
// ============================================================================

// buildStep 通用步骤构建函数
// Resource 只填充 ID/Name（用于定位资源），其他参数序列化到 Step.Data
func buildStep(qt *resourcetask.Task, operation enums.Operation, params []ParamExtract) DeployStep {
	resource := Resource{}
	extraData := make(map[string]any)

	for _, p := range params {
		val := extractParam(qt.Params, p)
		if val == nil {
			continue
		}

		if isResourceField(p.To) {
			if s, ok := val.(string); ok {
				if p.To == "R_id" {
					resource.ID = s
				} else {
					resource.Name = s
				}
			}
		} else {
			extraData[p.To] = val
		}
	}

	step := DeployStep{
		Vendor:    qt.Vendor,
		AccountID: qt.AccountID,
		Operation: operation,
		Resource:  resource,
	}

	// 有额外参数时序列化到 Data
	if len(extraData) > 0 {
		data, err := json.Marshal(extraData)
		if err == nil {
			s := string(data)
			step.Data = &s
		}
	}

	return step
}

// extractParam 从 params 中提取参数值（直接返回原始值，不做类型转换）
func extractParam(params map[string]any, p ParamExtract) any {
	if params == nil {
		return nil
	}
	val, exists := params[p.From]
	if !exists {
		return nil
	}
	return val
}
