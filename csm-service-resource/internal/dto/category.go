package dto

import (
	"github.com/google/uuid"

	"github.com/cloud-speed/csm-service-resource/internal/model"
)

// ===== 资源分类相关 =====

// ListCategoriesRequest 获取资源分类列表请求（一次性返回全部）
type ListCategoriesRequest struct {
	Type      string `json:"type"` // 资源大类类型（如：network、storage、compute、database）
	Status    *int32 `json:"status"`
	Name      string `json:"name"`      // 按名称模糊搜索
	Code      string `json:"code"`      // 按编码模糊搜索
	SortOrder *int32 `json:"sortOrder"` // 按排序值过滤
}

// ListCategoriesResponse 获取资源分类列表响应
type ListCategoriesResponse struct {
	Categories []CategoryWithCount `json:"categories"`
	Total      int64               `json:"total"`
}

// CategoryWithCount 带统计信息的分类
type CategoryWithCount struct {
	model.ResourceCategory
	DefinitionCount     int32                      `json:"definitionCount"`
	ResourceDefinitions []model.ResourceDefinition `json:"resourceDefinitions"` // 关联的资源定义列表
}

// CreateCategoryRequest 创建资源分类请求
type CreateCategoryRequest struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Type        string `json:"type"` // 资源大类类型（如：network、storage、compute、database）
	Icon        string `json:"icon"`
	Description string `json:"description"`
	SortOrder   int32  `json:"sortOrder"`
}

// UpdateCategoryRequest 更新资源分类请求
type UpdateCategoryRequest struct {
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	SortOrder   *int32 `json:"sortOrder"`
	Status      *int32 `json:"status"`
}

// ===== 资源定义相关 =====

// DefinitionWithCategory 带分类名称的定义
type DefinitionWithCategory struct {
	model.ResourceDefinition
	CategoryName string `json:"categoryName"`
}

// CreateDefinitionRequest 创建资源定义请求
type CreateDefinitionRequest struct {
	CategoryID  string `json:"categoryId"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Type        string `json:"type"` // 资源类型（使用字符串，如："cdn"、"dns"、"oss_minio"、"nas"、"ecs"、"rds"）
	Icon        string `json:"icon"`
	Description string `json:"description"`
	APIScope    string `json:"apiScope"`
	DBTableName string `json:"dbTableName"`
	FieldSchema string `json:"fieldSchema"`
	SortOrder   int32  `json:"sortOrder"`
}

// UpdateDefinitionRequest 更新资源定义请求
type UpdateDefinitionRequest struct {
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	APIScope    string `json:"apiScope"`
	FieldSchema string `json:"fieldSchema"`
	SortOrder   *int32 `json:"sortOrder"`
	Status      *int32 `json:"status"`
}

// ===== 用户已开通资源相关 =====

// ListUserResourcesRequest 获取用户已开通资源列表请求
type ListUserResourcesRequest struct {
	UserID        string `json:"userId"`        // 用户 ID（从 context 获取，此字段可选）
	ResourceDefID string `json:"resourceDefId"` // 按资源定义 ID 过滤
	CategoryID    string `json:"categoryId"`    // 按分类 ID 过滤
}

// CheckUserResourceStatusRequest 检查用户资源开通状态请求
type CheckUserResourceStatusRequest struct {
	UserID        string `json:"userId"`        // 用户 ID（从 context 获取，此字段可选）
	ResourceDefID string `json:"resourceDefId"` // 资源定义 ID（必填）
}

// CheckUserResourceStatusResponse 检查用户资源开通状态响应
type CheckUserResourceStatusResponse struct {
	IsActivated  bool                `json:"isActivated"`  // 是否已开通
	UserResource *model.UserResource `json:"userResource"` // 用户资源信息（如果已开通）
}

// ListUserResourcesResponse 获取用户已开通资源列表响应（按分类分组）
type ListUserResourcesResponse struct {
	Categories []UserResourceCategory `json:"categories"`
	Total      int64                  `json:"total"` // 总资源数
}

// UserResourceCategory 用户资源分类（带已开通资源列表）- 结构与 CategoryWithCount 类似
type UserResourceCategory struct {
	model.ResourceCategory
	ResourceCount int64                    `json:"resourceCount"` // 该分类下的资源数量
	UserResources []UserResourceWithDetail `json:"userResources"` // 该分类下的已开通资源列表
}

// UserResourceWithDetail 带详情的用户资源
type UserResourceWithDetail struct {
	model.UserResource
	CategoryID   uuid.UUID `json:"categoryId"`
	CategoryName string    `json:"categoryName"`
	CategoryCode string    `json:"categoryCode"`
	ResourceName string    `json:"resourceName"`
	ResourceCode string    `json:"resourceCode"`
	ResourceIcon string    `json:"resourceIcon"`
}

// ActivateUserResourceRequest 开通用户资源请求
type ActivateUserResourceRequest struct {
	UserID        string `json:"userId"`
	ResourceDefID string `json:"resourceDefId"`
	AccountID     string `json:"accountId"` // 关联的云厂商账号 ID（可选）
}

// DeactivateUserResourceRequest 关闭用户资源请求
type DeactivateUserResourceRequest struct {
	UserID        string `json:"userId"`
	ResourceDefID string `json:"resourceDefId"`
}

// BatchActivateUserResourcesRequest 批量开通用户资源请求
type BatchActivateUserResourcesRequest struct {
	UserID         string   `json:"userId"`
	ResourceDefIDs []string `json:"resourceDefIds"`
	AccountID      string   `json:"accountId"` // 关联的云厂商账号 ID（可选，批量开通时使用同一个账号）
}

// UserResourceStats 用户资源统计信息
type UserResourceStats struct {
	TotalActivated int64          `json:"totalActivated"` // 已开通资源总数
	CategoryStats  []CategoryStat `json:"categoryStats"`  // 按分类统计
}

// CategoryStat 分类统计
type CategoryStat struct {
	CategoryID   uuid.UUID `json:"categoryId"`
	CategoryName string    `json:"categoryName"`
	CategoryCode string    `json:"categoryCode"`
	Count        int64     `json:"count"`
}

// BatchActivateUserResourcesResponse 批量开通用户资源响应
type BatchActivateUserResourcesResponse struct {
	SuccessCount int32    `json:"successCount"`
	FailedIDs    []string `json:"failedIds"`
	Message      string   `json:"message"`
}
