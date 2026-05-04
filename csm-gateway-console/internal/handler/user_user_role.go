package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// UserRoleHandler 用户角色关联 HTTP 处理器
type UserRoleHandler struct {
	*BaseHandler
	userRoleService *service.UserRoleService
}

func NewUserRoleHandler() *UserRoleHandler {
	return &UserRoleHandler{
		BaseHandler:     NewBaseHandler(),
		userRoleService: service.NewUserRoleService(),
	}
}

// AddUserRole 批量为用户添加角色
// @Summary      批量为用户添加角色
// @Description  向用户追加多个角色
// @Tags         用户角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.AddUserRoleRequest  true  "用户 ID 和角色 ID 列表"
// @Success      200   {object}  response.Response  "添加成功"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/user-role [post]
func (h *UserRoleHandler) AddUserRole(c *gin.Context) {
	var req dto.AddUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userRoleService.AddUserRole(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "添加成功", nil)
}

// RemoveUserRole 移除用户的某个角色
// @Summary      移除用户角色
// @Description  从用户的角色列表中移除指定角色，角色 ID 通过路径传入，用户 ID 通过请求体传入
// @Tags         用户角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        roleId  path      string                     true  "角色 ID（UUID）"
// @Param        body    body      dto.RemoveUserRoleRequest  true  "用户 ID"
// @Success      200     {object}  response.Response  "移除成功"
// @Failure      400     {object}  response.Response  "请求参数错误"
// @Failure      401     {object}  response.Response  "未授权"
// @Failure      404     {object}  response.Response  "用户未拥有该角色"
// @Failure      500     {object}  response.Response  "服务器内部错误"
// @Router       /api/user/user-role/{id} [delete]
func (h *UserRoleHandler) RemoveUserRole(c *gin.Context) {
	userRoleID := c.Param("id")
	if userRoleID == "" {
		response.FailWithBadRequest(c, "用户角色 ID 不能为空")
		return
	}

	if err := h.userRoleService.RemoveUserRole(c.Request.Context(), userRoleID); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "移除成功", nil)
}

// GetUserRoles 获取用户角色关联记录列表（含角色详情）
// @Summary      获取用户角色列表
// @Description  获取指定用户的角色关联记录，每条记录包含完整角色详情
// @Tags         用户角色管理
// @Produce      json
// @Security     BearerAuth
// @Param        userId  query     string  true  "用户 ID（UUID）"
// @Success      200     {object}  response.Response  "查询成功"
// @Failure      400     {object}  response.Response  "请求参数错误"
// @Failure      401     {object}  response.Response  "未授权"
// @Failure      500     {object}  response.Response  "服务器内部错误"
// @Router       /api/user/user-role [get]
func (h *UserRoleHandler) GetUserRoles(c *gin.Context) {
	var req dto.GetUserRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userRoleService.GetUserRoles(c.Request.Context(), req.UserId)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToUserRoleWithDetailVOList(resp.UserRoles))
}

// UpdateUserRole 修改用户角色关联记录
// @Summary      修改用户角色
// @Description  通过关联记录 ID 修改该记录绑定的角色
// @Tags         用户角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.UpdateUserRoleRequest  true  "关联记录 ID 和新角色 ID"
// @Success      200   {object}  response.Response  "修改成功"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      404   {object}  response.Response  "关联记录不存在"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/user-role [put]
func (h *UserRoleHandler) UpdateUserRole(c *gin.Context) {
	var req dto.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userRoleService.UpdateUserRole(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "修改成功", dto.ToUserRoleRecordVO(resp.UserRole))
}
