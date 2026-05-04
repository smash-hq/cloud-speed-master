package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
	"github.com/cloud-speed/csm-service-resource/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ===== 通用辅助函数 =====

// buildLogger 构建带上下文的 logger
func buildLogger(ctx context.Context, fields ...zap.Field) *zap.Logger {
	return log.GetLogger().With(
		zap.String("user_id", csm_ctx.GetUserID(ctx)),
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
	).With(fields...)
}

// parseUUID 解析 UUID 字符串，失败返回 errorx 错误
func parseUUID(id, entityType string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, errorx.New(errorx.CodeInvalidParam, fmt.Sprintf("invalid %s ID format", entityType))
	}
	return parsed, nil
}

// findCategory 查找分类
func findCategory(id uuid.UUID) (*model.ResourceCategory, error) {
	var category model.ResourceCategory
	if err := global.CSMDB.First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(errorx.CodeNotFound, "category not found")
		}
		return nil, errorx.Wrap(errorx.CodeDatabaseError, "database query failed", err)
	}
	return &category, nil
}

// findDefinition 查找资源定义
func findDefinition(id uuid.UUID) (*model.ResourceDefinition, error) {
	var definition model.ResourceDefinition
	if err := global.CSMDB.First(&definition, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(errorx.CodeNotFound, "definition not found")
		}
		return nil, errorx.Wrap(errorx.CodeDatabaseError, "database query failed", err)
	}
	return &definition, nil
}

// ===== 资源分类服务 =====

// ResourceCategoryService 资源分类服务
type ResourceCategoryService struct {
}

// NewResourceCategoryService 创建资源分类服务实例
func NewResourceCategoryService() *ResourceCategoryService {
	return &ResourceCategoryService{}
}

// ListCategories 获取资源分类列表（一次性返回全部分类，包含资源定义）
func (s *ResourceCategoryService) ListCategories(ctx context.Context, req *dto.ListCategoriesRequest) (*dto.ListCategoriesResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	query := global.CSMDB.Model(&model.ResourceCategory{})

	// 条件过滤
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Code != "" {
		query = query.Where("code LIKE ?", "%"+req.Code+"%")
	}
	if req.SortOrder != nil {
		query = query.Where("sort_order = ?", *req.SortOrder)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Failed to count categories", zap.Error(err))
		return nil, err
	}

	// 使用 Preload 关联查询，一次性获取分类及其资源定义（不分页）
	var categories []model.ResourceCategory
	if err := query.Preload("ResourceDefinitions").
		Order("sort_order ASC").
		Find(&categories).Error; err != nil {
		logger.Error("Failed to list categories", zap.Error(err))
		return nil, err
	}

	// 构建带统计信息的分类列表
	categoryWithCount := make([]dto.CategoryWithCount, 0, len(categories))
	for _, cat := range categories {
		// 从预加载的 ResourceDefinitions 中直接获取数量和列表
		definitions := cat.ResourceDefinitions
		count := int32(len(definitions))

		categoryWithCount = append(categoryWithCount, dto.CategoryWithCount{
			ResourceCategory:    cat,
			DefinitionCount:     count,
			ResourceDefinitions: definitions,
		})
	}

	logger.Info("List categories successfully",
		zap.Int64("total", total),
		zap.Int("count", len(categoryWithCount)))

	return &dto.ListCategoriesResponse{
		Categories: categoryWithCount,
		Total:      total,
	}, nil
}

// GetCategory 获取单个分类详情
func (s *ResourceCategoryService) GetCategory(ctx context.Context, id string) (*model.ResourceCategory, error) {
	parsedID, err := parseUUID(id, "category")
	if err != nil {
		return nil, err
	}

	category, err := findCategory(parsedID)
	if err != nil {
		return nil, err
	}

	buildLogger(ctx, zap.String("category_id", id)).Info("Get category successfully")
	return category, nil
}

// CreateCategory 创建资源分类
func (s *ResourceCategoryService) CreateCategory(ctx context.Context, req *dto.CreateCategoryRequest) (*model.ResourceCategory, error) {
	if req.Name == "" || req.Code == "" || req.Type == "" {
		return nil, errorx.New(errorx.CodeInvalidParam, "name, code, and type are required")
	}

	category := model.ResourceCategory{
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
		Status:      1,
	}

	if err := global.CSMDB.Create(&category).Error; err != nil {
		return nil, errorx.Wrap(errorx.CodeInternalError, "failed to create category", err)
	}

	buildLogger(ctx, zap.Any("request", req)).Info("Category created successfully",
		zap.String("category_id", category.ID.String()))
	return &category, nil
}

// UpdateCategory 更新资源分类
func (s *ResourceCategoryService) UpdateCategory(ctx context.Context, id string, req *dto.UpdateCategoryRequest) (*model.ResourceCategory, error) {
	parsedID, err := parseUUID(id, "category")
	if err != nil {
		return nil, err
	}

	category, err := findCategory(parsedID)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		category.Name = req.Name
	}
	if req.Icon != "" {
		category.Icon = req.Icon
	}
	if req.Description != "" {
		category.Description = req.Description
	}
	if req.SortOrder != nil {
		category.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		category.Status = *req.Status
	}

	if err := global.CSMDB.Save(category).Error; err != nil {
		return nil, errorx.Wrap(errorx.CodeInternalError, "failed to update category", err)
	}

	buildLogger(ctx, zap.String("category_id", id)).Info("Category updated successfully")
	return category, nil
}

// DeleteCategory 删除资源分类
func (s *ResourceCategoryService) DeleteCategory(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id, "category")
	if err != nil {
		return err
	}

	category, err := findCategory(parsedID)
	if err != nil {
		return err
	}

	if err := global.CSMDB.Delete(category).Error; err != nil {
		return errorx.Wrap(errorx.CodeInternalError, "failed to delete category", err)
	}

	buildLogger(ctx, zap.String("category_id", id)).Info("Category deleted successfully")
	return nil
}

// ===== 资源定义服务 =====

// ResourceDefinitionService 资源定义服务
type ResourceDefinitionService struct {
}

// NewResourceDefinitionService 创建资源定义服务实例
func NewResourceDefinitionService() *ResourceDefinitionService {
	return &ResourceDefinitionService{}
}

// GetDefinition 获取单个资源定义详情
func (s *ResourceDefinitionService) GetDefinition(ctx context.Context, id string) (*dto.DefinitionWithCategory, error) {
	parsedID, err := parseUUID(id, "definition")
	if err != nil {
		return nil, err
	}

	definition, err := findDefinition(parsedID)
	if err != nil {
		return nil, err
	}

	categoryName := ""
	if category, err := findCategory(definition.CategoryID); err == nil {
		categoryName = category.Name
	}

	buildLogger(ctx, zap.String("definition_id", id)).Info("Get definition successfully")
	return &dto.DefinitionWithCategory{
		ResourceDefinition: *definition,
		CategoryName:       categoryName,
	}, nil
}

// CreateDefinition 创建资源定义
func (s *ResourceDefinitionService) CreateDefinition(ctx context.Context, req *dto.CreateDefinitionRequest) (*model.ResourceDefinition, error) {
	if req.Name == "" || req.Code == "" || req.Type == "" {
		return nil, errorx.New(errorx.CodeInvalidParam, "name, code, and type are required")
	}

	categoryID, err := parseUUID(req.CategoryID, "category")
	if err != nil {
		return nil, err
	}

	if _, err := findCategory(categoryID); err != nil {
		return nil, errorx.New(errorx.CodeNotFound, "category not found")
	}

	definition := model.ResourceDefinition{
		CategoryID:  categoryID,
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		APIScope:    req.APIScope,
		DBTableName: req.DBTableName,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
		Status:      1,
	}

	if err := global.CSMDB.Create(&definition).Error; err != nil {
		return nil, errorx.Wrap(errorx.CodeInternalError, "failed to create definition", err)
	}

	buildLogger(ctx, zap.Any("request", req)).Info("Definition created successfully",
		zap.String("definition_id", definition.ID.String()))
	return &definition, nil
}

// UpdateDefinition 更新资源定义
func (s *ResourceDefinitionService) UpdateDefinition(ctx context.Context, id string, req *dto.UpdateDefinitionRequest) (*model.ResourceDefinition, error) {
	parsedID, err := parseUUID(id, "definition")
	if err != nil {
		return nil, err
	}

	definition, err := findDefinition(parsedID)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		definition.Name = req.Name
	}
	if req.Icon != "" {
		definition.Icon = req.Icon
	}
	if req.Description != "" {
		definition.Description = req.Description
	}
	if req.APIScope != "" {
		definition.APIScope = req.APIScope
	}
	if req.FieldSchema != "" {
		definition.FieldSchema = req.FieldSchema
	}
	if req.SortOrder != nil {
		definition.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		definition.Status = *req.Status
	}

	if err := global.CSMDB.Save(definition).Error; err != nil {
		return nil, errorx.Wrap(errorx.CodeInternalError, "failed to update definition", err)
	}

	buildLogger(ctx, zap.String("definition_id", id)).Info("Definition updated successfully")
	return definition, nil
}

// DeleteDefinition 删除资源定义
func (s *ResourceDefinitionService) DeleteDefinition(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id, "definition")
	if err != nil {
		return err
	}

	definition, err := findDefinition(parsedID)
	if err != nil {
		return err
	}

	if err := global.CSMDB.Delete(definition).Error; err != nil {
		return errorx.Wrap(errorx.CodeInternalError, "failed to delete definition", err)
	}

	buildLogger(ctx, zap.String("definition_id", id)).Info("Definition deleted successfully")
	return nil
}

// ===== 用户已开通资源服务 =====

// UserResourceService 用户已开通资源服务
type UserResourceService struct {
	accountService *AccountService
}

// NewUserResourceService 创建用户已开通资源服务实例
func NewUserResourceService() *UserResourceService {
	return &UserResourceService{
		accountService: NewAccountService(),
	}
}

// ListUserResources 获取用户已开通资源列表（按分类分组）
func (s *UserResourceService) ListUserResources(ctx context.Context, req *dto.ListUserResourcesRequest) (*dto.ListCategoriesResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 优先使用 request 中的 user_id，如果没有则使用 context 中的
	queryUserID := req.UserID
	if queryUserID == "" {
		queryUserID = userID
	}

	// 1. 查询用户已开通的资源定义 ID 列表
	query := global.CSMDB.Model(&model.UserResource{}).
		Where("user_id = ? AND status = 1", queryUserID)

	// 如果指定了 ResourceDefID 过滤
	if req.ResourceDefID != "" {
		resourceDefID, err := uuid.Parse(req.ResourceDefID)
		if err != nil {
			return nil, errorx.New(errorx.CodeInvalidParam, "invalid resource definition ID format")
		}
		query = query.Where("resource_def_id = ?", resourceDefID)
	}

	var activatedDefIDs []uuid.UUID
	if err := query.Pluck("resource_def_id", &activatedDefIDs).Error; err != nil {
		logger.Error("Failed to query activated resource definition IDs", zap.Error(err))
		return nil, err
	}

	if len(activatedDefIDs) == 0 {
		return &dto.ListCategoriesResponse{
			Categories: []dto.CategoryWithCount{},
			Total:      0,
		}, nil
	}

	// 2. 查询所有资源分类及其定义（复用 ListCategories 的逻辑）
	categoryQuery := global.CSMDB.Model(&model.ResourceCategory{})

	// 如果指定了 CategoryID 过滤
	if req.CategoryID != "" {
		categoryID, err := uuid.Parse(req.CategoryID)
		if err != nil {
			return nil, errorx.New(errorx.CodeInvalidParam, "invalid category ID format")
		}
		categoryQuery = categoryQuery.Where("id = ?", categoryID)
	}

	var categories []model.ResourceCategory
	if err := categoryQuery.Preload("ResourceDefinitions", "id IN ?", activatedDefIDs).
		Order("sort_order ASC").
		Find(&categories).Error; err != nil {
		logger.Error("Failed to list categories", zap.Error(err))
		return nil, err
	}

	// 3. 构建结果：只包含有已开通资源定义的分类
	result := make([]dto.CategoryWithCount, 0, len(categories))
	for _, cat := range categories {
		// 过滤出已开通的资源定义
		activatedDefs := make([]model.ResourceDefinition, 0, len(cat.ResourceDefinitions))
		for _, def := range cat.ResourceDefinitions {
			for _, activatedID := range activatedDefIDs {
				if def.ID == activatedID {
					activatedDefs = append(activatedDefs, def)
					break
				}
			}
		}

		// 只添加有已开通资源的分类
		if len(activatedDefs) > 0 {
			result = append(result, dto.CategoryWithCount{
				ResourceCategory:    cat,
				DefinitionCount:     int32(len(activatedDefs)),
				ResourceDefinitions: activatedDefs,
			})
		}
	}

	logger.Info("List user resources successfully",
		zap.Int("category_count", len(result)),
		zap.Int("activated_def_count", len(activatedDefIDs)))

	return &dto.ListCategoriesResponse{
		Categories: result,
		Total:      int64(len(activatedDefIDs)),
	}, nil
}

// CheckUserResourceStatus 检查用户资源开通状态
func (s *UserResourceService) CheckUserResourceStatus(ctx context.Context, req *dto.CheckUserResourceStatusRequest) (*dto.CheckUserResourceStatusResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 优先使用 request 中的 user_id，如果没有则使用 context 中的
	queryUserID := req.UserID
	if queryUserID == "" {
		queryUserID = userID
	}

	// 验证资源定义 ID
	if req.ResourceDefID == "" {
		return nil, errorx.New(errorx.CodeInvalidParam, "resource_def_id is required")
	}

	resourceDefID, err := uuid.Parse(req.ResourceDefID)
	if err != nil {
		return nil, errorx.New(errorx.CodeInvalidParam, "invalid resource definition ID format")
	}

	// 查询用户资源开通状态
	var userResource model.UserResource
	if err := global.CSMDB.Where("user_id = ? AND resource_def_id = ?", queryUserID, resourceDefID).
		Preload("ResourceDefinition.Category").
		First(&userResource).Error; err != nil {
		// 如果找不到记录，说明未开通
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Info("User resource not activated",
				zap.String("user_id", queryUserID),
				zap.String("resource_def_id", req.ResourceDefID))
			return &dto.CheckUserResourceStatusResponse{
				IsActivated:  false,
				UserResource: nil,
			}, nil
		}
		logger.Error("Failed to check user resource status", zap.Error(err))
		return nil, err
	}

	// 构建响应
	response := &dto.CheckUserResourceStatusResponse{
		IsActivated:  userResource.Status == 1,
		UserResource: &userResource,
	}

	logger.Info("Check user resource status successfully",
		zap.Bool("is_activated", response.IsActivated),
		zap.String("resource_def_id", req.ResourceDefID))

	return response, nil
}

// ActivateUserResource 开通用户资源（支持关联云厂商账号）
func (s *UserResourceService) ActivateUserResource(ctx context.Context, req *dto.ActivateUserResourceRequest) (*model.UserResource, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 优先使用 request 中的 user_id，如果没有则使用 context 中的
	queryUserID := req.UserID
	if queryUserID == "" {
		queryUserID = userID
	}

	// 验证资源定义是否存在
	resourceDefID, err := uuid.Parse(req.ResourceDefID)
	if err != nil {
		return nil, errorx.New(errorx.CodeInvalidParam, "invalid resource definition ID format")
	}

	var definition model.ResourceDefinition
	if err := global.CSMDB.First(&definition, "id = ?", resourceDefID).Error; err != nil {
		logger.Error("Resource definition not found", zap.String("resource_def_id", req.ResourceDefID), zap.Error(err))
		return nil, errorx.New(errorx.CodeNotFound, "resource definition not found")
	}

	// 如果指定了云厂商账号，验证账号是否存在且可用
	var accountID *uuid.UUID
	if req.AccountID != "" {
		parsedAccountID, err := uuid.Parse(req.AccountID)
		if err != nil {
			return nil, errorx.New(errorx.CodeInvalidParam, "invalid account ID format")
		}

		var account model.CloudVendorAccount
		if err := global.CSMDB.First(&account, "id = ?", parsedAccountID).Error; err != nil {
			logger.Error("Cloud vendor account not found", zap.String("account_id", req.AccountID), zap.Error(err))
			return nil, errorx.New(errorx.CodeNotFound, "cloud vendor account not found")
		}

		// 检查账号是否属于当前用户
		if account.UserID != queryUserID {
			logger.Error("Account does not belong to current user", zap.String("account_id", req.AccountID), zap.String("owner", account.UserID))
			return nil, errorx.New(errorx.CodeForbidden, "account does not belong to current user")
		}

		// 检查账号状态
		if account.Status != "Enabled" || !account.Verified {
			logger.Error("Account is not available", zap.String("account_id", req.AccountID))
			return nil, errorx.New(errorx.CodeInvalidParam, "cloud vendor account is not available")
		}

		accountID = &parsedAccountID
	}

	// 检查是否已开通
	var existing model.UserResource
	if err := global.CSMDB.Where("user_id = ? AND resource_def_id = ?", queryUserID, resourceDefID).First(&existing).Error; err == nil {
		if existing.Status == 1 {
			logger.Info("Resource already activated", zap.String("user_id", queryUserID), zap.String("resource_def_id", req.ResourceDefID))
			return &existing, nil // 已经开通，直接返回
		}
		// 之前关闭过，重新启用
		existing.Status = 1
		now := time.Now().Unix()
		existing.ActivatedAt = &now
		existing.DeactivatedAt = nil
		if accountID != nil {
			existing.AccountID = accountID
		}
		if err := global.CSMDB.Save(&existing).Error; err != nil {
			logger.Error("Failed to reactivate resource", zap.Error(err))
			return nil, err
		}
		logger.Info("Resource reactivated successfully")
		return &existing, nil
	}

	// 开通新资源
	now := time.Now().Unix()
	userResource := model.UserResource{
		UserID:        queryUserID,
		ResourceDefID: resourceDefID,
		AccountID:     accountID,
		Status:        1,
		ActivatedAt:   &now,
	}

	if err := global.CSMDB.Create(&userResource).Error; err != nil {
		logger.Error("Failed to activate resource", zap.Error(err))
		return nil, err
	}

	logger.Info("Resource activated successfully",
		zap.String("user_id", queryUserID),
		zap.String("resource_def_id", resourceDefID.String()),
		zap.String("account_id", req.AccountID))

	return &userResource, nil
}

// DeactivateUserResource 关闭用户资源
func (s *UserResourceService) DeactivateUserResource(ctx context.Context, req *dto.DeactivateUserResourceRequest) error {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 优先使用 request 中的 user_id，如果没有则使用 context 中的
	queryUserID := req.UserID
	if queryUserID == "" {
		queryUserID = userID
	}

	resourceDefID, err := uuid.Parse(req.ResourceDefID)
	if err != nil {
		return errorx.New(errorx.CodeInvalidParam, "invalid resource definition ID format")
	}

	var userResource model.UserResource
	if err := global.CSMDB.Where("user_id = ? AND resource_def_id = ?", queryUserID, resourceDefID).First(&userResource).Error; err != nil {
		logger.Error("User resource not found", zap.Error(err))
		return errorx.New(errorx.CodeNotFound, "user resource not found")
	}

	// 更新状态为关闭
	userResource.Status = 0
	now := time.Now().Unix()
	userResource.DeactivatedAt = &now

	if err := global.CSMDB.Save(&userResource).Error; err != nil {
		logger.Error("Failed to deactivate resource", zap.Error(err))
		return err
	}

	logger.Info("Resource deactivated successfully",
		zap.String("user_id", queryUserID),
		zap.String("resource_def_id", req.ResourceDefID))

	return nil
}

// BatchActivateUserResources 批量开通用户资源
func (s *UserResourceService) BatchActivateUserResources(ctx context.Context, req *dto.BatchActivateUserResourcesRequest) (*dto.BatchActivateUserResourcesResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 优先使用 request 中的 user_id
	queryUserID := req.UserID
	if queryUserID == "" {
		queryUserID = userID
	}

	successCount := int32(0)
	failedIDs := make([]string, 0)
	message := "Batch activation completed"

	// 解析云厂商账号 ID（可选）
	if req.AccountID != "" {
		_, err := uuid.Parse(req.AccountID)
		if err != nil {
			return nil, errorx.New(errorx.CodeInvalidParam, "invalid account ID format")
		}
	}

	for _, resourceDefIDStr := range req.ResourceDefIDs {
		_, err := uuid.Parse(resourceDefIDStr)
		if err != nil {
			logger.Warn("Invalid resource definition ID", zap.String("id", resourceDefIDStr), zap.Error(err))
			failedIDs = append(failedIDs, resourceDefIDStr)
			continue
		}

		// 构造开通请求
		activateReq := &dto.ActivateUserResourceRequest{
			UserID:        queryUserID,
			ResourceDefID: resourceDefIDStr,
			AccountID:     req.AccountID,
		}

		_, err = s.ActivateUserResource(ctx, activateReq)
		if err != nil {
			logger.Warn("Failed to activate resource", zap.String("resource_def_id", resourceDefIDStr), zap.Error(err))
			failedIDs = append(failedIDs, resourceDefIDStr)
		} else {
			successCount++
		}
	}

	if len(failedIDs) > 0 {
		message = fmt.Sprintf("Successfully activated %d resources, %d failed", successCount, len(failedIDs))
	}

	logger.Info("Batch activation completed",
		zap.Int32("success_count", successCount),
		zap.Int("failed_count", len(failedIDs)))

	return &dto.BatchActivateUserResourcesResponse{
		SuccessCount: successCount,
		FailedIDs:    failedIDs,
		Message:      message,
	}, nil
}

// GetUserResourceStats 获取用户资源统计信息
func (s *UserResourceService) GetUserResourceStats(ctx context.Context, userID string) (*dto.UserResourceStats, error) {
	if userID == "" {
		userID = csm_ctx.GetUserID(ctx)
	}

	logger := log.GetLogger().With(zap.String("user_id", userID))

	// 统计总数
	var total int64
	if err := global.CSMDB.Model(&model.UserResource{}).Where("user_id = ? AND status = 1", userID).Count(&total).Error; err != nil {
		logger.Error("Failed to count user resources", zap.Error(err))
		return nil, err
	}

	// 按分类统计
	type CategoryStat struct {
		CategoryID   uuid.UUID `gorm:"column:category_id"`
		CategoryName string    `gorm:"column:category_name"`
		CategoryCode string    `gorm:"column:category_code"`
		Count        int64     `gorm:"column:count"`
	}

	var categoryStats []CategoryStat
	if err := global.CSMDB.Table("user_resource ur").
		Select("rd.category_id as category_id, rc.name as category_name, rc.code as category_code, COUNT(*) as count").
		Joins("JOIN resource_definition rd ON ur.resource_def_id = rd.id").
		Joins("JOIN resource_category rc ON rd.category_id = rc.id").
		Where("ur.user_id = ? AND ur.status = 1", userID).
		Group("rd.category_id, rc.name, rc.code").
		Scan(&categoryStats).Error; err != nil {
		logger.Warn("Failed to get category statistics", zap.Error(err))
	}

	stats := &dto.UserResourceStats{
		TotalActivated: total,
		CategoryStats:  make([]dto.CategoryStat, 0, len(categoryStats)),
	}

	for _, cs := range categoryStats {
		stats.CategoryStats = append(stats.CategoryStats, dto.CategoryStat{
			CategoryID:   cs.CategoryID,
			CategoryName: cs.CategoryName,
			CategoryCode: cs.CategoryCode,
			Count:        cs.Count,
		})
	}

	logger.Info("Get user resource stats successfully", zap.Int64("total", total))

	return stats, nil
}
