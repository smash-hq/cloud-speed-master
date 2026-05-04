package csm_cfg

import "time"

// Config 全局配置信息
type Config struct {
	Service    *ServiceCfg       `json:"service" yaml:"service"`
	Logger     *LoggerCfg        `json:"log" yaml:"log"`
	Db         *DB               `json:"db" yaml:"db"`
	Redis      *RedisCfg         `json:"redis" yaml:"redis"`
	Gmail      *GmailCfg         `json:"gmail" yaml:"gmail"`
	Firebase   *FirebaseCfg      `json:"firebase" yaml:"firebase"`
	App        *AppCfg           `json:"app" yaml:"app"`
	OSS        *OSS              `json:"oss" yaml:"oss"`
	HTTPClient *HTTPClientConfig `json:"httpClient" yaml:"http_client"`
	Console    *ConsoleConfig    `json:"console" yaml:"console"`
	JWT        *JWTConfig        `json:"jwt" yaml:"jwt"` // JWT 配置（所有服务共用）
	Turnstile  Turnstile         `json:"turnstile"  yaml:"turnstile"`
}

type Turnstile struct {
	VerifyUrl string `yaml:"verify_url" mapstructure:"verify_url"`
	Secret    string `yaml:"secret" mapstructure:"secret"`
}

// ConsoleConfig Gateway Console 服务配置
type ConsoleConfig struct {
	HTTPPort        string             `yaml:"http_port" mapstructure:"http_port"`               // HTTP 服务端口
	HTTPPath        string             `yaml:"http_path" mapstructure:"http_path"`               // HTTP 服务路径
	GRPCTimeout     time.Duration      `yaml:"grpc_timeout" mapstructure:"grpc_timeout"`         // gRPC 连接超时时间
	LogLevel        string             `yaml:"log_level" mapstructure:"log_level"`               // 日志级别
	UserService     GRPCClientConfig   `yaml:"user_service" mapstructure:"user_service"`         // 用户服务配置
	NotifyService   GRPCClientConfig   `yaml:"notify_service" mapstructure:"notify_service"`     // 通知服务配置
	BillingService  GRPCClientConfig   `yaml:"billing_service" mapstructure:"billing_service"`   // 计费服务配置
	ResourceService GRPCClientConfig   `yaml:"resource_service" mapstructure:"resource_service"` // 资源服务配置
	JWT             *JWTConfig         `yaml:"jwt" mapstructure:"jwt"`                           // JWT 配置
	CORS            *CORSConfig        `yaml:"cors" mapstructure:"cors"`                         // CORS 跨域配置
	HealthCheck     *HealthCheckConfig `yaml:"health_check" mapstructure:"health_check"`         // 健康检查配置
	Swagger         *SwaggerConfig     `yaml:"swagger" mapstructure:"swagger"`                   // Swagger 配置
}

// JWTConfig JWT 配置
type JWTConfig struct {
	SigningKey       string `yaml:"signing_key" mapstructure:"signing_key"`               // JWT 签名密钥
	ExpiresAt        int64  `yaml:"expires_at" mapstructure:"expires_at"`                 // 访问令牌过期时间（秒）
	RefreshExpiresAt int64  `yaml:"refresh_expires_at" mapstructure:"refresh_expires_at"` // 刷新令牌过期时间（秒）
	Issuer           string `yaml:"issuer" mapstructure:"issuer"`                         // 签发者
	Audience         string `yaml:"audience" mapstructure:"audience"`                     // 受众
}

// CORSConfig CORS 跨域配置
type CORSConfig struct {
	AllowOrigins     []string `yaml:"allow_origins" mapstructure:"allow_origins"`         // 允许的源
	AllowMethods     []string `yaml:"allow_methods" mapstructure:"allow_methods"`         // 允许的方法
	AllowHeaders     []string `yaml:"allow_headers" mapstructure:"allow_headers"`         // 允许的请求头
	ExposeHeaders    []string `yaml:"expose_headers" mapstructure:"expose_headers"`       // 暴露的响应头
	AllowCredentials bool     `yaml:"allow_credentials" mapstructure:"allow_credentials"` // 是否允许携带凭证
	MaxAge           int      `yaml:"max_age" mapstructure:"max_age"`                     // 预检请求缓存时间（秒）
}

// HealthCheckConfig 健康检查配置
type HealthCheckConfig struct {
	Enabled      bool          `yaml:"enabled" mapstructure:"enabled"`             // 是否启用健康检查
	Interval     time.Duration `yaml:"interval" mapstructure:"interval"`           // 检查间隔
	Timeout      time.Duration `yaml:"timeout" mapstructure:"timeout"`             // 检查超时
	Path         string        `yaml:"path" mapstructure:"path"`                   // 健康检查路径
	ServicesPath string        `yaml:"services_path" mapstructure:"services_path"` // 服务状态检查路径
}

// SwaggerConfig Swagger 配置
type SwaggerConfig struct {
	Enabled bool   `yaml:"enabled" mapstructure:"enabled"`   // 是否启用 Swagger UI
	Path    string `yaml:"path" mapstructure:"path"`         // Swagger UI 路径
	DocPath string `yaml:"doc_path" mapstructure:"doc_path"` // Swagger 文档路径
}

// GRPCClientConfig gRPC 客户端配置
type GRPCClientConfig struct {
	Target     string        `yaml:"target" mapstructure:"target"`           // 服务目标地址，格式：dns:///service-name:port
	Timeout    time.Duration `yaml:"timeout" mapstructure:"timeout"`         // RPC 超时时间
	MaxRetries int           `yaml:"max_retries" mapstructure:"max_retries"` // 最大重试次数
}

// HTTPClientConfig HTTP 客户端配置
type HTTPClientConfig struct {
	Default RateLimitConfig            `json:"default" yaml:"default" mapstructure:"default"`
	Vendors map[string]RateLimitConfig `json:"vendors" yaml:"vendors" mapstructure:"vendors"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RequestsPerSecond float64 `json:"requestsPerSecond" yaml:"requests_per_second" mapstructure:"requests_per_second"`
	Burst             int     `json:"burst" yaml:"burst" mapstructure:"burst"`
	Enabled           bool    `json:"enabled" yaml:"enabled" mapstructure:"enabled"`
}

// AppCfg 应用配置
type AppCfg struct {
	EncryptKey string `json:"encryptKey" yaml:"encrypt_key" mapstructure:"encrypt_key"`
}

// GmailCfg Gmail 配置
type GmailCfg struct {
	Username   string `json:"username" yaml:"username" mapstructure:"username"`
	Password   string `json:"password" yaml:"password" mapstructure:"password"`
	SMTPServer string `json:"smtpServer" yaml:"smtp_server" mapstructure:"smtp_server"`
	SMTPPort   int    `json:"smtpPort" yaml:"smtp_port" mapstructure:"smtp_port"`
}

// FirebaseCfg Firebase 配置
type FirebaseCfg struct {
	ServiceAccountFile string `json:"serviceAccountFile" yaml:"service_account_file" mapstructure:"service_account_file"`
	ProjectID          string `json:"projectId" yaml:"project_id" mapstructure:"project_id"`
}
