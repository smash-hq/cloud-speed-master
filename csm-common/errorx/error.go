package errorx

import (
	"errors"
	"fmt"
	"runtime"
)

// ==================== 错误码定义 ====================

const (
	// 成功
	CodeSuccess int = 0

	// 客户端错误 (1xxx)
	CodeInvalidParam     int = 1001 // 参数错误
	CodeUnauthorized     int = 1002 // 未授权
	CodeForbidden        int = 1003 // 禁止访问
	CodeNotFound         int = 1004 // 资源不存在
	CodeAlreadyExists    int = 1005 // 资源已存在
	CodeTooManyRequests  int = 1006 // 请求过多
	CodePermissionDenied int = 1007 // 权限不足

	// 服务端错误 (2xxx)
	CodeInternalError      int = 2001 // 内部错误
	CodeDatabaseError      int = 2002 // 数据库错误
	CodeServiceUnavailable int = 2003 // 服务不可用
	CodeTimeout            int = 2004 // 超时

	// 计费业务错误 (3xxx)
	CodeInsufficientBalance  int = 3001 // 余额不足
	CodeOrderExpired         int = 3002 // 订单已过期
	CodeOrderStatusInvalid   int = 3003 // 订单状态无效
	CodeRefundAmountExceeded int = 3004 // 退款金额超过限制
	CodePaymentMethodInvalid int = 3005 // 支付方式无效
)

// ==================== 预定义错误变量 ====================

var (
	// 通用错误
	ErrSuccess            = New(CodeSuccess, "success")
	ErrInvalidParam       = New(CodeInvalidParam, "invalid parameter")
	ErrInvalidParamUserID = New(CodeInvalidParam, "invalid user ID")
	ErrUnauthorized       = New(CodeUnauthorized, "unauthorized")
	ErrForbidden          = New(CodeForbidden, "forbidden")
	ErrNotFound           = New(CodeNotFound, "resource not found")
	ErrAlreadyExists      = New(CodeAlreadyExists, "resource already exists")
	ErrTooManyRequests    = New(CodeTooManyRequests, "too many requests")
	ErrPermissionDenied   = New(CodePermissionDenied, "permission denied")

	// 服务端错误
	ErrInternalError      = New(CodeInternalError, "internal server error")
	ErrDatabaseError      = New(CodeDatabaseError, "database error")
	ErrServiceUnavailable = New(CodeServiceUnavailable, "service unavailable")
	ErrTimeout            = New(CodeTimeout, "request timeout")

	// 计费业务错误
	ErrInsufficientBalance  = New(CodeInsufficientBalance, "insufficient balance")
	ErrOrderExpired         = New(CodeOrderExpired, "order has expired")
	ErrOrderStatusInvalid   = New(CodeOrderStatusInvalid, "invalid order status")
	ErrRefundAmountExceeded = New(CodeRefundAmountExceeded, "refund amount exceeded")
	ErrPaymentMethodInvalid = New(CodePaymentMethodInvalid, "invalid payment method")

	// 未实现
	ErrNotImplemented = New(CodeInternalError, "not implemented")
)

// Error 业务错误类型
type Error struct {
	Code    int    `json:"code"`    // 错误码
	Message string `json:"message"` // 错误消息
	Err     error  `json:"-"`       // 原始错误
	File    string `json:"-"`       // 文件位置
	Line    int    `json:"-"`       // 行号
}

// Error 实现 error 接口
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code=%d, msg=%s, err=%v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("code=%d, msg=%s", e.Code, e.Message)
}

// Unwrap 返回原始错误（用于 errors.Is/As）
func (e *Error) Unwrap() error {
	return e.Err
}

// New 创建新的业务错误
func New(code int, message string) *Error {
	_, file, line, _ := runtime.Caller(1)
	return &Error{
		Code:    code,
		Message: message,
		File:    file,
		Line:    line,
	}
}

// Wrap 包装原始错误
func Wrap(code int, message string, err error) *Error {
	_, file, line, _ := runtime.Caller(1)
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
		File:    file,
		Line:    line,
	}
}

// WithError 为现有错误添加原始错误
func (e *Error) WithError(err error) *Error {
	e.Err = err
	return e
}

// IsCode 判断错误码是否匹配
func (e *Error) IsCode(code int) bool {
	return e.Code == code
}

// GetCode 获取错误码
func GetCode(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeInternalError // 默认内部错误
}

// GetMessage 获取错误消息
func GetMessage(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}

// ToResponse 转换为响应格式
func (e *Error) ToResponse() (int, string) {
	return e.Code, e.Message
}
