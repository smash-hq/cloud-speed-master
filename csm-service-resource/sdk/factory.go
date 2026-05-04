package sdk

import (
	"fmt"
	"sync"
)

// DriverFactory 驱动工厂函数类型
type DriverFactory func(config map[string]interface{}) (Driver, error)

var (
	drivers   = make(map[string]DriverFactory)
	factoryMu sync.RWMutex
)

// Register 注册云厂商驱动工厂函数
// name: 厂商名称，如 "cloudflare", "aliyun", "aws" 等
// factory: 驱动工厂函数，用于创建驱动实例
func Register(name string, factory DriverFactory) {
	factoryMu.Lock()
	defer factoryMu.Unlock()

	if factory == nil {
		panic("sdk: Register driver factory is nil")
	}
	if _, exists := drivers[name]; exists {
		panic(fmt.Sprintf("sdk: driver %s already registered", name))
	}
	drivers[name] = factory
}

// Get 根据厂商名称创建驱动实例
// ctx: 上下文
// name: 厂商名称，如 "cloudflare", "aliyun", "aws" 等
// config: 驱动配置参数
func Get(name string, config map[string]interface{}) (Driver, error) {
	factoryMu.RLock()
	defer factoryMu.RUnlock()

	factory, exists := drivers[name]
	if !exists {
		return nil, fmt.Errorf("sdk: unknown driver %q", name)
	}

	if factory == nil {
		return nil, fmt.Errorf("sdk: driver %q has nil factory", name)
	}

	return factory(config)
}

// ListDrivers 返回所有已注册的驱动名称列表
func ListDrivers() []string {
	factoryMu.RLock()
	defer factoryMu.RUnlock()

	names := make([]string, 0, len(drivers))
	for name := range drivers {
		names = append(names, name)
	}
	return names
}

// IsRegistered 检查指定名称的驱动是否已注册
func IsRegistered(name string) bool {
	factoryMu.RLock()
	defer factoryMu.RUnlock()
	_, exists := drivers[name]
	return exists
}
