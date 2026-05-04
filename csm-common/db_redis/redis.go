package db_redis

import (
	"context"
	"csm-common/csm_cfg"
	"csm-common/global"
	"csm-common/log"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	defaultDialTimeout  = 5 * time.Second
	defaultReadTimeout  = 3 * time.Second
	defaultWriteTimeout = 3 * time.Second
	defaultPoolSize     = 10
	defaultMinIdleConns = 5
	defaultCloseTimeout = 5 * time.Second
)

// Init 初始化 Redis 连接
// 每个微服务根据自己的配置文件初始化自己的 Redis DB
// 如果配置中没有 Redis 配置或连接失败，将返回错误
func Init() error {
	cfg := csm_cfg.GetConfig()
	if cfg == nil {
		return fmt.Errorf("failed to load config")
	}

	if cfg.Redis == nil {
		log.GetLogger().Warn("Redis configuration not found, skipping Redis initialization")
		return nil
	}

	client, err := createRedisClient(cfg.Redis)
	if err != nil {
		return fmt.Errorf("create redis client failed: %w", err)
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), defaultDialTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return fmt.Errorf("redis ping failed: %w", err)
	}

	log.GetLogger().Info("Redis connected successfully",
		zap.String("addr", buildRedisAddr(cfg.Redis)),
		zap.Int("db", cfg.Redis.DB),
		zap.Int("pool_size", cfg.Redis.PoolSize))

	global.CSMRedis = client
	return nil
}

// createRedisClient 创建并验证 Redis 客户端
func createRedisClient(cfg *csm_cfg.RedisCfg) (*redis.Client, error) {
	if err := validateRedisConfig(cfg); err != nil {
		return nil, fmt.Errorf("invalid redis config: %w", err)
	}

	dialTimeout := time.Duration(cfg.DialTimeout) * time.Second
	if dialTimeout <= 0 {
		dialTimeout = defaultDialTimeout
	}

	readTimeout := time.Duration(cfg.ReadTimeout) * time.Second
	if readTimeout <= 0 {
		readTimeout = defaultReadTimeout
	}

	writeTimeout := time.Duration(cfg.WriteTimeout) * time.Second
	if writeTimeout <= 0 {
		writeTimeout = defaultWriteTimeout
	}

	poolSize := cfg.PoolSize
	if poolSize <= 0 {
		poolSize = defaultPoolSize
	}

	minIdleConns := cfg.MinIdle
	if minIdleConns <= 0 {
		minIdleConns = defaultMinIdleConns
	}

	client := redis.NewClient(&redis.Options{
		Addr:         buildRedisAddr(cfg),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     poolSize,
		MinIdleConns: minIdleConns,
		DialTimeout:  dialTimeout,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	})

	return client, nil
}

// GetRedis 获取 Redis 客户端
// 注意：调用方需要确保 Redis 已经初始化
func GetRedis() *redis.Client {
	if global.CSMRedis == nil {
		log.GetLogger().Warn("Redis client is not initialized")
		// 初始化
		if err := Init(); err != nil {
			log.GetLogger().Error("failed to initialize Redis", zap.Error(err))
			return nil
		}
		return global.CSMRedis
	}
	return global.CSMRedis
}

// CloseRedis 关闭 Redis 连接（带超时控制）
func CloseRedis() error {
	log.GetLogger().Info("closing Redis connection")

	if global.CSMRedis == nil {
		log.GetLogger().Warn("Redis client is nil, nothing to close")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultCloseTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- global.CSMRedis.Close()
	}()

	select {
	case err := <-done:
		if err != nil {
			log.GetLogger().Error("failed to close Redis connection", zap.Error(err))
			return fmt.Errorf("close redis failed: %w", err)
		}
		log.GetLogger().Info("Redis connection closed successfully")
		return nil
	case <-ctx.Done():
		log.GetLogger().Error("timeout closing Redis connection")
		return fmt.Errorf("close timeout after %v", defaultCloseTimeout)
	}
}

// HealthCheck Redis 健康检查
func HealthCheck(ctx context.Context) error {
	client := GetRedis()
	if client == nil {
		return fmt.Errorf("redis client not initialized")
	}

	if err := client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	return nil
}

// validateRedisConfig 验证 Redis 配置
func validateRedisConfig(cfg *csm_cfg.RedisCfg) error {
	if cfg == nil {
		return fmt.Errorf("redis config is nil")
	}

	if cfg.Host == "" {
		return fmt.Errorf("redis host cannot be empty")
	}

	if cfg.Port == "" {
		return fmt.Errorf("redis port cannot be empty")
	}

	if cfg.DB < 0 || cfg.DB > 15 {
		return fmt.Errorf("redis DB must be between 0 and 15, got: %d", cfg.DB)
	}

	return nil
}

// buildRedisAddr 构建 Redis 地址字符串
func buildRedisAddr(cfg *csm_cfg.RedisCfg) string {
	return fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
}
