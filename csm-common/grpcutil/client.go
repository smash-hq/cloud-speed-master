package grpcutil

import (
	"context"
	"csm-common/csm_ctx"
	"csm-common/log"
	"fmt"
	"time"

	grpc_zap "github.com/grpc-ecosystem/go-grpc-middleware/logging/zap"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	grpc_validator "github.com/grpc-ecosystem/go-grpc-middleware/validator"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	_ "google.golang.org/grpc/balancer/roundrobin" // 注册 round_robin 负载均衡器
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/status"
)

// gRPC 客户端配置常量
const (
	DefaultTimeout            = 5 * time.Second
	DefaultDialTimeout        = 10 * time.Second
	DefaultMaxRetries         = 3
	DefaultMinBackoff         = 100 * time.Millisecond
	DefaultMaxBackoff         = 1 * time.Second
	DefaultMaxCallRecvMsgSize = 4 * 1024 * 1024 // 4MB
	DefaultMaxCallSendMsgSize = 4 * 1024 * 1024 // 4MB
)

func init() {
	// 启用 DNS 解析器
	resolver.SetDefaultScheme("dns")
}

// ClientConfig gRPC 客户端配置
type ClientConfig struct {
	Target      string        `yaml:"target"`        // 服务目标地址，格式：dns:///service-name:port
	Timeout     time.Duration `yaml:"timeout"`       // RPC 超时时间
	MaxRetries  int           `yaml:"max_retries"`   // 最大重试次数
	MinBackoff  time.Duration `yaml:"min_backoff"`   // 最小退避时间
	MaxBackoff  time.Duration `yaml:"max_backoff"`   // 最大退避时间
	DialTimeout time.Duration `yaml:"dial_timeout"`  // 连接超时时间
	MaxRecvSize int           `yaml:"max_recv_size"` // 最大接收消息大小（字节）
	MaxSendSize int           `yaml:"max_send_size"` // 最大发送消息大小（字节）
	EnableTLS   bool          `yaml:"enable_tls"`    // 是否启用 TLS
	ServerName  string        `yaml:"server_name"`   // TLS 服务器名称（用于验证证书）
}

// Validate 验证配置合法性
func (c *ClientConfig) Validate() error {
	if c.Target == "" {
		return fmt.Errorf("target cannot be empty")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries cannot be negative")
	}

	return nil
}

// ApplyDefaults 应用默认配置
func (c *ClientConfig) ApplyDefaults() {
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.DialTimeout <= 0 {
		c.DialTimeout = DefaultDialTimeout
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = DefaultMaxRetries
	}
	if c.MinBackoff <= 0 {
		c.MinBackoff = DefaultMinBackoff
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = DefaultMaxBackoff
	}
	if c.MaxRecvSize <= 0 {
		c.MaxRecvSize = DefaultMaxCallRecvMsgSize
	}
	if c.MaxSendSize <= 0 {
		c.MaxSendSize = DefaultMaxCallSendMsgSize
	}
}

// DefaultClientConfig 返回默认客户端配置
func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{
		Target:      "",
		Timeout:     DefaultTimeout,
		MaxRetries:  DefaultMaxRetries,
		MinBackoff:  DefaultMinBackoff,
		MaxBackoff:  DefaultMaxBackoff,
		DialTimeout: DefaultDialTimeout,
		MaxRecvSize: DefaultMaxCallRecvMsgSize,
		MaxSendSize: DefaultMaxCallSendMsgSize,
		EnableTLS:   false,
		ServerName:  "",
	}
}

// NewClientConn 创建 gRPC 客户端连接
// target 格式：dns:///service-name:port
// 使用 round_robin 负载均衡策略，并自动添加用户信息传递拦截器
func NewClientConn(config *ClientConfig) (*grpc.ClientConn, error) {
	if config == nil {
		config = DefaultClientConfig()
	}

	// 应用默认配置
	config.ApplyDefaults()

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// 构建 gRPC 拨号选项
	dialOpts := buildDialOptions(config)

	conn, err := grpc.NewClient(config.Target, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial gRPC server (%s): %w", config.Target, err)
	}

	log.GetLogger().Debug("gRPC client connection created",
		zap.String("target", config.Target),
		zap.Int("max_retries", config.MaxRetries),
		zap.Duration("timeout", config.Timeout))

	return conn, nil
}

// buildDialOptions 构建 gRPC 拨号选项
func buildDialOptions(config *ClientConfig) []grpc.DialOption {
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: backoff.Config{
				BaseDelay:  config.MinBackoff,
				Multiplier: 1.6,
				Jitter:     0.2,
				MaxDelay:   config.MaxBackoff,
			},
			MinConnectTimeout: config.DialTimeout,
		}),
		grpc.WithDefaultCallOptions(
			grpc.WaitForReady(true),
			grpc.MaxCallRecvMsgSize(config.MaxRecvSize),
			grpc.MaxCallSendMsgSize(config.MaxSendSize),
		),
		// 添加客户端拦截器，自动将用户信息注入到 gRPC metadata
		grpc.WithUnaryInterceptor(csm_ctx.GRPCUnaryClientInterceptor()),
		grpc.WithStreamInterceptor(csm_ctx.GRPCStreamClientInterceptor()),
	}

	// TODO: 如果启用 TLS，使用以下配置替换 insecure.NewCredentials()
	// if config.EnableTLS {
	// 	creds := credentials.NewTLS(&tls.Config{
	// 		ServerName: config.ServerName,
	// 	})
	// 	dialOpts = append(dialOpts, grpc.WithTransportCredentials(creds))
	// }

	return dialOpts
}

// NewClientConnWithContext 创建带上下文感知的 gRPC 客户端连接
// Deprecated: 直接使用 NewClientConn，context 应该在每次 RPC 调用时传入
func NewClientConnWithContext(ctx context.Context, config *ClientConfig) (*grpc.ClientConn, error) {
	return NewClientConn(config)
}

// CloseClientConn 关闭 gRPC 客户端连接
func CloseClientConn(conn *grpc.ClientConn) error {
	if conn == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- conn.Close()
	}()

	select {
	case err := <-done:
		if err != nil {
			log.GetLogger().Error("Failed to close gRPC client connection", zap.Error(err))
			return fmt.Errorf("close gRPC connection failed: %w", err)
		}
		log.GetLogger().Debug("gRPC client connection closed")
		return nil
	case <-ctx.Done():
		log.GetLogger().Error("Timeout closing gRPC client connection")
		return fmt.Errorf("close timeout after 5s")
	}
}

// ChainStreamInterceptor 构建 gRPC 流式服务端拦截器链
// 包含：恢复、上下文标签、用户信息提取、日志记录、参数验证
func ChainStreamInterceptor() grpc.ServerOption {
	streamInterceptors := []grpc.StreamServerInterceptor{
		grpc_recovery.StreamServerInterceptor(
			grpc_recovery.WithRecoveryHandler(func(p interface{}) (err error) {
				log.GetLogger().Error("Panic recovered in stream handler", zap.Any("panic", p))
				return status.Errorf(codes.Internal, "%v", p)
			}),
		),
		grpc_ctxtags.StreamServerInterceptor(
			grpc_ctxtags.WithFieldExtractor(grpc_ctxtags.CodeGenRequestFieldExtractor),
		),
		// 添加用户信息提取拦截器，自动从 metadata 提取用户信息到 context
		csm_ctx.GRPCStreamServerInterceptor(),
		grpc_zap.StreamServerInterceptor(log.GetLogger().GetZapLogger()),
		grpc_validator.StreamServerInterceptor(),
	}
	return grpc.ChainStreamInterceptor(streamInterceptors...)
}

// UnaryServerInterceptor 构建 gRPC 一元服务端拦截器链
// 包含：恢复、上下文标签、用户信息提取、日志记录、参数验证
func UnaryServerInterceptor() grpc.ServerOption {
	unaryInterceptors := []grpc.UnaryServerInterceptor{
		grpc_recovery.UnaryServerInterceptor(
			grpc_recovery.WithRecoveryHandler(func(p interface{}) (err error) {
				log.GetLogger().Error("Panic recovered in unary handler", zap.Any("panic", p))
				return status.Errorf(codes.Internal, "%v", p)
			}),
		),
		grpc_ctxtags.UnaryServerInterceptor(
			grpc_ctxtags.WithFieldExtractor(grpc_ctxtags.CodeGenRequestFieldExtractor),
		),
		// 添加用户信息提取拦截器，自动从 metadata 提取用户信息到 context
		csm_ctx.GRPCUnaryServerInterceptor(),
		grpc_zap.UnaryServerInterceptor(log.GetLogger().GetZapLogger()),
		grpc_validator.UnaryServerInterceptor(),
	}
	return grpc.ChainUnaryInterceptor(unaryInterceptors...)
}

// WithCustomUnaryInterceptors 自定义一元拦截器链（在默认拦截器前后添加自定义拦截器）
func WithCustomUnaryInterceptors(before, after []grpc.UnaryServerInterceptor) grpc.ServerOption {
	defaultInterceptors := []grpc.UnaryServerInterceptor{
		grpc_recovery.UnaryServerInterceptor(),
		grpc_ctxtags.UnaryServerInterceptor(),
		csm_ctx.GRPCUnaryServerInterceptor(),
		grpc_zap.UnaryServerInterceptor(log.GetLogger().GetZapLogger()),
		grpc_validator.UnaryServerInterceptor(),
	}

	allInterceptors := make([]grpc.UnaryServerInterceptor, 0, len(before)+len(defaultInterceptors)+len(after))
	allInterceptors = append(allInterceptors, before...)
	allInterceptors = append(allInterceptors, defaultInterceptors...)
	allInterceptors = append(allInterceptors, after...)

	return grpc.ChainUnaryInterceptor(allInterceptors...)
}

// WithCustomStreamInterceptors 自定义流式拦截器链（在默认拦截器前后添加自定义拦截器）
func WithCustomStreamInterceptors(before, after []grpc.StreamServerInterceptor) grpc.ServerOption {
	defaultInterceptors := []grpc.StreamServerInterceptor{
		grpc_recovery.StreamServerInterceptor(),
		grpc_ctxtags.StreamServerInterceptor(),
		csm_ctx.GRPCStreamServerInterceptor(),
		grpc_zap.StreamServerInterceptor(log.GetLogger().GetZapLogger()),
		grpc_validator.StreamServerInterceptor(),
	}

	allInterceptors := make([]grpc.StreamServerInterceptor, 0, len(before)+len(defaultInterceptors)+len(after))
	allInterceptors = append(allInterceptors, before...)
	allInterceptors = append(allInterceptors, defaultInterceptors...)
	allInterceptors = append(allInterceptors, after...)

	return grpc.ChainStreamInterceptor(allInterceptors...)
}
