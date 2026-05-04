package errorx

import (
	"regexp"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// codeMsgRegex matches errorx.Error output:
// Format 1: "code=1001, msg=some message"
// Format 2: "code=1001, msg=some message, err=..."
var codeMsgRegex = regexp.MustCompile(`^code=(\d+), msg=(.+?)(?:, err=.+)?$`)

// ParseGRPCToErrorx 将 gRPC 错误解析回 errorx.Error
//
// gRPC 错误格式: "rpc error: code = Unknown desc = code=3001, msg=insufficient balance: required=99.00, available=0.00"
// 解析步骤:
// 1. 先尝试从 gRPC status 中提取 desc（Message 部分）
// 2. 从 desc 中解析 code 和 msg
func ParseGRPCToErrorx(err error) *Error {
	if err == nil {
		return nil
	}

	// 步骤 1: 尝试从 gRPC status 中提取 desc
	s, ok := status.FromError(err)
	if ok {
		if s.Code() == codes.OK {
			return nil
		}
		// s.Message() 返回 desc 部分，即 "code=3001, msg=..."
		desc := s.Message()
		// 步骤 2: 从 desc 中解析 code 和 msg
		matches := codeMsgRegex.FindStringSubmatch(desc)
		if len(matches) == 3 {
			code, parseErr := strconv.Atoi(matches[1])
			if parseErr == nil {
				if code == 0 || code == CodeInternalError {
					return New(CodeInternalError, matches[2])
				}
				return New(code, matches[2])
			}
		}
		// desc 无法解析为 errorx 格式，直接返回
		return New(CodeInternalError, desc)
	}

	// 不是 gRPC status 错误，尝试直接从错误消息中解析
	errMsg := err.Error()
	matches := codeMsgRegex.FindStringSubmatch(errMsg)
	if len(matches) == 3 {
		code, parseErr := strconv.Atoi(matches[1])
		if parseErr == nil {
			if code == 0 || code == CodeInternalError {
				return New(CodeInternalError, matches[2])
			}
			return New(code, matches[2])
		}
	}
	return New(CodeInternalError, errMsg)
}
