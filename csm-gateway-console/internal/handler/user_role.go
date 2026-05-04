package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// RoleHandler 角色相关 HTTP 处理器
type RoleHandler struct {
	*BaseHandler
	roleService *service.RoleService
}

func NewRoleHandler() *RoleHandler {
	return &RoleHandler{
		BaseHandler: NewBaseHandler(),
		roleService: service.NewRoleService(),
	}
}

// CreateRole 创建角色
// @Summary      创建角色
// @Description  创建新角色，角色标识（name）全局唯一且创建后不可修改，type 默认为 custom
// @Tags         角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateRoleRequest  true  "创建角色请求参数"
// @Success      200   {object}  response.Response  "创建成功，返回角色信息"
// @Failure      400   {object}  response.Response                "请求参数错误"
// @Failure      401   {object}  response.Response                "未授权"
// @Failure      500   {object}  response.Response                "服务器内部错误"
// @Router       /api/user/role [post]
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.roleService.CreateRole(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "创建成功", dto.ToRoleVO(resp.Role))
}

// UpdateRole 更新角色
// @Summary      更新角色
// @Description  更新角色的显示名称和描述，角色标识（name）不可修改，系统内置角色（type=system）受限
// @Tags         角色管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                 true  "角色 ID（UUID）"
// @Param        body  body      dto.UpdateRoleRequest  true  "更新角色请求参数"
// @Success      200   {object}  response.Response  "更新成功，返回最新角色信息"
// @Failure      400   {object}  response.Response                "请求参数错误"
// @Failure      401   {object}  response.Response                "未授权"
// @Failure      404   {object}  response.Response                "角色不存在"
// @Failure      500   {object}  response.Response                "服务器内部错误"
// @Router       /api/user/role/{id} [put]
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "角色 ID 不能为空")
		return
	}

	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.roleService.UpdateRole(c.Request.Context(), id, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新成功", dto.ToRoleVO(resp.Role))
}

// DeleteRole 删除角色
// @Summary      删除角色
// @Description  删除指定角色，系统内置角色（type=system）不允许删除
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string             true  "角色 ID（UUID）"
// @Success      200  {object}  response.Response        "删除成功"
// @Failure      400  {object}  response.Response        "请求参数错误"
// @Failure      401  {object}  response.Response        "未授权"
// @Failure      404  {object}  response.Response        "角色不存在"
// @Failure      500  {object}  response.Response        "服务器内部错误"
// @Router       /api/user/role/{id} [delete]
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "角色 ID 不能为空")
		return
	}

	if err := h.roleService.DeleteRole(c.Request.Context(), id); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetRole 获取角色详情
// @Summary      获取角色详情
// @Description  根据角色 ID 获取角色的详细信息
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string                          true  "角色 ID（UUID）"
// @Success      200  {object}  response.Response  "获取成功"
// @Failure      400  {object}  response.Response                     "请求参数错误"
// @Failure      401  {object}  response.Response                     "未授权"
// @Failure      404  {object}  response.Response                     "角色不存在"
// @Failure      500  {object}  response.Response                     "服务器内部错误"
// @Router       /api/user/role/{id} [get]
func (h *RoleHandler) GetRole(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "角色 ID 不能为空")
		return
	}

	resp, err := h.roleService.GetRole(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToRoleVO(resp.Role))
}

// ListRoles 查询角色列表
// @Summary      查询角色列表
// @Description  分页查询角色列表，支持按角色标识模糊搜索和按 type 精确过滤
// @Tags         角色管理
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "页码，默认 1"
// @Param        pageSize  query     int     false  "每页数量，默认 10"
// @Param        name      query     string  false  "角色标识（模糊匹配）"
// @Param        type      query     string  false  "角色类型：system / custom"
// @Success      200       {object}  response.Response{data=response.PageData}  "查询成功"
// @Failure      400       {object}  response.Response                          "请求参数错误"
// @Failure      401       {object}  response.Response                          "未授权"
// @Failure      500       {object}  response.Response                          "服务器内部错误"
// @Router       /api/user/role [get]
func (h *RoleHandler) ListRoles(c *gin.Context) {
	var req dto.ListRolesRequest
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

	resp, err := h.roleService.ListRoles(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, dto.ToRoleVOList(resp.Roles), resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}
