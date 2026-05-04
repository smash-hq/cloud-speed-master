package csm_ctx

import (
	"context"
	"csm-common/errorx"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// contextKey 用于在 context 中存储请求级别的信息
// 使用 string 类型，避免指针解引用的性能开销
type contextKey string

const (
	// RequestIDKey 请求 ID 的 key
	RequestIDKey contextKey = "request_id"
	// TraceIDKey 追踪 ID 的 key（用于跨服务追踪）
	TraceIDKey contextKey = "trace_id"
	// UserIDKey 用户 ID 的 key
	UserIDKey contextKey = "user_id"
	// UserNameKey 用户名的 key
	UserNameKey contextKey = "user_name"
	// UserTypeKey 用户类型的 key
	UserTypeKey contextKey = "user_type"
)

// String 实现 fmt.Stringer 接口（用于调试）
func (c contextKey) String() string {
	return string(c)
}

// UserInfo 用户信息结构体
type UserInfo struct {
	UserID   string
	UserName string
}

// ===== Context 操作函数 =====

// WithRequestID 将 requestID 存入 context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

// GetRequestID 从 context 中获取 requestID
func GetRequestID(ctx context.Context) string {
	if reqID, ok := ctx.Value(RequestIDKey).(string); ok {
		return reqID
	}
	return ""
}

// WithTraceID 将 traceID 存入 context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

// GetTraceID 从 context 中获取 traceID
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		return traceID
	}
	return ""
}

// WithUserID 将 userID 存入 context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// GetUserID 从 context 中获取 userID
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(UserIDKey).(string); ok {
		return userID
	}
	return ""
}

// WithUserName 将 userName 存入 context
func WithUserName(ctx context.Context, userName string) context.Context {
	return context.WithValue(ctx, UserNameKey, userName)
}

// GetUserName 从 context 中获取 userName
func GetUserName(ctx context.Context) string {
	if userName, ok := ctx.Value(UserNameKey).(string); ok {
		return userName
	}
	return ""
}

// WithUserInfo 批量将用户信息存入 context
func WithUserInfo(ctx context.Context, info *UserInfo) context.Context {
	if info == nil {
		return ctx
	}
	ctx = WithUserID(ctx, info.UserID)
	ctx = WithUserName(ctx, info.UserName)
	return ctx
}

// GetUserType 从 context 中获取用户类型
func GetUserType(ctx context.Context) string {
	if userType, ok := ctx.Value(UserTypeKey).(string); ok {
		return userType
	}
	return ""
}

// WithUserType 将用户类型存入 context
func WithUserType(ctx context.Context, userType string) context.Context {
	return context.WithValue(ctx, UserTypeKey, userType)
}

// IsOperator 判断当前请求是否为管理员/运营账户（UserType 为 admin 或 operator）
func IsOperator(ctx context.Context) bool {
	userType := GetUserType(ctx)
	return userType == "admin" || userType == "operator"
}

// GetUserInfo 从 context 中获取用户信息
func GetUserInfo(ctx context.Context) *UserInfo {
	return &UserInfo{
		UserID:   GetUserID(ctx),
		UserName: GetUserName(ctx),
	}
}

// IsContextValid 验证 context 是否包含必要的用户信息
func IsContextValid(ctx context.Context) bool {
	return GetUserID(ctx) != ""
}

// ClearUserInfo 清除 context 中的用户信息（返回不带用户信息的 context 副本）
// 注意：这会创建一个新的 context，原 context 不受影响
func ClearUserInfo(ctx context.Context) context.Context {
	return context.Background()
}

// ===== gRPC Metadata 相关辅助函数 =====

// metadataKeys gRPC metadata 键名常量
const (
	mdUserIDKey   = "user_id"
	mdUserNameKey = "user_name"
	mdUserTypeKey = "user_type"
)

// InjectToGRPC 将用户信息从 context 注入到 gRPC outgoing metadata
// 用于在 gRPC 客户端调用时传递用户信息
func InjectToGRPC(ctx context.Context) context.Context {
	userID := GetUserID(ctx)
	username := GetUserName(ctx)
	userType := GetUserType(ctx)

	// 如果没有任何用户信息，直接返回
	if userID == "" && username == "" && userType == "" {
		return ctx
	}

	md := metadata.Pairs(
		mdUserIDKey, userID,
		mdUserNameKey, username,
	)

	// 只在有值时才注入 user_type
	if userType != "" {
		md.Set(mdUserTypeKey, userType)
	}

	return metadata.NewOutgoingContext(ctx, md)
}

// ExtractFromGRPC 从 gRPC incoming metadata 提取用户信息到 context
// 用于在 gRPC 服务端接收请求时获取用户信息
func ExtractFromGRPC(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}

	newCtx := ctx

	if userIDs := md.Get(mdUserIDKey); len(userIDs) > 0 && userIDs[0] != "" {
		newCtx = WithUserID(newCtx, userIDs[0])
	}

	if usernames := md.Get(mdUserNameKey); len(usernames) > 0 && usernames[0] != "" {
		newCtx = WithUserName(newCtx, usernames[0])
	}

	if userTypes := md.Get(mdUserTypeKey); len(userTypes) > 0 && userTypes[0] != "" {
		newCtx = WithUserType(newCtx, userTypes[0])
	}

	return newCtx
}

// ExtractAndGetUserInfo 从 gRPC incoming metadata 提取并获取用户信息
// convenience function，一步完成提取和获取
func ExtractAndGetUserInfo(ctx context.Context) *UserInfo {
	newCtx := ExtractFromGRPC(ctx)
	return GetUserInfo(newCtx)
}

// ExtractAndGetUserID 从 gRPC incoming metadata 提取并获取 UserID
// Deprecated: 使用 ExtractAndGetUserInfo 代替
func ExtractAndGetUserID(ctx context.Context) string {
	newCtx := ExtractFromGRPC(ctx)
	return GetUserID(newCtx)
}

// ExtractAndGetUserName 从 gRPC incoming metadata 提取并获取 Username
// Deprecated: 使用 ExtractAndGetUserInfo 代替
func ExtractAndGetUserName(ctx context.Context) string {
	newCtx := ExtractFromGRPC(ctx)
	return GetUserName(newCtx)
}

// ===== gRPC 拦截器 =====

// GRPCUnaryClientInterceptor gRPC 一元客户端拦截器，自动将用户信息注入到 metadata，并解析 gRPC 错误
func GRPCUnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = InjectToGRPC(ctx)
		err := invoker(ctx, method, req, reply, cc, opts...)
		if err != nil {
			// 将 gRPC status.Error 解析回 errorx.Error
			return errorx.ParseGRPCToErrorx(err)
		}
		return nil
	}
}

// GRPCStreamClientInterceptor gRPC 流式客户端拦截器
func GRPCStreamClientInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		ctx = InjectToGRPC(ctx)
		return streamer(ctx, desc, cc, method, opts...)
	}
}

// GRPCUnaryServerInterceptor gRPC 一元服务端拦截器，自动从 metadata 提取用户信息到 context
func GRPCUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		newCtx := ExtractFromGRPC(ctx)
		return handler(newCtx, req)
	}
}

// GRPCStreamServerInterceptor gRPC 流式服务端拦截器
func GRPCStreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		newCtx := ExtractFromGRPC(ss.Context())
		wrapped := &wrappedStream{ServerStream: ss, ctx: newCtx}
		return handler(srv, wrapped)
	}
}

// wrappedStream 用于包装 gRPC 流，替换其中的 context
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}
