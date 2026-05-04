// Package internal provides HTTP client utilities for cloud vendor SDKs.
package http

import (
	"csm-common/csm_cfg"
)

// 导出 csm_cfg 中的限流器和配置类型
type (
	// RateLimiterConfig 限流器配置
	RateLimiterConfig = csm_cfg.RateLimiterConfig

	// RateLimiter 请求限流器
	RateLimiter = csm_cfg.RateLimiter
)

// 导出构造函数
var (
	// NewRateLimiter 创建新的限流器
	NewRateLimiter = csm_cfg.NewRateLimiter
)

// 预定义的厂商限流配置
var (
	// CloudflareRateLimit Cloudflare API 限流配置（每秒 1 个请求）
	CloudflareRateLimit = RateLimiterConfig{
		RequestsPerSecond: 1,
		Burst:             5,
		Enabled:           true,
	}

	// AWSRateLimit AWS API 限流配置（每秒 2 个请求）
	AWSRateLimit = RateLimiterConfig{
		RequestsPerSecond: 2,
		Burst:             10,
		Enabled:           true,
	}

	// AliyunRateLimit 阿里云 API 限流配置（每秒 10 个请求）
	AliyunRateLimit = RateLimiterConfig{
		RequestsPerSecond: 10,
		Burst:             20,
		Enabled:           true,
	}

	// CDNflyRateLimit CDNfly API 限流配置（每秒 5 个请求）
	CDNflyRateLimit = RateLimiterConfig{
		RequestsPerSecond: 5,
		Burst:             15,
		Enabled:           true,
	}

	// CDNetworksRateLimit CDNetworks API 限流配置（每秒 5 个请求）
	CDNetworksRateLimit = RateLimiterConfig{
		RequestsPerSecond: 5,
		Burst:             15,
		Enabled:           true,
	}

	// DNSLARateLimit DNSLA API 限流配置（每秒 10 个请求）
	DNSLARateLimit = RateLimiterConfig{
		RequestsPerSecond: 10,
		Burst:             20,
		Enabled:           true,
	}
)
