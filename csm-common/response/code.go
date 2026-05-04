package response

// 错误码定义
const (
	// 成功
	CodeSuccess = 0

	// CodeInternalError 通用错误 (1000-1999)
	CodeInternalError      = 1001 // 内部错误
	CodeInvalidParam       = 1002 // 参数无效
	CodeUnauthorized       = 1003 // 未授权
	CodeForbidden          = 1004 // 禁止访问
	CodeNotFound           = 1005 // 资源不存在
	CodeTooManyRequests    = 1006 // 请求过多
	CodeServiceUnavailable = 1007 // 服务不可用

	// 用户相关错误 (2000-2999)
	CodeUserNotFound     = 2001 // 用户不存在
	CodeUserExists       = 2002 // 用户已存在
	CodePasswordError    = 2003 // 密码错误
	CodeTokenExpired     = 2004 // Token 过期
	CodeTokenInvalid     = 2005 // Token 无效
	CodePermissionDenied = 2006 // 权限不足

	// 业务相关错误 (3000-3999)
	CodeBusinessError   = 3001 // 业务错误
	CodeDataExists      = 3002 // 数据已存在
	CodeDataNotExists   = 3003 // 数据不存在
	CodeDataInvalid     = 3004 // 数据无效
	CodeOperationFailed = 3005 // 操作失败

	// 资源相关错误 (4000-4999)
	CodeResourceNotFound  = 4001 // 资源不存在
	CodeResourceLocked    = 4002 // 资源被锁定
	CodeResourceExhausted = 4003 // 资源耗尽

	// 计费相关错误 (5000-5999)
	CodeBalanceInsufficient = 5001 // 余额不足
	CodeBillingFailed       = 5002 // 计费失败
	CodeOrderExists         = 5003 // 订单已存在
	CodeOrderNotFound       = 5004 // 订单不存在

	// 资源分类相关错误 (6000-6999)
	CodeCategoryNotFound   = 6001 // 分类不存在
	CodeCategoryExists     = 6002 // 分类已存在
	CodeCategoryDisabled   = 6003 // 分类已禁用
	CodeDefinitionNotFound = 6004 // 资源定义不存在
	CodeDefinitionExists   = 6005 // 资源定义已存在
)

// codeMsg 错误码消息映射
var codeMsg = map[int]string{
	CodeSuccess:            "success",
	CodeInternalError:      "internal server error",
	CodeInvalidParam:       "invalid parameter",
	CodeUnauthorized:       "unauthorized",
	CodeForbidden:          "forbidden",
	CodeNotFound:           "resource not found",
	CodeTooManyRequests:    "too many requests",
	CodeServiceUnavailable: "service unavailable",

	CodeUserNotFound:     "user not found",
	CodeUserExists:       "user already exists",
	CodePasswordError:    "password error",
	CodeTokenExpired:     "token expired",
	CodeTokenInvalid:     "token invalid",
	CodePermissionDenied: "permission denied",

	CodeBusinessError:   "business error",
	CodeDataExists:      "data already exists",
	CodeDataNotExists:   "data not exists",
	CodeDataInvalid:     "data invalid",
	CodeOperationFailed: "operation failed",

	CodeResourceNotFound:  "resource not found",
	CodeResourceLocked:    "resource locked",
	CodeResourceExhausted: "resource exhausted",

	CodeBalanceInsufficient: "balance insufficient",
	CodeBillingFailed:       "billing failed",
	CodeOrderExists:         "order already exists",
	CodeOrderNotFound:       "order not found",

	CodeCategoryNotFound:   "category not found",
	CodeCategoryExists:     "category already exists",
	CodeCategoryDisabled:   "category disabled",
	CodeDefinitionNotFound: "resource definition not found",
	CodeDefinitionExists:   "resource definition already exists",
}

// GetMsg 获取错误码对应的消息
func GetMsg(code int) string {
	if msg, ok := codeMsg[code]; ok {
		return msg
	}
	return "unknown error"
}

// NewCode 创建新的错误码映射
func NewCode(code int, msg string) {
	codeMsg[code] = msg
}
