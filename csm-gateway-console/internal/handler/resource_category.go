package handler

import (
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// ListResourceCategories 获取资源分类列表
// @Summary 获取资源分类列表
// @Description 获取资源分类的列表，支持按类型和状态过滤（一次性返回全部）
// @Tags 资源分类管理
// @Accept json
// @Produce json
// @Param request body dto.ListResourceCategoriesRequest true "查询参数"
// @Success 200 {object} response.Response{data=[]dto.ResourceCategoryResponse} "成功返回资源分类列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/categories/list [post]
func (h *ResourceHandler) ListResourceCategories(c *gin.Context) {
	var req dto.ListResourceCategoriesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.ListResourceCategoriesRequest{
		Type:   req.Type,
		Status: req.Status,
	}

	pbCategories, err := h.resourceService.ListResourceCategories(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	categories := make([]dto.ResourceCategoryResponse, 0, len(pbCategories.Categories))
	for _, cat := range pbCategories.Categories {
		categories = append(categories, *dto.ToCategoryResponse(cat))
	}

	response.Success(c, categories)
}

// CreateResourceCategory 创建资源分类
// @Summary 创建资源分类
// @Description 创建新的资源分类，用于对资源进行归类管理
// @Tags 资源分类管理
// @Accept json
// @Produce json
// @Param request body dto.CreateResourceCategoryRequest true "资源分类信息"
// @Success 200 {object} response.Response{data=dto.ResourceCategoryResponse} "成功返回创建的资源分类信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/categories [post]
func (h *ResourceHandler) CreateResourceCategory(c *gin.Context) {
	var req dto.CreateResourceCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.CreateResourceCategoryRequest{
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
	}

	pbResp, err := h.resourceService.CreateResourceCategory(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	response.Success(c, dto.ToCategoryResponse(pbResp.Category))
}

// UpdateResourceCategory 更新资源分类
// @Summary 更新资源分类信息
// @Description 更新指定资源分类的基本信息，如图标、描述等
// @Tags 资源分类管理
// @Accept json
// @Produce json
// @Param request body dto.UpdateResourceCategoryRequest true "资源分类更新信息"
// @Success 200 {object} response.Response{data=dto.ResourceCategoryResponse} "成功返回更新后的资源分类信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/categories [put]
func (h *ResourceHandler) UpdateResourceCategory(c *gin.Context) {
	var req dto.UpdateResourceCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.UpdateResourceCategoryRequest{
		ID:          req.ID,
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
	}

	pbResp, err := h.resourceService.UpdateResourceCategory(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	response.Success(c, dto.ToCategoryResponse(pbResp.Category))
}

// DeleteResourceCategory 删除资源分类
// @Summary 删除资源分类
// @Description 删除指定的资源分类
// @Tags 资源分类管理
// @Accept json
// @Produce json
// @Param request body dto.DeleteResourceCategoryRequest true "删除请求"
// @Success 200 {object} response.Response "操作成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/categories [delete]
func (h *ResourceHandler) DeleteResourceCategory(c *gin.Context) {
	var req dto.DeleteResourceCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.DeleteResourceCategoryRequest{
		ID: req.ID,
	}

	result, err := h.resourceService.DeleteResourceCategory(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, result)
}

// CreateResourceDefinition 创建资源定义
// @Summary 创建资源定义
// @Description 创建新的资源定义，用于描述具体资源的元数据信息
// @Tags 资源定义管理
// @Accept json
// @Produce json
// @Param request body dto.CreateResourceDefinitionRequest true "资源定义信息"
// @Success 200 {object} response.Response{data=dto.ResourceDefinitionResponse} "成功返回创建的资源定义信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/definitions [post]
func (h *ResourceHandler) CreateResourceDefinition(c *gin.Context) {
	var req dto.CreateResourceDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.CreateResourceDefinitionRequest{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		APIScope:    req.APIScope,
		TableName:   req.TableName,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
	}

	pbResp, err := h.resourceService.CreateResourceDefinition(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	response.Success(c, dto.ToDefinitionResponse(pbResp.Definition))
}

// UpdateResourceDefinition 更新资源定义
// @Summary 更新资源定义信息
// @Description 更新指定资源定义的元数据信息
// @Tags 资源定义管理
// @Accept json
// @Produce json
// @Param request body dto.UpdateResourceDefinitionRequest true "资源定义更新信息"
// @Success 200 {object} response.Response{data=dto.ResourceDefinitionResponse} "成功返回更新后的资源定义信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/definitions [put]
func (h *ResourceHandler) UpdateResourceDefinition(c *gin.Context) {
	var req dto.UpdateResourceDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.UpdateResourceDefinitionRequest{
		ID:          req.ID,
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		APIScope:    req.APIScope,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
	}

	pbResp, err := h.resourceService.UpdateResourceDefinition(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 响应（时间字段转为 string）
	response.Success(c, dto.ToDefinitionResponse(pbResp.Definition))
}

// DeleteResourceDefinition 删除资源定义
// @Summary 删除资源定义
// @Description 删除指定的资源定义
// @Tags 资源定义管理
// @Accept json
// @Produce json
// @Param request body dto.DeleteResourceDefinitionRequest true "删除请求"
// @Success 200 {object} response.Response "操作成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/resource/definitions [delete]
func (h *ResourceHandler) DeleteResourceDefinition(c *gin.Context) {
	var req dto.DeleteResourceDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	// 转换为 service 请求结构
	serviceReq := &service.DeleteResourceDefinitionRequest{
		ID: req.ID,
	}

	result, err := h.resourceService.DeleteResourceDefinition(c.Request.Context(), serviceReq)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, result)
}
