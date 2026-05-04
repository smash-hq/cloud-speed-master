package csm_cfg

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiterConfig 限流器配置
type RateLimiterConfig struct {
	// RequestsPerSecond 每秒请求数
	RequestsPerSecond float64 `json:"requestsPerSecond"`

	// Burst 突发容量（允许的最大突发请求数）
	Burst int `json:"burst"`

	// Enabled 是否启用限流
	Enabled bool `json:"enabled"`
}

// DefaultRateLimiterConfig 默认限流配置
var DefaultRateLimiterConfig = RateLimiterConfig{
	RequestsPerSecond: 10, // 每秒 10 个请求
	Burst:             20, // 允许 20 个突发请求
	Enabled:           true,
}

// RateLimiter 请求限流器
type RateLimiter struct {
	config  RateLimiterConfig
	limiter *rate.Limiter
	mu      sync.RWMutex
}

// NewRateLimiter 创建新的限流器
func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	if !config.Enabled {
		return &RateLimiter{
			config: config,
		}
	}

	return &RateLimiter{
		config:  config,
		limiter: rate.NewLimiter(rate.Limit(config.RequestsPerSecond), config.Burst),
	}
}

// Wait 等待直到可以发送请求
func (r *RateLimiter) Wait(ctx context.Context) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.config.Enabled || r.limiter == nil {
		return nil
	}

	return r.limiter.Wait(ctx)
}

// Allow 检查是否可以立即发送请求
func (r *RateLimiter) Allow() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.config.Enabled || r.limiter == nil {
		return true
	}

	return r.limiter.Allow()
}

// AllowN 检查是否可以立即发送 n 个请求
func (r *RateLimiter) AllowN(n int) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.config.Enabled || r.limiter == nil {
		return true
	}

	now := time.Now()
	return r.limiter.AllowN(now, n)
}

// Reserve 预留请求配额
func (r *RateLimiter) Reserve() *rate.Reservation {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.config.Enabled || r.limiter == nil {
		return &rate.Reservation{}
	}

	return r.limiter.Reserve()
}

// UpdateConfig 动态更新配置
func (r *RateLimiter) UpdateConfig(config RateLimiterConfig) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.config = config

	if config.Enabled {
		r.limiter = rate.NewLimiter(rate.Limit(config.RequestsPerSecond), config.Burst)
	} else {
		r.limiter = nil
	}
}

// GetConfig 获取当前配置
func (r *RateLimiter) GetConfig() RateLimiterConfig {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.config
}

// Reset 重置限流器
func (r *RateLimiter) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.config.Enabled {
		r.limiter = rate.NewLimiter(rate.Limit(r.config.RequestsPerSecond), r.config.Burst)
	}
}

// httpClientConfigManager HTTP 客户端配置管理器
type httpClientConfigManager struct {
	defaultConfig RateLimiterConfig
	vendorConfigs map[string]RateLimiterConfig
}

var defaultHTTPClientManager *httpClientConfigManager

// initHTTPClientConfig 初始化 HTTP 客户端配置（从全局配置转换）
func initHTTPClientConfig() {
	if Conf == nil || Conf.HTTPClient == nil {
		// 使用默认配置
		defaultHTTPClientManager = &httpClientConfigManager{
			defaultConfig: DefaultRateLimiterConfig,
			vendorConfigs: make(map[string]RateLimiterConfig),
		}
		return
	}

	defaultHTTPClientManager = &httpClientConfigManager{
		defaultConfig: convertRateLimitConfig(Conf.HTTPClient.Default),
		vendorConfigs: make(map[string]RateLimiterConfig),
	}

	// 转换各厂商配置
	for vendorName, cfg := range Conf.HTTPClient.Vendors {
		defaultHTTPClientManager.vendorConfigs[vendorName] = convertRateLimitConfig(cfg)
	}
}

// convertRateLimitConfig 将配置文件的 RateLimitConfig 转换为 sdkhttp.RateLimiterConfig
func convertRateLimitConfig(cfg RateLimitConfig) RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerSecond: cfg.RequestsPerSecond,
		Burst:             cfg.Burst,
		Enabled:           cfg.Enabled,
	}
}

// GetHTTPRateLimitConfig 获取指定厂商的限流配置
// 如果厂商配置不存在，返回默认配置
func GetHTTPRateLimitConfig(vendorName string) RateLimiterConfig {
	if defaultHTTPClientManager == nil {
		return DefaultRateLimiterConfig
	}

	if cfg, exists := defaultHTTPClientManager.vendorConfigs[vendorName]; exists {
		return cfg
	}

	return defaultHTTPClientManager.defaultConfig
}

// GetDefaultHTTPRateLimitConfig 获取默认限流配置
func GetDefaultHTTPRateLimitConfig() RateLimiterConfig {
	if defaultHTTPClientManager == nil {
		return DefaultRateLimiterConfig
	}
	return defaultHTTPClientManager.defaultConfig
}

// SetHTTPRateLimitConfig 设置指定厂商的限流配置（运行时动态调整）
func SetHTTPRateLimitConfig(vendorName string, config RateLimiterConfig) {
	if defaultHTTPClientManager == nil {
		defaultHTTPClientManager = &httpClientConfigManager{
			defaultConfig: DefaultRateLimiterConfig,
			vendorConfigs: make(map[string]RateLimiterConfig),
		}
	}
	defaultHTTPClientManager.vendorConfigs[vendorName] = config
}
