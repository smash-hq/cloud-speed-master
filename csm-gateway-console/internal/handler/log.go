package handler

import (
	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// LogHandler 日志处理器
type LogHandler struct {
	*BaseHandler
	userService *service.UserService
}

// NewLogHandler 创建日志处理器
func NewLogHandler() *LogHandler {
	return &LogHandler{
		BaseHandler: NewBaseHandler(),
		userService: service.NewUserService(),
	}
}

// AdminListLoginLogs 管理员查询登录日志列表
func (h *LogHandler) AdminListLoginLogs(c *gin.Context) {
	var req dto.ListLoginLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.Normalize()

	resp, err := h.userService.ListLoginLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.LoginLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToLoginLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// AdminListOperationLogs 管理员查询操作日志列表
func (h *LogHandler) AdminListOperationLogs(c *gin.Context) {
	var req dto.ListOperationLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.Normalize()

	resp, err := h.userService.ListOperationLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.OperationLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToOperationLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// AdminListUserLoginLogs 管理员查询指定用户的登录日志
func (h *LogHandler) AdminListUserLoginLogs(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.FailWithError(c, errorx.InvalidParam("user id is required"))
		return
	}

	var req dto.ListLoginLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.UserId = userID
	req.Normalize()

	resp, err := h.userService.ListLoginLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.LoginLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToLoginLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// AdminListUserOperationLogs 管理员查询指定用户的操作日志
func (h *LogHandler) AdminListUserOperationLogs(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		response.FailWithError(c, errorx.InvalidParam("user id is required"))
		return
	}

	var req dto.ListOperationLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.TargetUserId = userID
	req.Normalize()

	resp, err := h.userService.ListOperationLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.OperationLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToOperationLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// ListCurrentUserLoginLogs 当前用户查询自己的登录日志
func (h *LogHandler) ListCurrentUserLoginLogs(c *gin.Context) {
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}

	var req dto.ListLoginLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.UserId = userID
	req.Normalize()

	resp, err := h.userService.ListLoginLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.LoginLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToLoginLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}

// ListCurrentUserOperationLogs 当前用户查询自己的操作日志
func (h *LogHandler) ListCurrentUserOperationLogs(c *gin.Context) {
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}

	var req dto.ListOperationLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	req.UserId = userID
	req.VisibilityScope = "all"
	req.Normalize()

	resp, err := h.userService.ListOperationLogs(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	list := make([]*dto.OperationLogVO, 0, len(resp.Logs))
	for _, item := range resp.Logs {
		list = append(list, dto.ToOperationLogVO(item))
	}
	response.SuccessPage(c, list, resp.Pagination.Total, int64(resp.Pagination.Page), int64(resp.Pagination.PageSize))
}
