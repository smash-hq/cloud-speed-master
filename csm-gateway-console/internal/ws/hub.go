package ws

import (
	"sync"

	"csm-common/log"

	"go.uber.org/zap"
)

// Hub 管理所有 WebSocket 连接，按 user_id 索引
// 同一用户可能同时持有多个连接（多标签页）
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{} // user_id -> set of clients
}

var globalHub *Hub

func init() {
	globalHub = &Hub{
		clients: make(map[string]map[*Client]struct{}),
	}
}

// GetHub 返回全局 Hub 单例
func GetHub() *Hub {
	return globalHub
}

// Register 注册一个新的 WebSocket 客户端
func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[c.userID]; !ok {
		h.clients[c.userID] = make(map[*Client]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
	log.GetLogger().Info("WebSocket client registered",
		zap.String("user_id", c.userID),
		zap.Int("total_for_user", len(h.clients[c.userID])))
}

// Unregister 注销一个 WebSocket 客户端并关闭其连接
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if set, ok := h.clients[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
	c.close()
	log.GetLogger().Info("WebSocket client unregistered",
		zap.String("user_id", c.userID))
}

// SendToUser 向指定用户的所有连接广播消息
// 发送失败（连接已断开）的客户端会被自动注销
func (h *Hub) SendToUser(userID string, message []byte) {
	h.mu.RLock()
	set, ok := h.clients[userID]
	if !ok {
		h.mu.RUnlock()
		return
	}
	// 拷贝一份，避免在发送时持锁
	targets := make([]*Client, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		if err := c.send(message); err != nil {
			log.GetLogger().Warn("WebSocket send failed, unregistering client",
				zap.String("user_id", userID),
				zap.Error(err))
			h.Unregister(c)
		}
	}
}
