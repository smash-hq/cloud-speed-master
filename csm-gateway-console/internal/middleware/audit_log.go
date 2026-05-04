package middleware

import (
	"bytes"
	"context"
	"csm-common/auth"
	"csm-common/log"
	"csm-protocol/pb"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	// 审计日志上下文字段 key
	ctxTraceIDKey     = "audit_trace_id"
	ctxRequestBodyKey = "audit_request_body"
	ctxClientIPKey    = "audit_client_ip"
	ctxDeviceIDKey    = "audit_device_id"
	ctxSessionIDKey   = "audit_session_id"
	ctxUserIDKey      = "user_id"
	ctxUserNameKey    = "user_name"
	ctxUserTypeKey    = "user_type"
	CtxIsAdminLogin   = "is_admin_login"
)

var IsAdminLoginDict = map[bool]string{
	true:  "admin_only",
	false: "all",
}

const (
	success = "success"
	failed  = "failed"
)

// logRule 日志规则
type logRule struct {
	logType         string
	module          string
	action          string
	description     string
	visibilityScope string
	enabled         bool
}

// bodyLogWriter 用于捕获响应体
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

// Write 写入响应并缓存响应体
func (w *bodyLogWriter) Write(b []byte) (int, error) {
	if w.body != nil {
		_, _ = w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

// WriteString 写入字符串响应并缓存响应体
func (w *bodyLogWriter) WriteString(s string) (int, error) {
	if w.body != nil {
		_, _ = w.body.WriteString(s)
	}
	return w.ResponseWriter.WriteString(s)
}

// AuditLogMiddleware 根据请求规则统一写入登录日志和操作日志
func AuditLogMiddleware() gin.HandlerFunc {
	logService := service.NewUserService()

	return func(c *gin.Context) {
		writer := &bodyLogWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil)}
		c.Writer = writer

		// 在 c.Next() 之前读取并缓存请求体，否则 handler 消费后无法再读
		reqBodyBytes := readAndRestoreBody(c)
		c.Set(ctxRequestBodyKey, string(reqBodyBytes))

		c.Next()

		rule := resolveLogRule(c.Request.Method, c.FullPath())
		if !rule.enabled {
			return
		}

		statusCode := c.Writer.Status()
		respCode, respMessage, respData := parseResponsePayload(writer.body.Bytes())
		resultStatus := resolveResultStatus(statusCode, respCode)

		userID := c.GetString(ctxUserIDKey)
		username := c.GetString(ctxUserNameKey)
		userType := c.GetString(ctxUserTypeKey)
		clientIP := resolveClientIP(c.Request)
		traceID := c.GetString(ctxTraceIDKey) // TODO 目前没有traceId功能
		isAdminLogin := c.GetBool(CtxIsAdminLogin)

		// 登录日志
		if rule.logType == loginType && resultStatus == success {
			claims := getClaimsFromLoginData(respData)
			if claims != nil {
				userID = claims.UserID
				username = claims.Username
				userType = claims.UserType
			}
		}

		if rule.logType == "login" {
			loginType := inferLoginType(c)
			loginStatus := failed
			if respMessage == "登录成功" {
				loginStatus = success
			}
			failReason := ""
			if loginStatus != success {
				failReason = respMessage
			}
			req := &pb.CreateLoginLogRequest{
				UserId:       userID,
				Username:     fallbackLoginIdentifier(c, username),
				UserType:     userType,
				TerminalType: inferTerminalType(c.FullPath()),
				LoginType:    loginType,
				LoginStatus:  loginStatus,
				FailReason:   failReason,
				RequestPath:  c.Request.URL.Path,
				Ip:           clientIP,
				UserAgent:    c.GetHeader("User-Agent"),
				TraceId:      traceID,
				Extra:        buildExtraJSON(respCode, respMessage),
			}
			if err := logService.CreateLoginLog(context.Background(), req); err != nil {
				log.GetLogger().Error("[audit] create login log failed", zap.Error(err))
			}
			return
		}

		if userID == "" {
			return
		}

		// 操作日志
		req := &pb.CreateOperationLogRequest{
			UserId:          userID,
			Username:        username,
			UserType:        userType,
			TerminalType:    inferTerminalType(c.FullPath()),
			Module:          rule.module,
			Action:          rule.action,
			Description:     rule.description,
			RequestMethod:   c.Request.Method,
			RequestPath:     c.Request.URL.Path,
			RoutePattern:    c.FullPath(),
			UserAgent:       c.GetHeader("User-Agent"),
			Ip:              clientIP,
			RequestData:     c.GetString(ctxRequestBodyKey),
			ResponseCode:    int32(statusCode),
			ResultStatus:    resultStatus,
			TraceId:         traceID,
			VisibilityScope: IsAdminLoginDict[isAdminLogin],
			Extra:           buildExtraJSON(respCode, respMessage),
		}
		if err := logService.CreateOperationLog(context.Background(), req); err != nil {
			log.GetLogger().Error("[audit] create operation log failed", zap.Error(err))
		}
	}
}

const (
	loginType  = "login"
	logoutType = "logout"
	operation  = "operation"
)

// resolveLogRule 根据请求方法和路由解析日志规则
func resolveLogRule(method, route string) logRule {
	if route == "" {
		return logRule{}
	}

	if strings.HasPrefix(route, "/health") || strings.HasPrefix(route, "/swagger") || route == "/api/user/captcha" {
		return logRule{}
	}
	module := inferModuleFromRoute(route)
	logType := loginType
	if method == http.MethodPost && strings.Contains(route, "login") {
		logType = loginType
	} else if method == http.MethodPost && strings.Contains(route, "logout") {
		logType = logoutType
	} else {
		logType = operation
	}
	return logRule{
		logType:         logType,
		module:          module,
		action:          inferAction(method),
		description:     buildDefaultDescription(route, method),
		visibilityScope: defaultVisibility(route),
		enabled:         true,
	}
}

// inferModuleFromRoute 根据路由推断日志模块
func inferModuleFromRoute(route string) string {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) < 2 {
		return ""
	}
	if parts[1] == "admin" && len(parts) > 2 {
		return parts[2]
	}
	return parts[1]
}

// inferAction 根据 HTTP 方法推断操作类型
func inferAction(method string) string {
	switch method {
	case http.MethodPost:
		return "create"
	case http.MethodPut, http.MethodPatch:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return strings.ToLower(method)
	}
}

// buildDefaultDescription 构建默认操作描述
func buildDefaultDescription(route, method string) string {
	return method + " " + route
}

// defaultVisibility 根据路由推断日志可见范围
func defaultVisibility(route string) string {
	if strings.HasPrefix(route, "/api/admin") {
		return "admin_only"
	}
	return "all"
}

// inferTerminalType 根据路由判断是管理员端还是用户端
func inferTerminalType(route string) string {
	if strings.HasPrefix(route, "/api/admin") {
		return "admin"
	}
	return "user"
}

// readAndRestoreBody 读取请求体并恢复 Body，避免影响后续绑定
func readAndRestoreBody(c *gin.Context) []byte {
	if c.Request.Body == nil {
		return nil
	}
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	return bodyBytes
}

// parseClaimsFromHeader 从 Authorization 请求头中解析 JWT Claims
func parseClaimsFromHeader(authHeader string) *auth.Claims {
	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(authHeader, bearerPrefix) {
		return nil
	}
	claims, err := auth.ParseToken(strings.TrimPrefix(authHeader, bearerPrefix))
	if err != nil {
		return nil
	}

	return claims
}

// parseResponsePayload 解析统一响应结构中的 code、message 和 data
func parseResponsePayload(body []byte) (int, string, map[string]interface{}) {
	if len(body) == 0 {
		return 0, "", nil
	}
	var payload struct {
		Code    int                    `json:"code"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, "", nil
	}
	return payload.Code, payload.Message, payload.Data
}

// getClaimsFromLoginData 从登录响应 data 中提取 token 获取用户信息
func getClaimsFromLoginData(data map[string]interface{}) *auth.Claims {
	if data == nil {
		return nil
	}
	token, ok := data["token"].(string)
	if !ok {
		return nil
	}
	claims, err := auth.ParseToken(token)
	if err != nil {
		return nil
	}
	return claims
}

// resolveResultStatus 根据 HTTP 状态码和统一响应 code 判断请求结果
func resolveResultStatus(statusCode, respCode int) string {
	if statusCode >= http.StatusOK && statusCode < http.StatusMultipleChoices && respCode == 0 {
		return success
	}
	return failed
}

// inferLoginType 从登录请求体中推断登录方式
func inferLoginType(c *gin.Context) string {
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(c.GetString(ctxRequestBodyKey)), &payload); err != nil {
		return "username"
	}
	switch intValue(payload["loginType"]) {
	case 1:
		return "email"
	case 2:
		return "phone"
	default:
		return "username"
	}
}

// fallbackLoginIdentifier 获取登录日志中的账号标识
func fallbackLoginIdentifier(c *gin.Context, username string) string {
	name := "非法用户"
	if username != "" {
		name = username
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(c.GetString(ctxRequestBodyKey)), &payload); err != nil {
		return ""
	}
	identifier, _ := payload["identifier"].(string)
	if identifier == "" {
		name = "非法用户"
	} else {
		name = identifier
	}
	return name
}

// buildExtraJSON 构建附加日志字段
func buildExtraJSON(businessCode int, businessMessage string) string {
	data, _ := json.Marshal(map[string]interface{}{
		"code":    businessCode,
		"message": businessMessage,
	})
	return string(data)
}

// resolveClientIP 优先从代理头中获取客户端 IP
func resolveClientIP(r *http.Request) string {
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP"} {
		value := strings.TrimSpace(r.Header.Get(header))
		if value == "" {
			continue
		}
		if header == "X-Forwarded-For" && strings.Contains(value, ",") {
			return strings.TrimSpace(strings.Split(value, ",")[0])
		}
		return value
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// intValue 将 interface 转换为 int
func intValue(v interface{}) int {
	switch value := v.(type) {
	case float64:
		return int(value)
	case int:
		return value
	default:
		return 0
	}
}

// firstNonEmpty 返回第一个非空字符串
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
