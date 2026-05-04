package handler

import (
	"context"
	"csm-common/csm_ctx"
	"csm-protocol/pb"
)

// newHeader 创建响应头（仅包含 RequestId）
func newHeader(ctx context.Context) *pb.ResponseHeader {
	return &pb.ResponseHeader{
		RequestId: csm_ctx.GetRequestID(ctx),
	}
}
