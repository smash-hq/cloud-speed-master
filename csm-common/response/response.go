package response

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"csm-common/errorx"

	"github.com/gin-gonic/gin"
)

// codeMsgRegex matches error.Error() output: "code=1001, msg=some message" or "code=1001, msg=some message, err=..."
var codeMsgRegex = regexp.MustCompile(`code=(\d+),\s*msg=([^,]+)`)

// Response 通用响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message,omitempty"` // omitempty: 空字符串时不显示
	Data    interface{} `json:"data,omitempty"`    // omitempty: nil 时不显示
}

// ==================== 成功响应 ====================

// Success 成功响应（无 message，仅有 data）
// 示例：Success(c, gin.H{"userId":123})
// 返回：{"code": 0, "data": {"userId":123}}
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: data,
	})
}

// SuccessWithMessage 带消息的成功响应
// 示例：SuccessWithMessage(c, "操作成功", userData)
// 返回：{"code": 0, "message": "操作成功", "data": {...}}
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// SuccessWithDataOnly 仅返回 data（不返回 message 字段）
// 与 Success 相同，语义更清晰
func SuccessWithDataOnly(c *gin.Context, data interface{}) {
	Success(c, data)
}

// SuccessWithID 返回单个 ID 的成功响应
// 示例：SuccessWithID(c, "user_id", 123)
// 返回：{"code": 0, "data": {"userId":123}}
func SuccessWithID(c *gin.Context, key string, id interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{key: id},
	})
}

// SuccessWithIDs 返回多个 ID 的成功响应
// 示例：SuccessWithIDs(c, "ids", []int64{1, 2, 3})
// 返回：{"code": 0, "data": {"ids": [1, 2, 3]}}
func SuccessWithIDs(c *gin.Context, key string, ids interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{key: ids},
	})
}

// SuccessCreated 创建成功的响应（HTTP 201）
// 示例：SuccessCreated(c, newUser)
// 返回：HTTP 201, {"code": 0, "data": {...}}
func SuccessCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Code: CodeSuccess,
		Data: data,
	})
}

// SuccessCreatedWithMessage 创建成功带消息
func SuccessCreatedWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// SuccessNoContent 成功但无内容返回（HTTP 204）
// 适用于删除成功等场景
// 返回：HTTP 204, 空 body
func SuccessNoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// SuccessAccepted 请求已接受但未处理完成（HTTP 202）
// 适用于异步任务场景
// 示例：SuccessAccepted(c, gin.H{"taskId":"xxx"})
func SuccessAccepted(c *gin.Context, data interface{}) {
	c.JSON(http.StatusAccepted, Response{
		Code:    CodeSuccess,
		Message: "request accepted, processing",
		Data:    data,
	})
}

// ==================== 分页响应 ====================

// PageData 分页数据
type PageData struct {
	List       interface{} `json:"list"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalPages int         `json:"totalPages"`
}

// SuccessPage 分页成功响应（标准版）
// 示例：SuccessPage(c, userList, 100, 1, 10)
func SuccessPage(c *gin.Context, list interface{}, total, page, pageSize int64) {
	totalPages := int(total / pageSize)
	if total%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: PageData{
			List:       list,
			Total:      total,
			Page:       int(page),
			PageSize:   int(pageSize),
			TotalPages: totalPages,
		},
	})
}

// SuccessPageSimple 简化版分页响应（不计算总页数）
func SuccessPageSimple(c *gin.Context, list interface{}, total int64) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{
			"list":  list,
			"total": total,
		},
	})
}

// SuccessPageWithQuery 带查询条件的分页响应
func SuccessPageWithQuery(c *gin.Context, list interface{}, total, page, pageSize int64, query interface{}) {
	totalPages := int(total / pageSize)
	if total%pageSize != 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{
			"list":       list,
			"total":      total,
			"page":       page,
			"pageSize":   pageSize,
			"totalPages": totalPages,
			"query":      query,
		},
	})
}

// ==================== 失败响应 ====================

// Fail 失败响应（自定义错误码和消息）
// 示例：Fail(c, CodeUserNotFound, "用户不存在")
func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// FailWithCode 使用预定义错误码的失败响应
// 示例：FailWithCode(c, CodeUnauthorized)
// 返回：{"code": 1003, "message": "unauthorized"}
func FailWithCode(c *gin.Context, code int) {
	msg := GetMsg(code)
	if msg == "" {
		msg = "unknown error"
	}
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
	})
}

// FailWithMessage 仅返回错误消息（使用默认错误码）
// 示例：FailWithMessage(c, "参数错误")
func FailWithMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeInvalidParam,
		Message: message,
	})
}

// FailWithError 使用 error 的失败响应
// 自动识别 errorx.Error 类型
func FailWithError(c *gin.Context, err error) {
	if businessErr, ok := errors.AsType[*errorx.Error](err); ok {
		// gRPC 进行统一封装错误, 如果下游微服务未返回错误码时, 则任务当前错误为系统错误
		// 兼容了返回固定错误码为 errorx.CodeInternalError 时, 也作系统错误
		if businessErr.Code == errorx.CodeInternalError {
			// 内部错误，返回原始错误信息
			c.JSON(http.StatusOK, Response{
				Code:    businessErr.Code,
				Message: "服务器内部错误",
				Data:    businessErr.Message,
			})
			return
		}
		// 业务错误
		c.JSON(http.StatusOK, Response{
			Code:    businessErr.Code,
			Message: businessErr.Message,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    CodeInternalError,
		Message: errorx.GetMessage(err),
	})
}

// 解析grpc 返回的errorx类型的错误信息 并将错误信息返回给前端
// 直接从 error.Error() 字符串中解析: "code=X, msg=Y" 或 "code=X, msg=Y, err=Z"
func decodeGRPCErrorx(err error) (*errorx.Error, bool) {
	if err == nil {
		return nil, false
	}

	// 如果已经是 errorx.Error，直接返回
	if e, ok := errors.AsType[*errorx.Error](err); ok {
		return e, true
	}

	// 从 error.Error() 字符串中解析
	errMsg := err.Error()
	matches := codeMsgRegex.FindStringSubmatch(errMsg)
	if len(matches) == 3 {
		code, parseErr := strconv.Atoi(matches[1])
		if parseErr == nil {
			return errorx.New(code, strings.TrimSpace(matches[2])), true
		}
	}

	return nil, false
}

// FailWithErrorx 使用 errorx.Error 的失败响应
func FailWithErrorx(c *gin.Context, err *errorx.Error) {
	c.JSON(http.StatusOK, Response{
		Code:    err.Code,
		Message: err.Message,
	})
}

// FailWithBadRequest 参数错误（400）
// 示例：FailWithBadRequest(c, "缺少必填参数")
func FailWithBadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    CodeInvalidParam,
		Message: message,
	})
}

// FailWithUnauthorized 未授权（401）
func FailWithUnauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "unauthorized"
	}
	c.JSON(http.StatusUnauthorized, Response{
		Code:    CodeUnauthorized,
		Message: message,
	})
}

// FailWithForbidden 禁止访问（403）
func FailWithForbidden(c *gin.Context, message string) {
	if message == "" {
		message = "forbidden"
	}
	c.JSON(http.StatusForbidden, Response{
		Code:    CodeForbidden,
		Message: message,
	})
}

// FailWithNotFound 资源不存在（404）
func FailWithNotFound(c *gin.Context, message string) {
	if message == "" {
		message = "resource not found"
	}
	c.JSON(http.StatusNotFound, Response{
		Code:    CodeNotFound,
		Message: message,
	})
}

// FailWithTooManyRequests 请求过多（429）
func FailWithTooManyRequests(c *gin.Context, message string) {
	if message == "" {
		message = "too many requests"
	}
	c.JSON(http.StatusTooManyRequests, Response{
		Code:    CodeTooManyRequests,
		Message: message,
	})
}

// FailWithServiceUnavailable 服务不可用（503）
func FailWithServiceUnavailable(c *gin.Context, message string) {
	if message == "" {
		message = "service unavailable"
	}
	c.JSON(http.StatusServiceUnavailable, Response{
		Code:    CodeServiceUnavailable,
		Message: message,
	})
}

// FailWithInternalError 内部错误（使用默认消息）
func FailWithInternalError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    CodeInternalError,
		Message: "internal server error",
	})
}

// FailWithInternalErrorf 内部错误（带详细错误信息，生产环境慎用）
// 仅用于开发/测试环境
func FailWithInternalErrorf(c *gin.Context, format string, args ...interface{}) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:    CodeInternalError,
		Message: format,
	})
}

// ==================== 辅助函数 ====================

// HandleError 统一错误处理（推荐在 handler 层使用）
// 如果 err 不为 nil，则返回错误响应并返回 true；否则返回 false
// 示例：if response.HandleError(c, err) { return }
func HandleError(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}

	FailWithError(c, err)
	return true
}

// HandleErrorWithDefault 错误处理，如果 err 为 nil 则执行 successFn
// 示例：response.HandleErrorWithDefault(c, err, func() { Success(c, data) })
func HandleErrorWithDefault(c *gin.Context, err error, successFn func()) {
	if err != nil {
		FailWithError(c, err)
		return
	}
	if successFn != nil {
		successFn()
	}
}

// AbortWithErrorResponse 中断 Gin 上下文并返回错误响应
// 适用于中间件中使用
func AbortWithErrorResponse(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// AbortWithAuthError 认证失败的快捷方式（用于中间件）
func AbortWithAuthError(c *gin.Context) {
	AbortWithErrorResponse(c, CodeUnauthorized, "authentication required")
}

// AbortWithPermissionError 权限不足的快捷方式（用于中间件）
func AbortWithPermissionError(c *gin.Context) {
	AbortWithErrorResponse(c, CodePermissionDenied, "permission denied")
}

// ==================== 特殊场景响应 ====================

// SuccessWithRedirect 重定向响应
// 示例：SuccessWithRedirect(c, "/login", gin.H{"token": "xxx"})
func SuccessWithRedirect(c *gin.Context, redirectURL string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{
			"redirectUrl": redirectURL,
			"data":        data,
		},
	})
}

// SuccessWithDownload 文件下载响应
// 示例：SuccessWithDownload(c, "file.pdf", fileBytes)
func SuccessWithDownload(c *gin.Context, filename string, data []byte) {
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "application/octet-stream", data)
}

// SuccessWithURL 返回 URL 的成功响应
func SuccessWithURL(c *gin.Context, url string) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{"url": url},
	})
}

// SuccessWithToken 返回 Token 的成功响应
func SuccessWithToken(c *gin.Context, token string, expiresIn int64) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{
			"token":     token,
			"expiresIn": expiresIn,
		},
	})
}

// SuccessWithLogin 登录成功响应（标准化）
func SuccessWithLogin(c *gin.Context, userInfo interface{}, accessToken, refreshToken string, expiresIn int64) {
	c.JSON(http.StatusOK, Response{
		Code: CodeSuccess,
		Data: gin.H{
			"user":         userInfo,
			"accessToken":  accessToken,
			"refreshToken": refreshToken,
			"expiresIn":    expiresIn,
		},
	})
}

// ValidateResponse 验证响应数据是否合法
// 确保不会出现 nil pointer 等问题
func ValidateResponse(resp Response) bool {
	// code 必须存在
	// message 和 data 可以省略
	return resp.Code >= 0
}
