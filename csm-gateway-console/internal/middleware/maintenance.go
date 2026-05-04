package middleware

import (
	"context"
	"csm-common/log"
	"csm-common/response"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	maintenanceEnabledKey = "system.maintenance.enabled"
	maintenanceMessageKey = "system.maintenance.message"
	defaultMaintenanceMsg = "系统正在维护升级，请稍后重试"
)

// Maintenance 维护模式中间件
func Maintenance() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查维护模式开关
		enabled, err := isMaintenanceEnabled(c.Request.Context())
		if err != nil {
			// 查询失败时降级放行，避免因 sys_setting 服务异常导致所有请求被拦截
			log.GetLogger().Warn("[维护模式] 查询维护开关失败，降级放行", zap.Error(err))
			c.Next()
			return
		}

		if !enabled {
			// 维护模式未开启，正常放行
			c.Next()
			return
		}

		// 维护模式已开启，获取自定义提示信息
		message := getMaintenanceMessage(c.Request.Context())
		if message == "" {
			message = defaultMaintenanceMsg
		}

		log.GetLogger().Info("[维护模式] 系统正在维护，拦截用户请求",
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
			zap.String("message", message),
		)

		response.FailWithServiceUnavailable(c, message)
		c.Abort()
	}
}

// isMaintenanceEnabled 检查维护模式是否开启
func isMaintenanceEnabled(ctx context.Context) (bool, error) {
	resp, err := client.GetClients().UserSysSettingService.GetSysSetting(ctx, &pb.GetSysSettingRequest{
		SettingKey: maintenanceEnabledKey,
	})
	if err != nil {
		log.GetLogger().Error("[维护模式] RPC 查询 sys_setting 失败", zap.String("key", maintenanceEnabledKey), zap.Error(err))
		return false, err
	}

	settingValue := ""
	if resp.SysSetting != nil {
		settingValue = resp.SysSetting.SettingValue
	}

	return settingValue == "true", nil
}

// getMaintenanceMessage 获取维护模式提示信息
func getMaintenanceMessage(ctx context.Context) string {
	resp, err := client.GetClients().UserSysSettingService.GetSysSetting(ctx, &pb.GetSysSettingRequest{
		SettingKey: maintenanceMessageKey,
	})
	if err != nil {
		// 查询失败时返回空，由调用方使用默认提示
		log.GetLogger().Debug("[维护模式] 查询维护提示信息失败，使用默认提示", zap.String("key", maintenanceMessageKey), zap.Error(err))
		return ""
	}

	if resp.SysSetting != nil && resp.SysSetting.SettingValue != "" {
		return resp.SysSetting.SettingValue
	}

	return ""
}
