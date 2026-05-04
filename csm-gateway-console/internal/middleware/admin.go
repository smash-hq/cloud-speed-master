package middleware

import (
	"csm-common/csm_ctx"
	"csm-common/log"
	"csm-common/response"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/gin-gonic/gin"
)

const (
	operatorUserType = "operator" // 运营用户
)

// AdminRequired 管理员权限校验中间件
// 用户类型为运营用户
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := c.Get(string(csm_ctx.UserIDKey))
		if !ok || userID == "" {
			response.FailWithForbidden(c, "请登录后,再进行访问!")
			c.Abort()
			return
		}

		uid, ok := userID.(string)
		if !ok || uid == "" {
			response.FailWithForbidden(c, "请登录后,再进行访问!")
			c.Abort()
			return
		}

		// 1. 根据用户id去查询用户信息
		user, err := client.GetClients().UserService.GetUser(c.Request.Context(), &pb.GetUserRequest{})
		if err != nil {
			log.GetLogger().ErrorF("[admin] 管理员权限校验 获取用户信息错误err:%v", err)
			response.FailWithForbidden(c, "系统错误,请稍后重试!")
			c.Abort()
			return
		}

		// 2.判断是否是 运营用户
		if user != nil && user.User != nil && user.User.UserType == operatorUserType {
			c.Next()
			return
		}

		response.FailWithForbidden(c, "您没有访问该资源的权限，请联系管理员!")
		c.Abort()
		return
	}
}
