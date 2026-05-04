package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// UserResourceHandler 用户已开通资源处理器
type UserResourceHandler struct {
	userResourceService *service.UserResourceService
}

// NewUserResourceHandler 创建用户已开通资源处理器
func NewUserResourceHandler() *UserResourceHandler {
	return &UserResourceHandler{
		userResourceService: service.NewUserResourceService(),
	}
}

// ListUserResources 获取用户已开通资源列表（按分类分组，一次性返回全部）
// @Summary 获取用户已开通资源列表（按分类分组）
// @Description 获取当前用户已开通的资源类型列表，按分类分组展示（一次性返回全部）
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Param request query dto.ListUserResourcesRequest true "查询参数"
// @Success 200 {object} response.Response{data=dto.ListUserResourcesGroupedResponse}
// @Router /api/user-resources [get]
func (h *UserResourceHandler) ListUserResources(c *gin.Context) {
	var req dto.ListUserResourcesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userResourceService.ListUserResources(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	categories := make([]dto.ResourceCategoryResponse, 0, len(resp.Categories))
	for _, cat := range resp.Categories {
		categories = append(categories, *dto.ToCategoryResponse(cat))
	}

	response.Success(c, categories)
}

// ActivateUserResource 开通用户资源
// @Summary 开通用户资源
// @Description 用户申请开通指定的资源类型，开通后可以管理该类型的资源实例
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Param request body dto.ActivateUserResourceRequest true "开通请求"
// @Success 200 {object} response.Response{data=dto.UserResourceResponse}
// @Router /api/user-resources/activate [post]
func (h *UserResourceHandler) ActivateUserResource(c *gin.Context) {
	var req dto.ActivateUserResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userResourceService.ActivateUserResource(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithDataOnly(c, resp)
}

// DeactivateUserResource 关闭用户资源
// @Summary 关闭用户资源
// @Description 关闭已开通的资源类型，关闭后将无法管理该类型的资源实例
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Param request body dto.DeactivateUserResourceRequest true "关闭请求"
// @Success 200 {object} response.Response
// @Router /api/user-resources/deactivate [post]
func (h *UserResourceHandler) DeactivateUserResource(c *gin.Context) {
	var req dto.DeactivateUserResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if err := h.userResourceService.DeactivateUserResource(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "关闭成功", nil)
}

// BatchActivateUserResources 批量开通用户资源
// @Summary 批量开通用户资源
// @Description 批量开通多个资源类型，提高开通效率
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Param request body dto.BatchActivateUserResourcesRequest true "批量开通请求"
// @Success 200 {object} response.Response{data=dto.BatchActivateUserResourcesResponse}
// @Router /api/user-resources/batch-activate [post]
func (h *UserResourceHandler) BatchActivateUserResources(c *gin.Context) {
	var req dto.BatchActivateUserResourcesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userResourceService.BatchActivateUserResources(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithDataOnly(c, resp)
}

// GetUserResourceStats 获取用户资源统计信息
// @Summary 获取用户资源统计信息
// @Description 统计用户已开通的资源总数及按分类的分布情况
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=dto.UserResourceStatsResponse}
// @Router /api/user-resources/stats [get]
func (h *UserResourceHandler) GetUserResourceStats(c *gin.Context) {
	resp, err := h.userResourceService.GetUserResourceStats(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithDataOnly(c, resp)
}

// CheckUserResourceStatus 检查用户资源开通状态
// @Summary 检查用户资源开通状态
// @Description 检查用户是否已开通指定的资源类型
// @Tags 用户资源管理
// @Accept json
// @Produce json
// @Param request query dto.CheckUserResourceStatusRequest true "查询参数"
// @Success 200 {object} response.Response{data=dto.CheckUserResourceStatusResponse}
// @Router /api/user-resources/status [get]
func (h *UserResourceHandler) CheckUserResourceStatus(c *gin.Context) {
	var req dto.CheckUserResourceStatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	resp, err := h.userResourceService.CheckUserResourceStatus(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithDataOnly(c, resp)
}
