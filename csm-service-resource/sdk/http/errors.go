// Package internal provides unified error types for HTTP clients.
package http

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrorCode 错误码类型
type ErrorCode string

const (
	// ErrUnknown 未知错误
	ErrUnknown ErrorCode = "UNKNOWN"

	// ErrRequestFailed 请求失败
	ErrRequestFailed ErrorCode = "REQUEST_FAILED"

	// ErrAuthenticationFailed 认证失败
	ErrAuthenticationFailed ErrorCode = "AUTHENTICATION_FAILED"

	// ErrPermissionDenied 权限不足
	ErrPermissionDenied ErrorCode = "PERMISSION_DENIED"

	// ErrNotFound 资源不存在
	ErrNotFound ErrorCode = "NOT_FOUND"

	// ErrRateLimited 请求频率超限
	ErrRateLimited ErrorCode = "RATE_LIMITED"

	// ErrTimeout 请求超时
	ErrTimeout ErrorCode = "TIMEOUT"

	// ErrServerError 服务器内部错误
	ErrServerError ErrorCode = "SERVER_ERROR"

	// ErrServiceUnavailable 服务不可用
	ErrServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"

	// ErrInvalidResponse 响应无效
	ErrInvalidResponse ErrorCode = "INVALID_RESPONSE"

	// ErrMarshalFailed 数据序列化失败
	ErrMarshalFailed ErrorCode = "MARSHAL_FAILED"

	// ErrUnmarshalFailed 数据反序列化失败
	ErrUnmarshalFailed ErrorCode = "UNMARSHAL_FAILED"

	ErrCallFailed ErrorCode = "CALL_FAILED"
)

// Error API 错误结构
type Error struct {
	// Code 错误码
	Code ErrorCode `json:"code"`

	// Message 错误消息
	Message string `json:"message"`

	// StatusCode HTTP 状态码
	StatusCode int `json:"status_code,omitempty"`

	// Method HTTP 方法
	Method string `json:"method,omitempty"`

	// URL 请求 URL
	URL string `json:"url,omitempty"`

	// RetryAfter 建议重试时间（秒）
	RetryAfter int `json:"retry_after,omitempty"`

	// Timestamp 错误发生时间
	Timestamp time.Time `json:"timestamp"`

	// RawBody 原始响应体
	RawBody []byte `json:"-"`

	// Cause 底层错误
	Cause error `json:"-"`
}

// Error 实现 error 接口
func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap 实现 errors.Unwrap 接口
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is 实现 errors.Is 接口
func (e *Error) Is(target error) bool {
	if err, ok := target.(*Error); ok {
		return e.Code == err.Code
	}
	return false
}

// WithURL 设置请求 URL
func (e *Error) WithURL(url string) *Error {
	e.URL = url
	return e
}

// WithMethod 设置 HTTP 方法
func (e *Error) WithMethod(method string) *Error {
	e.Method = method
	return e
}

// WithCause 设置底层错误
func (e *Error) WithCause(err error) *Error {
	e.Cause = err
	return e
}

// NewError 创建新的 API 错误
func NewError(code ErrorCode, message string) *Error {
	return &Error{
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
	}
}

// WrapError 包装底层错误为 API 错误
func WrapError(cause error, code ErrorCode, message string) *Error {
	return &Error{
		Code:      code,
		Message:   message,
		Cause:     cause,
		Timestamp: time.Now(),
	}
}

// FromHTTPResponse 从 HTTP 响应创建错误
func FromHTTPResponse(statusCode int, body []byte, method, url string) *Error {
	var code ErrorCode
	var message string

	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		code = ErrAuthenticationFailed
		message = "authentication failed or permission denied"
	case http.StatusNotFound:
		code = ErrNotFound
		message = "resource not found"
	case http.StatusTooManyRequests:
		code = ErrRateLimited
		message = "rate limit exceeded"
	case http.StatusGatewayTimeout, http.StatusRequestTimeout:
		code = ErrTimeout
		message = "request timeout"
	case http.StatusInternalServerError:
		code = ErrServerError
		message = "internal server error"
	case http.StatusServiceUnavailable:
		code = ErrServiceUnavailable
		message = "service unavailable"
	default:
		code = ErrRequestFailed
		message = fmt.Sprintf("HTTP error: %d", statusCode)
	}

	return &Error{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Method:     method,
		URL:        url,
		RawBody:    body,
		Timestamp:  time.Now(),
	}
}

// IsNotFound 判断是否为 NotFound 错误
func IsNotFound(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == ErrNotFound
}

// IsRateLimited 判断是否为 RateLimit 错误
func IsRateLimited(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == ErrRateLimited
}

// IsAuthenticationError 判断是否为认证错误
func IsAuthenticationError(err error) bool {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code == ErrAuthenticationFailed || e.Code == ErrPermissionDenied
	}
	return false
}

// ShouldRetry 判断是否应该重试
func ShouldRetry(err error) bool {
	if e, ok := errors.AsType[*Error](err); ok {
		switch e.Code {
		case ErrTimeout, ErrServerError, ErrServiceUnavailable, ErrRateLimited:
			return true
		}
	}
	return false
}

// GetRetryAfter 获取建议的重试等待时间
func GetRetryAfter(err error) time.Duration {
	if e, ok := errors.AsType[*Error](err); ok && e.RetryAfter > 0 {
		return time.Duration(e.RetryAfter) * time.Second
	}
	return 0
}
