package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sync"

	"csm-common/enums"
	"csm-common/global"
	"csm-common/log"

	"github.com/cloud-speed/csm-service-resource/internal/model"
	"go.uber.org/zap"
)

// VendorSDKManager 云厂商 SDK 管理器
// 负责管理所有云厂商账号的驱动实例（连接池）
type VendorSDKManager struct {
	drivers map[int64]Driver // cacheKey -> Driver instance
	mu      sync.RWMutex
}

var defaultManager *VendorSDKManager

// InitSDKManager 初始化 SDK 管理器
func InitSDKManager() {
	defaultManager = &VendorSDKManager{
		drivers: make(map[int64]Driver),
	}
	log.GetLogger().Info("SDK manager initialized")
}

// GetManager 获取全局管理器实例
func GetManager() *VendorSDKManager {
	if defaultManager == nil {
		InitSDKManager()
	}
	return defaultManager
}

// CloseSDKManager 关闭 SDK 管理器，清理所有缓存的驱动实例
func CloseSDKManager() {
	if defaultManager != nil {
		defaultManager.ClearAllDrivers()
		log.GetLogger().Info("SDK manager closed")
	}
}

// GetDriver 获取指定账号的 SDK 驱动实例
// accountID: 云厂商账号 ID（UUID 格式）
// resourceType: 需要的资源类型（CDN, Storage, DNS 等）
func (m *VendorSDKManager) GetDriver(ctx context.Context, accountID string, resourceType enums.ResourceType) (Driver, error) {
	cacheKey := m.getCacheKey(accountID, resourceType)

	m.mu.RLock()
	driver, exists := m.drivers[cacheKey]
	m.mu.RUnlock()

	if exists {
		return driver, nil
	}

	// 从数据库获取账号信息（使用 UUID）
	var account model.CloudVendorAccount
	if err := global.CSMDB.Where("id = ?", accountID).First(&account).Error; err != nil {
		return nil, fmt.Errorf("failed to get account %s: %w", accountID, err)
	}

	// 检查账号状态
	if account.Status != enums.AccountStatusEnabled {
		return nil, fmt.Errorf("account %s is disabled", accountID)
	}

	// 构建 SDK 配置
	config := m.buildSDKConfig(&account)

	// 创建驱动实例
	driverName := string(account.VendorType)
	driver, err := Get(driverName, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create driver %s: %w", driverName, err)
	}

	// 验证驱动是否支持请求的资源类型
	if !m.supportsResourceType(driver, resourceType) {
		return nil, fmt.Errorf("driver %s does not support resource type %s", driverName, string(resourceType))
	}

	// 缓存驱动实例
	m.mu.Lock()
	defer m.mu.Unlock()

	// 双重检查防止并发覆盖
	if cached, ok := m.drivers[cacheKey]; ok {
		// 如果已存在，关闭新创建的 driver 避免资源泄漏
		if closer, ok := driver.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
		return cached, nil
	}
	m.drivers[cacheKey] = driver

	log.GetLogger().Info("SDK driver created",
		zap.String("account_id", accountID),
		zap.String("vendor", driverName),
		zap.String("resource_type", string(resourceType)))

	return driver, nil
}

// CreateDriverFromAccount 直接从 CloudVendorAccount 对象创建驱动实例（不查询数据库，不缓存）
// 用于验证刚录入的凭证等场景
func (m *VendorSDKManager) CreateDriverFromAccount(account *model.CloudVendorAccount, resourceType enums.ResourceType) (Driver, error) {
	// 构建 SDK 配置
	config := m.buildSDKConfig(account)

	// 创建驱动实例
	driverName := string(account.VendorType)
	driver, err := Get(driverName, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create driver %s: %w", driverName, err)
	}

	// 验证驱动是否支持请求的资源类型
	if !m.supportsResourceType(driver, resourceType) {
		return nil, fmt.Errorf("driver %s does not support resource type %s", driverName, string(resourceType))
	}

	log.GetLogger().Debug("SDK driver created from account object",
		zap.String("account_id", account.ID.String()),
		zap.String("vendor", driverName),
		zap.String("resource_type", string(resourceType)))

	return driver, nil
}

// supportsResourceType 检查驱动是否支持指定的资源类型
func (m *VendorSDKManager) supportsResourceType(driver Driver, resourceType enums.ResourceType) bool {
	for _, t := range driver.Types() {
		if t == resourceType {
			return true
		}
	}
	return false
}

// ClearDriver 清除缓存的驱动实例（用于账号信息更新后）
func (m *VendorSDKManager) ClearDriver(accountID string, resourceType enums.ResourceType) {
	cacheKey := m.getCacheKey(accountID, resourceType)
	m.mu.Lock()
	delete(m.drivers, cacheKey)
	m.mu.Unlock()
	log.GetLogger().Debug("SDK driver cleared",
		zap.String("account_id", accountID),
		zap.String("resource_type", string(resourceType)))
}

// ClearAllDrivers 清除所有缓存的驱动实例
func (m *VendorSDKManager) ClearAllDrivers() {
	m.mu.Lock()
	m.drivers = make(map[int64]Driver)
	m.mu.Unlock()
	log.GetLogger().Info("All SDK drivers cleared")
}

// getCacheKey 生成缓存键
// 使用 accountID 和 resourceType 组合生成唯一键，避免不同资源类型的驱动实例冲突
func (m *VendorSDKManager) getCacheKey(accountID string, resourceType enums.ResourceType) int64 {
	// 使用 FNV-1a 哈希算法组合 accountID 和 resourceType
	h := fnv.New64a()
	h.Write([]byte(fmt.Sprintf("%s:%s", accountID, resourceType)))
	return int64(h.Sum64())
}

// buildSDKConfig 根据账号信息构建 SDK 配置
func (m *VendorSDKManager) buildSDKConfig(account *model.CloudVendorAccount) map[string]interface{} {
	//config := make(map[string]interface{}, 6)

	// 反序列化认证信息 JSON
	credentials := m.parseCredentials(account.Credentials)
	//
	//switch strings.ToLower(string(account.Vendor)) {
	//case strings.ToLower(string(enums.CloudVendorTypeCloudflare)):
	//	if apiKey, ok := credentials["apiKey"].(string); ok {
	//		config["apiKey"] = apiKey
	//	}
	//	config["email"] = account.AccountEmail
	//	config["accountId"] = account.AccountVendorID
	//
	//case strings.ToLower(string(enums.CloudVendorTypeAWS)):
	//	if accessKeyID, ok := credentials["accessKeyId"].(string); ok {
	//		config["accessKeyId"] = accessKeyID
	//	}
	//	if secretAccessKey, ok := credentials["secretAccessKey"].(string); ok {
	//		config["secretAccessKey"] = secretAccessKey
	//	}
	//	config["region"] = account.Region
	//
	//case strings.ToLower(string(enums.CloudVendorTypeAliyun)):
	//	if accessKeyID, ok := credentials["accessKeyId"].(string); ok {
	//		config["accessKeyId"] = accessKeyID
	//	}
	//	if accessKeySecret, ok := credentials["accessKeySecret"].(string); ok {
	//		config["accessKeySecret"] = accessKeySecret
	//	}
	//
	//case strings.ToLower(string(enums.CloudVendorTypeTencent)):
	//	if secretID, ok := credentials["secretId"].(string); ok {
	//		config["secretId"] = secretID
	//	}
	//	if secretKey, ok := credentials["secretKey"].(string); ok {
	//		config["secretKey"] = secretKey
	//	}
	//
	//case strings.ToLower(string(enums.CloudVendorTypeGCP)):
	//	if credentialsJSON, ok := credentials["credentialsJSON"].(string); ok {
	//		config["credentialsJSON"] = credentialsJSON
	//	}
	//	config["projectID"] = account.AccountVendorID
	//
	//case strings.ToLower(string(enums.CloudVendorTypeCdnfly)):
	//	resources := m.parseResources(account.Resources)
	//	config["endpoint"] = resources["endpoint"]
	//	if apiKey, ok := credentials["apiKey"].(string); ok {
	//		config["apiKey"] = apiKey
	//	}
	//	if apiSecret, ok := credentials["apiSecret"].(string); ok {
	//		config["apiSecret"] = apiSecret
	//	}
	//	if pkgID, ok := resources["packageId"].(string); ok {
	//		config["packageId"] = pkgID
	//	}
	//
	//case strings.ToLower(string(enums.CloudVendorTypeCdnetworks)):
	//	config["accessKey"] = account.AccountVendorID
	//	config["secretKey"] = account.
	//	config["contractId"] = account.AccountVendorID
	//	config["itemId"] = account.AccountVendorID
	//}

	return credentials
}

// parseCredentials 从 Credentials JSON 字符串中解析认证信息
func (m *VendorSDKManager) parseCredentials(credentials string) map[string]interface{} {
	result := make(map[string]interface{})
	if credentials == "" {
		return result
	}

	var credMap map[string]interface{}
	if err := json.Unmarshal([]byte(credentials), &credMap); err != nil {
		log.GetLogger().Warn("failed to parse credentials JSON", zap.String("credentials", credentials))
		return result
	}

	return credMap
}

// resourceConfig 用于解析账号资源的结构
type resourceConfig struct {
	Endpoint  string `json:"endpoint,omitempty"`
	PackageID string `json:"packageId,omitempty"`
}

// parseResources 从 Resources JSON 字符串中解析配置
func (m *VendorSDKManager) parseResources(resources string) map[string]interface{} {
	result := make(map[string]interface{})
	if resources == "" {
		return result
	}

	var cfg resourceConfig
	if err := json.Unmarshal([]byte(resources), &cfg); err != nil {
		log.GetLogger().Warn("failed to parse resources JSON", zap.String("resources", resources))
		return result
	}

	if cfg.Endpoint != "" {
		result["endpoint"] = cfg.Endpoint
	}
	if cfg.PackageID != "" {
		result["packageId"] = cfg.PackageID
	}

	return result
}
