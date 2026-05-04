package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

type UserGroupHandler struct {
	*BaseHandler
	userGroupService *service.UserGroupService
}

// NewUserGroupHandler 创建用户分组处理器
func NewUserGroupHandler() *UserGroupHandler {
	return &UserGroupHandler{
		BaseHandler:      NewBaseHandler(),
		userGroupService: service.NewUserGroupService(),
	}
}

// CreateUserGroup 创建用户分组
func (h *UserGroupHandler) CreateUserGroup(c *gin.Context) {
	var req dto.CreateUserGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.userGroupService.CreateUserGroup(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "创建成功", nil)
}

// DeleteUserGroup 删除用户分组
func (h *UserGroupHandler) DeleteUserGroup(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "分组 ID 不能为空")
		return
	}

	if err := h.userGroupService.DeleteUserGroup(c.Request.Context(), id); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetUserGroup 查询用户分组详情
func (h *UserGroupHandler) GetUserGroup(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "分组 ID 不能为空")
		return
	}

	resp, err := h.userGroupService.GetUserGroup(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToUserGroupVO(resp.UserGroup))
}

// ListUserGroups 分页查询用户分组
func (h *UserGroupHandler) ListUserGroups(c *gin.Context) {
	var req dto.ListUserGroupsRequest
	if err := c.ShouldBind(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	resp, err := h.userGroupService.ListUserGroups(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, dto.ToUserGroupVOList(resp.UserGroups), resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}
