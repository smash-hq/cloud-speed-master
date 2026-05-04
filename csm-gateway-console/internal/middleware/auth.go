package middleware

import (
	"csm-common/auth"
	"csm-common/csm_ctx"
	"csm-common/db_redis"
	"csm-common/log"
	"csm-common/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// blacklistKey 生成黑名单 key（使用字节切片避免字符串拼接）
func blacklistKey(jti string) string {
	key := make([]byte, 0, 6+len(jti))
	key = append(key, "logout:"...)
	key = append(key, jti...)
	return string(key)
}

// verifyToken 统一 token 验证逻辑
// required=true: token 为空时返回 401
func verifyToken(c *gin.Context, token string) bool {
	if token == "" {
		response.FailWithUnauthorized(c, "缺少 token 参数")
		c.Abort()
		return false
	}

	// 解析 Bearer 前缀（兼容 "Bearer xxx" 和纯 token）
	const bearerPrefix = "Bearer "
	if len(token) > len(bearerPrefix) && token[:len(bearerPrefix)] == bearerPrefix {
		token = token[len(bearerPrefix):]
	}

	// 验证 token
	claims, err := auth.ParseToken(token)
	if err != nil {
		log.GetLogger().Error("Parse token failed", zap.Error(err))
		response.FailWithUnauthorized(c, "token 无效或已过期")
		c.Abort()
		return false
	}

	// 检查 Redis 黑名单
	rdb := db_redis.GetRedis()
	jti := claims.ID
	exists, err := rdb.Exists(c.Request.Context(), blacklistKey(jti)).Result()
	if err != nil {
		log.GetLogger().Error("Redis blacklist check failed, degraded to JWT-only auth", zap.Error(err))
	} else if exists > 0 {
		log.GetLogger().Warn("Token is blacklisted", zap.String("jti", jti))
		response.FailWithUnauthorized(c, "token 已失效，请重新登录")
		c.Abort()
		return false
	}

	// 存储到 gin.Context
	c.Set(string(csm_ctx.UserIDKey), claims.UserID)
	c.Set(string(csm_ctx.UserNameKey), claims.Username)
	c.Set(string(csm_ctx.UserTypeKey), claims.UserType)

	// 存储到原生 context
	ctx := c.Request.Context()
	ctx = csm_ctx.WithUserID(ctx, claims.UserID)
	ctx = csm_ctx.WithUserName(ctx, claims.Username)
	ctx = csm_ctx.WithUserType(ctx, claims.UserType)
	c.Request = c.Request.WithContext(ctx)

	log.GetLogger().Debug("Auth passed",
		zap.String("user_id", claims.UserID),
		zap.String("username", claims.Username),
		zap.String("user_type", claims.UserType))
	return true
}

// Auth 认证中间件（从 Authorization header 获取 token）
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if verifyToken(c, token) {
			c.Next()
		}
	}
}

// AuthQuery 认证中间件（从 URL query params 获取 token）
// 使用场景: WebSocket 连接 /api/ws?token=xxx 或 /api/ws?token=Bearer+xxx
// token 为空时返回 401
func AuthQuery() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if verifyToken(c, token) {
			c.Next()
		}
	}
}
