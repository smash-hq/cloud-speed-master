package client

import (
	"context"
	"csm-common/grpcutil"
	"csm-common/log"
	"sync"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

var (
	globalClients *Clients
	globalConns   []*grpc.ClientConn // 存储所有 gRPC 连接用于关闭
	once          sync.Once
)

// GetClients 获取全局 gRPC 客户端集合（单例）
// 如果未初始化则返回 nil
func GetClients() *Clients {
	return globalClients
}

// InitClients 初始化全局 gRPC 客户端集合
// 应该在程序启动时调用一次
func InitClients(
	userConn, notifyConn, billingConn, resourceConn *grpc.ClientConn,
) *Clients {
	once.Do(func() {
		globalClients = NewClients(userConn, notifyConn, billingConn, resourceConn)
		// 存储连接以便后续关闭
		globalConns = []*grpc.ClientConn{userConn, notifyConn, billingConn, resourceConn}
	})
	return globalClients
}

// MustInitClients 初始化全局 gRPC 客户端集合，如果失败则 panic
func MustInitClients(
	userConn, notifyConn, billingConn, resourceConn *grpc.ClientConn,
) *Clients {
	if userConn == nil || notifyConn == nil || billingConn == nil || resourceConn == nil {
		panic("gRPC connection cannot be nil")
	}
	return InitClients(userConn, notifyConn, billingConn, resourceConn)
}

// CloseAllClients 关闭所有 gRPC 客户端连接（优雅关闭）
func CloseAllClients() {
	if globalConns == nil {
		log.GetLogger().Warn("No gRPC connections to close")
		return
	}

	successCount := 0
	errorCount := 0

	for i, conn := range globalConns {
		if conn != nil {
			if err := grpcutil.CloseClientConn(conn); err != nil {
				log.GetLogger().Error("Failed to close gRPC connection",
					zap.Int("index", i),
					zap.Error(err))
				errorCount++
			} else {
				successCount++
			}
		}
	}

	log.GetLogger().Info("Closed all gRPC connections",
		zap.Int("total", len(globalConns)),
		zap.Int("success", successCount),
		zap.Int("errors", errorCount))
}

// CloseAllClientsWithContext 带超时的关闭所有连接（已废弃，使用 CloseAllClients 即可）
// Deprecated: Use CloseAllClients instead
func CloseAllClientsWithContext(ctx context.Context) {
	closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_ = closeCtx // 现在 CloseClientConn 内部已经处理了超时
	CloseAllClients()
}

// ResetClients 重置全局客户端（主要用于测试）
func ResetClients() {
	globalClients = nil
	globalConns = nil
	once = sync.Once{}
}
