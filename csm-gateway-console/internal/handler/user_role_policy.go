package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// RolePolicyHandler 角色策略关联 HTTP 处理器
type RolePolicyHandler struct {
	*BaseHandler
	rolePolicyService *service.RolePolicyService
}

func NewRolePolicyHandler() *RolePolicyHandler {
	return &RolePolicyHandler{
		BaseHandler:       NewBaseHandler(),
		rolePolicyService: service.NewRolePolicyService(),
	}
}

// AddRolePolicy 为角色批量绑定策略
// @Summary      批量绑定策略到角色
// @Description  为指定角色批量绑定策略
// @Tags         角色策略管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.AddRolePolicyRequest  true  "批量绑定策略请求参数"
// @Success      200   {object}  response.Response  "绑定成功"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/role-policy [post]
func (h *RolePolicyHandler) AddRolePolicy(c *gin.Context) {
	var req dto.AddRolePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.rolePolicyService.AddRolePolicy(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "绑定成功", nil)
}

// RemoveRolePolicy 解绑角色策略
// @Summary      解绑角色策略
// @Description  根据关联记录 ID 解绑角色的某个策略
// @Tags         角色策略管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string             true  "关联记录 ID（UUID）"
// @Success      200  {object}  response.Response  "解绑成功"
// @Failure      400  {object}  response.Response  "请求参数错误"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      404  {object}  response.Response  "关联记录不存在"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /api/user/role-policy/{id} [delete]
func (h *RolePolicyHandler) RemoveRolePolicy(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "关联记录 ID 不能为空")
		return
	}

	if err := h.rolePolicyService.RemoveRolePolicy(c.Request.Context(), id); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "解绑成功", nil)
}

// UpdateRolePolicy 修改角色策略关联
// @Summary      修改角色策略关联
// @Description  将指定关联记录中的策略替换为新策略
// @Tags         角色策略管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                    true  "关联记录 ID（UUID）"
// @Param        body  body      response.Response         true  "修改请求参数"
// @Success      200   {object}  response.Response  "修改成功"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      404   {object}  response.Response  "关联记录不存在"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/role-policy/{id} [put]
func (h *RolePolicyHandler) UpdateRolePolicy(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "关联记录 ID 不能为空")
		return
	}

	var req dto.UpdateRolePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.rolePolicyService.UpdateRolePolicy(c.Request.Context(), id, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "修改成功", nil)
}

// GetRolePolicyListByRoleId 获取角色绑定的策略列表
// @Summary      获取角色策略列表
// @Description  查询指定角色绑定的所有策略关联记录
// @Tags         角色策略管理
// @Produce      json
// @Security     BearerAuth
// @Param        roleId  query     string             true  "角色 ID（UUID）"
// @Success      200     {object}  response.Response  "查询成功"
// @Failure      400     {object}  response.Response  "请求参数错误"
// @Failure      401     {object}  response.Response  "未授权"
// @Failure      500     {object}  response.Response  "服务器内部错误"
// @Router       /api/user/role-policy [get]
func (h *RolePolicyHandler) GetRolePolicyListByRoleId(c *gin.Context) {
	roleID := c.Query("roleId")
	if roleID == "" {
		response.FailWithBadRequest(c, "roleId 不能为空")
		return
	}

	resp, err := h.rolePolicyService.GetRolePolicyListByRoleId(c.Request.Context(), roleID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToRolePolicyWithDetailVOList(resp.RolePolicies))
}
