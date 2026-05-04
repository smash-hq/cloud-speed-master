package errorx

import (
	"csm-common/utils"
	"errors"
	"fmt"
)

// ==================== 便捷错误创建函数（带参数）====================

// InvalidParam 创建参数错误（带格式化消息）
func InvalidParam(format string, args ...interface{}) *Error {
	msg := fmt.Sprintf(format, args...)
	return New(CodeInvalidParam, msg)
}

// NoPlan 用户没有套餐
func NoPlan() *Error {
	return New(CodeNotFound, "您暂未订购任何套餐")
}

// NotFound 创建资源不存在错误（带资源类型和 ID）
func NotFound(resourceType string, id interface{}) *Error {
	msg := fmt.Sprintf("%s not found: %v", resourceType, id)
	return New(CodeNotFound, msg)
}

// HavePlan 用户已有存在
func HavePlan() *Error {
	return New(CodeNotFound, "用户已存在套餐")
}

// AlreadyExists 创建资源已存在错误
func AlreadyExists(resourceType string, field string, value interface{}) *Error {
	msg := fmt.Sprintf("%s already exists: %s=%v", resourceType, field, value)
	return New(CodeAlreadyExists, msg)
}

// InternalError 创建内部错误（带格式化消息）
func InternalError(format string, args ...interface{}) *Error {
	msg := fmt.Sprintf(format, args...)
	return New(CodeInternalError, msg)
}

// DatabaseError 包装数据库错误
func DatabaseError(err error) *Error {
	return Wrap(CodeDatabaseError, "database operation failed", err)
}

// PermissionDenied 创建权限不足错误
func PermissionDenied(action string) *Error {
	msg := fmt.Sprintf("permission denied: %s", action)
	return New(CodePermissionDenied, msg)
}

// Unauthorized 创建未授权错误
func Unauthorized(reason string) *Error {
	if reason == "" {
		reason = "authentication required"
	}
	return New(CodeUnauthorized, reason)
}

// Timeout 创建超时错误
func Timeout(operation string) *Error {
	msg := fmt.Sprintf("operation timeout: %s", operation)
	return New(CodeTimeout, msg)
}

// ServiceUnavailable 创建服务不可用错误
func ServiceUnavailable(service string) *Error {
	msg := fmt.Sprintf("service unavailable: %s", service)
	return New(CodeServiceUnavailable, msg)
}

// TooManyRequests 创建请求过多错误
func TooManyRequests() *Error {
	return New(CodeTooManyRequests, "too many requests, please try again later")
}

// ========== 计费业务错误 ==========

// InsufficientBalance 创建余额不足错误
func InsufficientBalance(required, available int64) *Error {
	msg := fmt.Sprintf("用户余额不足: required=%s, available=%s", utils.FormatYuan(required), utils.FormatYuan(available))
	return New(CodeInsufficientBalance, msg)
}

// OrderExpired 创建订单过期错误
func OrderExpired(orderNo string) *Error {
	msg := fmt.Sprintf("order has expired: %s", orderNo)
	return New(CodeOrderExpired, msg)
}

// OrderStatusInvalid 创建订单状态无效错误
func OrderStatusInvalid(status string, expected string) *Error {
	msg := fmt.Sprintf("invalid order status: got=%s, expected=%s", status, expected)
	return New(CodeOrderStatusInvalid, msg)
}

// RefundAmountExceeded 创建退款金额超限错误
func RefundAmountExceeded(refundAmount, maxAmount int64) *Error {
	msg := fmt.Sprintf("refund amount exceeded: requested=%d, max=%d", refundAmount, maxAmount)
	return New(CodeRefundAmountExceeded, msg)
}

// PaymentMethodInvalid 创建支付方式无效错误
func PaymentMethodInvalid(method string) *Error {
	msg := fmt.Sprintf("invalid payment method: %s", method)
	return New(CodePaymentMethodInvalid, msg)
}

// ==================== 辅助函数 ====================

// IsCode 判断错误是否是特定错误码
func IsCode(err error, code int) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}

// IsBusinessError 判断是否是业务错误
func IsBusinessError(err error) bool {
	var e *Error
	return errors.As(err, &e)
}

// CodeOf 获取错误的错误码
func CodeOf(err error) int {
	if err == nil {
		return CodeSuccess
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}

	// 默认内部错误
	return CodeInternalError
}

// MsgOf 获取错误的错误消息
func MsgOf(err error) string {
	if err == nil {
		return ""
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}

// Wrapf 格式化包装错误
func Wrapf(code int, format string, err error, args ...interface{}) *Error {
	msg := fmt.Sprintf(format, args...)
	return Wrap(code, msg, err)
}

// Must 如果错误不为 nil 则 panic
func Must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

// MultiError 多错误收集器
type MultiError struct {
	errs []error
}

// NewMultiError 创建多错误收集器
func NewMultiError() *MultiError {
	return &MultiError{errs: make([]error, 0)}
}

// Add 添加错误
func (m *MultiError) Add(err error) {
	if err != nil {
		m.errs = append(m.errs, err)
	}
}

// Error 实现 error 接口
func (m *MultiError) Error() string {
	if len(m.errs) == 0 {
		return ""
	}
	if len(m.errs) == 1 {
		return m.errs[0].Error()
	}
	return fmt.Sprintf("%v", m.errs)
}

// HasErrors 是否有错误
func (m *MultiError) HasErrors() bool {
	return len(m.errs) > 0
}

// Errors 获取所有错误
func (m *MultiError) Errors() []error {
	return m.errs
}
