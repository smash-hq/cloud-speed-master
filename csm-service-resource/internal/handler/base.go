package handler

import (
	"context"

	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
	"github.com/cloud-speed/csm-service-resource/internal/model"
	"github.com/cloud-speed/csm-service-resource/internal/service"
	"go.uber.org/zap"
)

// ResourceHandler 资源服务处理器
type ResourceHandler struct {
	pb.UnimplementedResourceServiceServer
	categoryService     *service.ResourceCategoryService
	definitionService   *service.ResourceDefinitionService
	accountService      *service.AccountService
	userResourceService *service.UserResourceService
	deployService       *service.DeployService
}

// NewResourceHandler 创建资源服务处理器
func NewResourceHandler(deploySvc *service.DeployService) *ResourceHandler {
	return &ResourceHandler{
		categoryService:     service.NewResourceCategoryService(),
		definitionService:   service.NewResourceDefinitionService(),
		accountService:      service.NewAccountService(),
		userResourceService: service.NewUserResourceService(),
		deployService:       deploySvc,
	}
}

// newHeader 构建响应头（仅包含 RequestId）
func newHeader(ctx context.Context) *pb.ResponseHeader {
	return &pb.ResponseHeader{
		RequestId: csm_ctx.GetRequestID(ctx),
	}
}

// definitionToPB 将 ResourceDefinition 模型转换为 proto 消息
func definitionToPB(def model.ResourceDefinition, categoryName string, activated bool) *pb.ResourceDefinitionInfo {
	return &pb.ResourceDefinitionInfo{
		Id:           def.ID.String(),
		CategoryId:   def.CategoryID.String(),
		CategoryName: categoryName,
		Name:         def.Name,
		Code:         def.Code,
		Type:         def.Type,
		Icon:         def.Icon,
		Description:  def.Description,
		ApiScope:     def.APIScope,
		TableName:    def.DBTableName,
		FieldSchema:  def.FieldSchema,
		SortOrder:    def.SortOrder,
		Status:       def.Status,
		CreatedAt:    def.CreatedAt.Unix(),
		UpdatedAt:    def.UpdatedAt.Unix(),
		FieldCount:   0,
		Activated:    activated,
	}
}

// categoryToPB 将 CategoryWithCount 转换为 proto 消息，activatedIDs 标记已开通的资源定义
func categoryToPB(cat dto.CategoryWithCount, activatedIDs map[string]bool) *pb.ResourceCategoryInfo {
	definitions := make([]*pb.ResourceDefinitionInfo, 0, len(cat.ResourceDefinitions))
	for _, def := range cat.ResourceDefinitions {
		isActivated := activatedIDs[def.ID.String()]
		definitions = append(definitions, definitionToPB(def, cat.Name, isActivated))
	}

	return &pb.ResourceCategoryInfo{
		Id:                  cat.ID.String(),
		Name:                cat.Name,
		Code:                cat.Code,
		Type:                cat.Type,
		Icon:                cat.Icon,
		Description:         cat.Description,
		SortOrder:           cat.SortOrder,
		Status:              cat.Status,
		CreatedAt:           cat.CreatedAt.Unix(),
		UpdatedAt:           cat.UpdatedAt.Unix(),
		DefinitionCount:     cat.DefinitionCount,
		ResourceDefinitions: definitions,
	}
}

// categoriesToPBResponse 将分类列表转换为 proto 响应
func categoriesToPBResponse(ctx context.Context, categories []dto.CategoryWithCount, activatedIDs map[string]bool) *pb.ListResourceCategoriesResponse {
	result := make([]*pb.ResourceCategoryInfo, 0, len(categories))
	for _, cat := range categories {
		result = append(result, categoryToPB(cat, activatedIDs))
	}
	return &pb.ListResourceCategoriesResponse{
		Header:     newHeader(ctx),
		Categories: result,
	}
}

// buildUserResourceInfo 构建用户资源信息 proto 消息
func buildUserResourceInfo(ur *model.UserResource) *pb.UserResourceInfo {
	if ur == nil {
		return nil
	}
	var activatedAt, deactivatedAt int64
	if ur.ActivatedAt != nil {
		activatedAt = *ur.ActivatedAt
	}
	if ur.DeactivatedAt != nil {
		deactivatedAt = *ur.DeactivatedAt
	}
	return &pb.UserResourceInfo{
		Id:            ur.ID.String(),
		UserId:        ur.UserID,
		ResourceDefId: ur.ResourceDefID.String(),
		Status:        ur.Status,
		ActivatedAt:   activatedAt,
		DeactivatedAt: deactivatedAt,
		CreatedAt:     ur.CreatedAt.Unix(),
		UpdatedAt:     ur.UpdatedAt.Unix(),
	}
}

// getUserActivatedResourceIDs 获取用户已开通的资源定义 ID 集合
func (h *ResourceHandler) getUserActivatedResourceIDs(ctx context.Context, userID string) map[string]bool {
	if userID == "" {
		return nil
	}
	resp, err := h.userResourceService.ListUserResources(ctx, &dto.ListUserResourcesRequest{
		UserID: userID,
	})
	if err != nil {
		log.GetLogger().Warn("Failed to list user resources, will mark all as not activated", zap.Error(err))
		return nil
	}
	if resp == nil {
		return nil
	}
	activatedIDs := make(map[string]bool)
	for _, cat := range resp.Categories {
		for _, def := range cat.ResourceDefinitions {
			activatedIDs[def.ID.String()] = true
		}
	}
	return activatedIDs
}

// ===== 资源分类管理 =====

// ListResourceCategories 获取资源分类列表（一次性返回全部分类，包含资源定义）
func (h *ResourceHandler) ListResourceCategories(ctx context.Context, req *pb.ListResourceCategoriesRequest) (*pb.ListResourceCategoriesResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ListResourceCategories called")

	var statusPtr *int32
	if req.Status != 0 {
		statusPtr = new(req.Status)
	}

	resp, err := h.categoryService.ListCategories(ctx, &dto.ListCategoriesRequest{
		Type:   req.Type,
		Status: statusPtr,
	})
	if err != nil {
		logger.Error("ListCategories failed", zap.Error(err))
		return nil, err
	}

	// 获取用户已开通的资源定义 ID
	activatedIDs := h.getUserActivatedResourceIDs(ctx, csm_ctx.GetUserID(ctx))

	return categoriesToPBResponse(ctx, resp.Categories, activatedIDs), nil
}

// CreateResourceCategory 创建资源分类
func (h *ResourceHandler) CreateResourceCategory(ctx context.Context, req *pb.CreateResourceCategoryRequest) (*pb.CreateResourceCategoryResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("CreateResourceCategory called")

	svcReq := &dto.CreateCategoryRequest{
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
	}

	category, err := h.categoryService.CreateCategory(ctx, svcReq)
	if err != nil {
		logger.Error("CreateCategory failed", zap.Error(err))
		return nil, err
	}

	return &pb.CreateResourceCategoryResponse{
		Header: newHeader(ctx),
		Category: &pb.ResourceCategoryInfo{
			Id:          category.ID.String(),
			Name:        category.Name,
			Code:        category.Code,
			Type:        category.Type,
			Icon:        category.Icon,
			Description: category.Description,
			SortOrder:   category.SortOrder,
			Status:      category.Status,
			CreatedAt:   category.CreatedAt.Unix(),
			UpdatedAt:   category.UpdatedAt.Unix(),
		},
	}, nil
}

// UpdateResourceCategory 更新资源分类
func (h *ResourceHandler) UpdateResourceCategory(ctx context.Context, req *pb.UpdateResourceCategoryRequest) (*pb.UpdateResourceCategoryResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id), zap.Any("request", req))
	logger.Info("UpdateResourceCategory called")

	svcReq := &dto.UpdateCategoryRequest{
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   &req.SortOrder,
		Status:      &req.Status,
	}

	category, err := h.categoryService.UpdateCategory(ctx, req.Id, svcReq)
	if err != nil {
		logger.Error("UpdateCategory failed", zap.Error(err))
		return nil, err
	}

	return &pb.UpdateResourceCategoryResponse{
		Header: newHeader(ctx),
		Category: &pb.ResourceCategoryInfo{
			Id:          category.ID.String(),
			Name:        category.Name,
			Code:        category.Code,
			Type:        category.Type,
			Icon:        category.Icon,
			Description: category.Description,
			SortOrder:   category.SortOrder,
			Status:      category.Status,
			CreatedAt:   category.CreatedAt.Unix(),
			UpdatedAt:   category.UpdatedAt.Unix(),
		},
	}, nil
}

// DeleteResourceCategory 删除资源分类
func (h *ResourceHandler) DeleteResourceCategory(ctx context.Context, req *pb.DeleteResourceCategoryRequest) (*pb.DeleteResourceCategoryResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id))
	logger.Info("DeleteResourceCategory called")

	if err := h.categoryService.DeleteCategory(ctx, req.Id); err != nil {
		logger.Error("DeleteCategory failed", zap.Error(err))
		return nil, err
	}

	return &pb.DeleteResourceCategoryResponse{
		Header: newHeader(ctx),
	}, nil
}

// ===== 资源定义管理 =====

// CreateResourceDefinition 创建资源定义
func (h *ResourceHandler) CreateResourceDefinition(ctx context.Context, req *pb.CreateResourceDefinitionRequest) (*pb.CreateResourceDefinitionResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("CreateResourceDefinition called")

	svcReq := &dto.CreateDefinitionRequest{
		CategoryID:  req.CategoryId,
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		APIScope:    req.ApiScope,
		DBTableName: req.TableName,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
	}

	definition, err := h.definitionService.CreateDefinition(ctx, svcReq)
	if err != nil {
		logger.Error("CreateDefinition failed", zap.Error(err))
		return nil, err
	}

	return &pb.CreateResourceDefinitionResponse{
		Header: newHeader(ctx),
		Definition: &pb.ResourceDefinitionInfo{
			Id:          definition.ID.String(),
			CategoryId:  definition.CategoryID.String(),
			Name:        definition.Name,
			Code:        definition.Code,
			Type:        definition.Type,
			Icon:        definition.Icon,
			Description: definition.Description,
			ApiScope:    definition.APIScope,
			TableName:   definition.DBTableName,
			FieldSchema: definition.FieldSchema,
			SortOrder:   definition.SortOrder,
			Status:      definition.Status,
			CreatedAt:   definition.CreatedAt.Unix(),
			UpdatedAt:   definition.UpdatedAt.Unix(),
		},
	}, nil
}

// UpdateResourceDefinition 更新资源定义
func (h *ResourceHandler) UpdateResourceDefinition(ctx context.Context, req *pb.UpdateResourceDefinitionRequest) (*pb.UpdateResourceDefinitionResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id), zap.Any("request", req))
	logger.Info("UpdateResourceDefinition called")

	svcReq := &dto.UpdateDefinitionRequest{
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		APIScope:    req.ApiScope,
		FieldSchema: req.FieldSchema,
		SortOrder:   &req.SortOrder,
		Status:      &req.Status,
	}

	definition, err := h.definitionService.UpdateDefinition(ctx, req.Id, svcReq)
	if err != nil {
		logger.Error("UpdateDefinition failed", zap.Error(err))
		return nil, err
	}

	return &pb.UpdateResourceDefinitionResponse{
		Header: newHeader(ctx),
		Definition: &pb.ResourceDefinitionInfo{
			Id:          definition.ID.String(),
			CategoryId:  definition.CategoryID.String(),
			Name:        definition.Name,
			Code:        definition.Code,
			Type:        definition.Type,
			Icon:        definition.Icon,
			Description: definition.Description,
			ApiScope:    definition.APIScope,
			TableName:   definition.DBTableName,
			FieldSchema: definition.FieldSchema,
			SortOrder:   definition.SortOrder,
			Status:      definition.Status,
			CreatedAt:   definition.CreatedAt.Unix(),
			UpdatedAt:   definition.UpdatedAt.Unix(),
		},
	}, nil
}

// DeleteResourceDefinition 删除资源定义
func (h *ResourceHandler) DeleteResourceDefinition(ctx context.Context, req *pb.DeleteResourceDefinitionRequest) (*pb.DeleteResourceDefinitionResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id))
	logger.Info("DeleteResourceDefinition called")

	if err := h.definitionService.DeleteDefinition(ctx, req.Id); err != nil {
		logger.Error("DeleteDefinition failed", zap.Error(err))
		return nil, err
	}

	return &pb.DeleteResourceDefinitionResponse{
		Header: newHeader(ctx),
	}, nil
}

// ===== 用户已开通资源管理 =====

// ListUserResources 获取用户已开通资源列表（按分类分组，一次性返回全部）
func (h *ResourceHandler) ListUserResources(ctx context.Context, req *pb.ListUserResourcesRequest) (*pb.ListResourceCategoriesResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ListUserResources called")

	resp, err := h.userResourceService.ListUserResources(ctx, &dto.ListUserResourcesRequest{
		UserID:        req.UserId,
		ResourceDefID: req.ResourceDefId,
		CategoryID:    req.CategoryId,
	})
	if err != nil {
		logger.Error("ListUserResources failed", zap.Error(err))
		return nil, err
	}

	// 已开通资源全部标记为 activated: true
	activatedIDs := make(map[string]bool, len(resp.Categories))
	for _, cat := range resp.Categories {
		for _, def := range cat.ResourceDefinitions {
			activatedIDs[def.ID.String()] = true
		}
	}
	return categoriesToPBResponse(ctx, resp.Categories, activatedIDs), nil
}

// CheckUserResourceStatus 检查用户资源开通状态
func (h *ResourceHandler) CheckUserResourceStatus(ctx context.Context, req *pb.CheckUserResourceStatusRequest) (*pb.CheckUserResourceStatusResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("CheckUserResourceStatus called")

	if req.ResourceDefId == "" {
		logger.Error("ResourceDefId is required")
		return nil, errorx.InvalidParam("resource_def_id is required")
	}

	resp, err := h.userResourceService.CheckUserResourceStatus(ctx, &dto.CheckUserResourceStatusRequest{
		UserID:        req.UserId,
		ResourceDefID: req.ResourceDefId,
	})
	if err != nil {
		logger.Error("CheckUserResourceStatus failed", zap.Error(err))
		return nil, err
	}

	result := &pb.CheckUserResourceStatusResponse{
		Header:      newHeader(ctx),
		IsActivated: resp.IsActivated,
	}
	if resp.IsActivated && resp.UserResource != nil {
		result.UserResource = buildUserResourceInfo(resp.UserResource)
	}

	logger.Info("CheckUserResourceStatus completed",
		zap.Bool("is_activated", resp.IsActivated),
		zap.String("resource_def_id", req.ResourceDefId))

	return result, nil
}

// ActivateUserResource 开通用户资源
func (h *ResourceHandler) ActivateUserResource(ctx context.Context, req *pb.ActivateUserResourceRequest) (*pb.ActivateUserResourceResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ActivateUserResource called")

	userResource, err := h.userResourceService.ActivateUserResource(ctx, &dto.ActivateUserResourceRequest{
		UserID:        req.UserId,
		ResourceDefID: req.ResourceDefId,
	})
	if err != nil {
		logger.Error("ActivateUserResource failed", zap.Error(err))
		return nil, err
	}

	return &pb.ActivateUserResourceResponse{
		Header:       newHeader(ctx),
		UserResource: buildUserResourceInfo(userResource),
	}, nil
}

// DeactivateUserResource 关闭用户资源
func (h *ResourceHandler) DeactivateUserResource(ctx context.Context, req *pb.DeactivateUserResourceRequest) (*pb.DeactivateUserResourceResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("DeactivateUserResource called")

	if err := h.userResourceService.DeactivateUserResource(ctx, &dto.DeactivateUserResourceRequest{
		UserID:        req.UserId,
		ResourceDefID: req.ResourceDefId,
	}); err != nil {
		logger.Error("DeactivateUserResource failed", zap.Error(err))
		return nil, err
	}

	return &pb.DeactivateUserResourceResponse{
		Header: newHeader(ctx),
	}, nil
}

// BatchActivateUserResources 批量开通用户资源
func (h *ResourceHandler) BatchActivateUserResources(ctx context.Context, req *pb.BatchActivateUserResourcesRequest) (*pb.BatchActivateUserResourcesResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("BatchActivateUserResources called")

	resp, err := h.userResourceService.BatchActivateUserResources(ctx, &dto.BatchActivateUserResourcesRequest{
		UserID:         req.UserId,
		ResourceDefIDs: req.ResourceDefIds,
	})
	if err != nil {
		logger.Error("BatchActivateUserResources failed", zap.Error(err))
		return nil, err
	}

	return &pb.BatchActivateUserResourcesResponse{
		Header:       newHeader(ctx),
		SuccessCount: resp.SuccessCount,
		FailedIds:    resp.FailedIDs,
		Message:      resp.Message,
	}, nil
}

// GetUserResourceStats 获取用户资源统计信息
func (h *ResourceHandler) GetUserResourceStats(ctx context.Context, req *pb.GetUserResourceStatsRequest) (*pb.GetUserResourceStatsResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("GetUserResourceStats called")

	// 从 context 中获取用户 ID
	userID := csm_ctx.GetUserID(ctx)
	if userID == "" {
		logger.Error("User ID not found in context")
		return nil, errorx.ErrUnauthorized
	}

	// 调用 service 层
	stats, err := h.userResourceService.GetUserResourceStats(ctx, userID)
	if err != nil {
		logger.Error("GetUserResourceStats failed", zap.Error(err))
		return nil, err
	}

	// 转换为 proto 消息
	categoryStats := make([]*pb.CategoryStatInfo, 0, len(stats.CategoryStats))
	for _, cs := range stats.CategoryStats {
		categoryStats = append(categoryStats, &pb.CategoryStatInfo{
			CategoryId:   cs.CategoryID.String(),
			CategoryName: cs.CategoryName,
			CategoryCode: "", // TODO: 如果需要，可以从 service 层返回 category_code
			Count:        cs.Count,
		})
	}

	return &pb.GetUserResourceStatsResponse{
		Header: newHeader(ctx),
		Stats: &pb.UserResourceStatsInfo{
			TotalActivated: stats.TotalActivated,
			CategoryStats:  categoryStats,
		},
	}, nil
}
