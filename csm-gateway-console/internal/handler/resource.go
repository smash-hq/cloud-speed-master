package handler

import (
	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/log"
	"csm-common/response"
	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ResourceHandler 资源服务处理器
type ResourceHandler struct {
	*BaseHandler
	resourceService *service.ResourceService
}

// NewResourceHandler 创建资源服务处理器
func NewResourceHandler() *ResourceHandler {
	return &ResourceHandler{
		BaseHandler:     NewBaseHandler(),
		resourceService: service.NewResourceService(),
	}
}

func (h *ResourceHandler) Operation(c *gin.Context) {
	var req dto.ResourceOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	context := c.Request.Context()
	requestId := csm_ctx.GetRequestID(context)
	var pbTask = req.ToPbTask()
	pbTask.UserId = csm_ctx.GetUserID(context)
	var r = &pb.ExecuteResourceTaskRequest{
		Task:      pbTask,
		RequestId: requestId,
	}
	operation, err := h.resourceService.Operation(context, r)
	if err != nil {
		log.GetLogger().ErrorF("Operation error, request requestId: %s", requestId, zap.Error(err))
		response.FailWithError(c, errorx.New(errorx.CodeInternalError, "request id: %s"+requestId))
		return
	}
	response.Success(c, operation)
}
