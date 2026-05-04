package handler

import (
	"net/http"

	"csm-common/csm_ctx"
	"csm-common/log"
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/ws"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WSHandler WebSocket 连接处理器
type WSHandler struct{}

func NewWSHandler() *WSHandler {
	return &WSHandler{}
}

// Connect 升级 HTTP 连接为 WebSocket
// 需要 Auth 中间件前置，从 context 中取 user_id
//
//	@Summary	建立 WebSocket 实时推送连接
//	@Tags		ws
//	@Router		/ws/connect [get]
func (h *WSHandler) Connect(c *gin.Context) {
	userID := c.GetString(string(csm_ctx.UserIDKey))
	if userID == "" {
		response.FailWithUnauthorized(c, "未登录")
		return
	}

	// NewClient 内部已完成注册和协程启动
	_, err := ws.NewClient(c.Writer, c.Request, userID)
	if err != nil {
		log.GetLogger().Error("WebSocket upgrade failed",
			zap.String("user_id", userID),
			zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "websocket upgrade failed"})
		return
	}

	log.GetLogger().Info("WebSocket connected", zap.String("user_id", userID))
}
