package middleware

import (
	"fmt"
	"runtime/debug"

	"csm-common/log"
	"csm-common/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Recovery 恢复中间件 - 捕获 panic 并返回友好的错误信息（优化版）
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 获取堆栈信息（只在需要时获取）
				stack := debug.Stack()

				// 记录详细错误日志（包含堆栈）
				log.GetLogger().Error("🔥 PANIC RECOVERED",
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.String("client_ip", c.ClientIP()),
					zap.Any("panic_value", err),
					zap.String("stack_trace", string(stack)),
				)

				// 使用统一的错误响应格式
				response.FailWithMessage(c, fmt.Sprintf("服务器内部错误：%v", err))

				// 终止后续处理
				c.Abort()
			}
		}()
		c.Next()
	}
}
