package auth

import (
	"csm-common/csm_cfg"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

// Token 相关错误定义
var (
	ErrInvalidToken         = errors.New("invalid token")
	ErrInvalidSigningMethod = errors.New("unexpected signing method")
	ErrInvalidClaims        = errors.New("invalid claims type")
	ErrTokenExpired         = errors.New("token has expired")
	ErrTokenNotYetValid     = errors.New("token is not yet valid")
	ErrSecretNotSet         = errors.New("JWT secret is not set")
)

// Config JWT 配置
type Config struct {
	Secret      string        // JWT 密钥（必需）
	Issuer      string        // 签发人
	Audience    string        // 受众
	ExpiredTime time.Duration // 默认过期时间
}

// defaultConfig 默认配置
var defaultConfig = Config{
	Issuer:      "CloudSpeedMaster",
	Audience:    "CDNexus",
	ExpiredTime: 7 * 24 * time.Hour, // 7 天
}

// globalConfig 全局配置（通过 Init 初始化）
var globalConfig *Config

// Init 初始化 JWT 配置
// 如果 secret 为空，将尝试从环境变量 CSM_JWT_SECRET 读取
// 如果环境变量也不存在，将生成一个随机密钥（仅开发环境使用）
func Init(cfg *Config) error {
	if cfg == nil {
		cfg = &Config{}
	}

	// 使用提供的密钥，或从环境变量读取
	secret := cfg.Secret
	if secret == "" {
		secret = os.Getenv("CSM_JWT_SECRET")
	}

	// 如果都没有，生成临时密钥（仅用于开发）
	if secret == "" {
		secret = uuid.New().String()
		fmt.Printf("[WARN] JWT secret not configured, using random secret: %s\n", secret)
		fmt.Println("[WARN] Please set CSM_JWT_SECRET environment variable in production")
	}

	globalConfig = &Config{
		Secret:      secret,
		Issuer:      valueOrDefault(cfg.Issuer, defaultConfig.Issuer),
		Audience:    valueOrDefault(cfg.Audience, defaultConfig.Audience),
		ExpiredTime: durationOrDefault(cfg.ExpiredTime, defaultConfig.ExpiredTime),
	}

	return nil
}

// ensureConfig 确保配置已初始化
func ensureConfig() (*Config, error) {
	if globalConfig == nil {
		if err := Init(nil); err != nil {
			return nil, err
		}
	}
	if globalConfig.Secret == "" {
		return nil, ErrSecretNotSet
	}
	return globalConfig, nil
}

// valueOrDefault 返回第一个非空字符串，否则返回默认值
func valueOrDefault(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return defaultConfig.Issuer
}

// durationOrDefault 返回第一个非零时长，否则返回默认值
func durationOrDefault(values ...time.Duration) time.Duration {
	for _, v := range values {
		if v > 0 {
			return v
		}
	}
	return defaultConfig.ExpiredTime
}

// Claims JWT Claims 结构
type Claims struct {
	BaseClaims
	jwt.RegisteredClaims
}

// BaseClaims 基础声明信息
type BaseClaims struct {
	UserID       string `json:"user_id"`
	Status       string `json:"status"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	UserType     string `json:"user_type"`
	LoginStatus  string `json:"login_status"`
	IsAdminLogin bool   `json:"is_admin_login"`
}

// GenerateToken 生成 JWT token（使用默认过期时间）
func GenerateToken(bc BaseClaims) (string, error) {
	return GenerateTokenWithExpiry(bc, 0)
}

// GenerateTokenWithExpiry 生成 JWT token（自定义过期时间）
// expiryDuration: 过期时间，0 表示使用默认配置
func GenerateTokenWithExpiry(bc BaseClaims, expiryDuration time.Duration) (string, error) {
	cfg, err := ensureConfig()
	if err != nil {
		return "", err
	}

	expiry := expiryDuration
	if expiry <= 0 {
		expiry = cfg.ExpiredTime
	}

	now := time.Now()
	claims := Claims{
		BaseClaims: bc,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(),                           // JTI：唯一 token 标识
			Audience:  jwt.ClaimStrings{cfg.Audience},                // 受众
			NotBefore: jwt.NewNumericDate(now.Add(-1 * time.Minute)), // 签名生效时间（提前 1 分钟，避免时钟漂移）
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),           // 过期时间
			IssuedAt:  jwt.NewNumericDate(now),                       // 签发时间
			Issuer:    cfg.Issuer,                                    // 签名的发行者
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.Secret))
}

// ParseToken 解析并验证 JWT token
func ParseToken(tokenString string) (*Claims, error) {
	cfg, err := ensureConfig()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: %T", ErrInvalidSigningMethod, t.Method)
		}
		return []byte(cfg.Secret), nil
	})

	if err != nil {
		// 错误分类
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		if errors.Is(err, jwt.ErrTokenNotValidYet) {
			return nil, ErrTokenNotYetValid
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidClaims
	}

	return claims, nil
}

// RefreshToken 刷新 token（生成新的 token，保留原有 claims 信息）
func RefreshToken(tokenString string) (string, error) {
	claims, err := ParseToken(tokenString)
	if err != nil {
		// 如果是因为过期，仍然允许刷新
		if !errors.Is(err, ErrTokenExpired) {
			return "", err
		}
	}

	// 生成新 token，保留原有用户信息
	return GenerateToken(claims.BaseClaims)
}

// GetTokenJTI 获取 token 的 JTI（用于黑名单管理）
func GetTokenJTI(tokenString string) (string, error) {
	claims, err := ParseToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.ID, nil
}

// IsTokenValid 验证 token 是否有效（不返回 claims，仅验证）
func IsTokenValid(tokenString string) bool {
	_, err := ParseToken(tokenString)
	return err == nil
}

// GetRemainingValidity 获取 token 剩余有效时间
func GetRemainingValidity(tokenString string) (time.Duration, error) {
	claims, err := ParseToken(tokenString)
	if err != nil {
		return 0, err
	}

	if claims.ExpiresAt == nil {
		return 0, errors.New("no expiration time in token")
	}

	remaining := time.Until(claims.ExpiresAt.Time)
	if remaining < 0 {
		return 0, ErrTokenExpired
	}

	return remaining, nil
}

// MustGetConfig 获取当前配置（如果未初始化则 panic）
func MustGetConfig() *Config {
	cfg, err := ensureConfig()
	if err != nil {
		panic(fmt.Sprintf("JWT config not initialized: %v", err))
	}
	return cfg
}

// InitFromGlobalConfig 从全局配置文件初始化 JWT 配置
// 优先使用全局配置中的 JWT 配置，如果没有则回退到环境变量或默认值
func InitFromGlobalConfig() error {
	globalCfg := csm_cfg.GetConfig()

	// 如果全局配置存在且包含 JWT 配置，优先使用
	if globalCfg != nil && globalCfg.JWT != nil {
		expiredTime := time.Duration(globalCfg.JWT.ExpiresAt) * time.Second
		if expiredTime <= 0 {
			expiredTime = defaultConfig.ExpiredTime
		}

		return Init(&Config{
			Secret:      globalCfg.JWT.SigningKey,
			Issuer:      globalCfg.JWT.Issuer,
			Audience:    globalCfg.JWT.Audience,
			ExpiredTime: expiredTime,
		})
	}

	// 否则尝试从 Console 配置中读取（兼容旧配置）
	if globalCfg != nil && globalCfg.Console != nil && globalCfg.Console.JWT != nil {
		expiredTime := time.Duration(globalCfg.Console.JWT.ExpiresAt) * time.Second
		if expiredTime <= 0 {
			expiredTime = defaultConfig.ExpiredTime
		}

		return Init(&Config{
			Secret:      globalCfg.Console.JWT.SigningKey,
			Issuer:      globalCfg.Console.JWT.Issuer,
			Audience:    globalCfg.Console.JWT.Audience,
			ExpiredTime: expiredTime,
		})
	}

	// 最后回退到默认初始化（环境变量或随机密钥）
	return Init(nil)
}
