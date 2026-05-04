package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// PolicyHandler 策略相关 HTTP 处理器
type PolicyHandler struct {
	*BaseHandler
	policyService *service.PolicyService
}

func NewPolicyHandler() *PolicyHandler {
	return &PolicyHandler{
		BaseHandler:   NewBaseHandler(),
		policyService: service.NewPolicyService(),
	}
}

// CreatePolicy 创建策略
// @Summary      创建策略
// @Description  创建新策略，策略标识（name）全局唯一且创建后不可修改，type 默认为 custom
// @Tags         策略管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreatePolicyRequest  true  "创建策略请求参数"
// @Success      200   {object}  response.Response  "创建成功，返回策略信息"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/policy [post]
func (h *PolicyHandler) CreatePolicy(c *gin.Context) {
	var req dto.CreatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	_, err := h.policyService.CreatePolicy(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "创建成功", nil)
}

// UpdatePolicy 更新策略
// @Summary      更新策略
// @Description  更新策略的显示名称、描述和策略文档，策略标识（name）不可修改
// @Tags         策略管理
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                   true  "策略 ID（UUID）"
// @Param        body  body      dto.UpdatePolicyRequest  true  "更新策略请求参数"
// @Success      200   {object}  response.Response  "更新成功，返回最新策略信息"
// @Failure      400   {object}  response.Response  "请求参数错误"
// @Failure      401   {object}  response.Response  "未授权"
// @Failure      404   {object}  response.Response  "策略不存在"
// @Failure      500   {object}  response.Response  "服务器内部错误"
// @Router       /api/user/policy/{id} [put]
func (h *PolicyHandler) UpdatePolicy(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "策略 ID 不能为空")
		return
	}

	var req dto.UpdatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	_, err := h.policyService.UpdatePolicy(c.Request.Context(), id, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeletePolicy 删除策略
// @Summary      删除策略
// @Description  删除指定策略，系统内置策略（type=system）不允许删除
// @Tags         策略管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string             true  "策略 ID（UUID）"
// @Success      200  {object}  response.Response  "删除成功"
// @Failure      400  {object}  response.Response  "请求参数错误"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      404  {object}  response.Response  "策略不存在"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /api/user/policy/{id} [delete]
func (h *PolicyHandler) DeletePolicy(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "策略 ID 不能为空")
		return
	}

	if err := h.policyService.DeletePolicy(c.Request.Context(), id); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetPolicy 获取策略详情
// @Summary      获取策略详情
// @Description  根据策略 ID 获取策略的详细信息
// @Tags         策略管理
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string             true  "策略 ID（UUID）"
// @Success      200  {object}  response.Response  "获取成功"
// @Failure      400  {object}  response.Response  "请求参数错误"
// @Failure      401  {object}  response.Response  "未授权"
// @Failure      404  {object}  response.Response  "策略不存在"
// @Failure      500  {object}  response.Response  "服务器内部错误"
// @Router       /api/user/policy/{id} [get]
func (h *PolicyHandler) GetPolicy(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.FailWithBadRequest(c, "策略 ID 不能为空")
		return
	}

	resp, err := h.policyService.GetPolicy(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, dto.ToPolicyVO(resp.Policy))
}

// ListPolicies 查询策略列表
// @Summary      查询策略列表
// @Description  分页查询策略列表，支持按策略标识模糊搜索和按 type 精确过滤
// @Tags         策略管理
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "页码，默认 1"
// @Param        pageSize  query     int     false  "每页数量，默认 10"
// @Param        name      query     string  false  "策略标识（模糊匹配）"
// @Param        type      query     string  false  "策略类型：system / custom"
// @Success      200       {object}  response.Response{data=response.PageData}  "查询成功"
// @Failure      400       {object}  response.Response                          "请求参数错误"
// @Failure      401       {object}  response.Response                          "未授权"
// @Failure      500       {object}  response.Response                          "服务器内部错误"
// @Router       /api/user/policy [get]
func (h *PolicyHandler) ListPolicies(c *gin.Context) {
	var req dto.ListPoliciesRequest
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

	resp, err := h.policyService.ListPolicies(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, dto.ToPolicyVOList(resp.Policies), resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}
