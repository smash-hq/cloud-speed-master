package handler

import (
	"context"
	"time"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
)

// BaseHandler 基础 Handler，提供通用方法
type BaseHandler struct {
	timeout time.Duration
}

// NewBaseHandler 创建基础 Handler
func NewBaseHandler() *BaseHandler {
	return &BaseHandler{
		timeout: 10 * time.Second,
	}
}

// GetClients 获取全局 gRPC 客户端集合
func (h *BaseHandler) GetClients() *client.Clients {
	return client.GetClients()
}

// WithTimeout 添加超时控制
func (h *BaseHandler) WithTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, h.timeout)
}
