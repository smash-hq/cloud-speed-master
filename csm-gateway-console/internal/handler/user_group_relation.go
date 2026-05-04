package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

type UserGroupRelationHandler struct {
	*BaseHandler
	userGroupRelationService *service.UserGroupRelationService
}

// NewUserGroupRelationHandler 创建用户分组关联处理器
func NewUserGroupRelationHandler() *UserGroupRelationHandler {
	return &UserGroupRelationHandler{
		BaseHandler:              NewBaseHandler(),
		userGroupRelationService: service.NewUserGroupRelationService(),
	}
}

// AddUserGroupRelation 为用户绑定分组
func (h *UserGroupRelationHandler) AddUserGroupRelation(c *gin.Context) {
	var req dto.AddUserGroupRelationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.userGroupRelationService.AddUserGroupRelation(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "绑定成功", nil)
}

// RemoveUserGroupRelation 删除用户分组关联
func (h *UserGroupRelationHandler) RemoveUserGroupRelation(c *gin.Context) {
	uId := c.Param("userId")
	if uId == "" {
		response.FailWithBadRequest(c, "用户 ID 不能为空")
		return
	}

	if err := h.userGroupRelationService.RemoveUserGroupRelation(c.Request.Context(), uId); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "解绑成功", nil)
}
