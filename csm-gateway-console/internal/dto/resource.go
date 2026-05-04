package dto

import (
	"csm-common/enums"
	"csm-common/log"
	"csm-protocol/pb"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"
)

// ===== 资源分类管理 DTO =====

// ListResourceCategoriesRequest 获取资源分类列表请求（一次性返回全部）
type ListResourceCategoriesRequest struct {
	Type   string `json:"type" form:"type"`     // 资源分类类型（如：network、storage、compute、database）
	Status int32  `json:"status" form:"status"` // 状态 (0-禁用，1-启用)
}

// CreateResourceCategoryRequest 创建资源分类请求
type CreateResourceCategoryRequest struct {
	Name        string `json:"name" binding:"required"` // 分类名称
	Code        string `json:"code" binding:"required"` // 分类编码
	Type        string `json:"type" binding:"required"` // 资源分类类型（如：network、storage、compute、database）
	Icon        string `json:"icon"`                    // 图标 URL
	Description string `json:"description"`             // 分类描述
	SortOrder   int32  `json:"sortOrder"`               // 排序顺序
}

// UpdateResourceCategoryRequest 更新资源分类请求
type UpdateResourceCategoryRequest struct {
	ID          string `json:"id" uri:"id" binding:"required"` // 分类 ID
	Name        string `json:"name"`                           // 分类名称
	Icon        string `json:"icon"`                           // 图标 URL
	Description string `json:"description"`                    // 分类描述
	SortOrder   int32  `json:"sortOrder"`                      // 排序顺序
	Status      int32  `json:"status"`                         // 状态 (0-禁用，1-启用)
}

// DeleteResourceCategoryRequest 删除资源分类请求
type DeleteResourceCategoryRequest struct {
	ID string `json:"id" uri:"id" binding:"required"` // 分类 ID
}

// ResourceCategoryResponse 资源分类响应（时间字段使用 string）
type ResourceCategoryResponse struct {
	ID                  string                       `json:"id"`
	Name                string                       `json:"name"`
	Code                string                       `json:"code"`
	Type                string                       `json:"type"` // 资源大类类型（如：network、storage、compute、database）
	Icon                string                       `json:"icon"`
	Description         string                       `json:"description"`
	SortOrder           int32                        `json:"sortOrder"`
	Status              int32                        `json:"status"`
	DefinitionCount     int32                        `json:"definitionCount"`
	ResourceDefinitions []ResourceDefinitionResponse `json:"resourceDefinitions"` // 关联的资源定义列表（子类）
}

// ===== 资源定义管理 DTO =====

// CreateResourceDefinitionRequest 创建资源定义请求
type CreateResourceDefinitionRequest struct {
	CategoryID  string `json:"categoryId" binding:"required"` // 所属分类 ID
	Name        string `json:"name" binding:"required"`       // 资源名称
	Code        string `json:"code" binding:"required"`       // 资源编码
	Type        string `json:"type" binding:"required"`       // 资源类型（使用字符串，如："cdn"、"dns"、"oss_minio"、"nas"、"ecs"、"rds"）
	Icon        string `json:"icon"`                          // 图标 URL
	Description string `json:"description"`                   // 资源描述
	APIScope    string `json:"apiScope"`                      // 对应的 gRPC 接口范围
	TableName   string `json:"tableName"`                     // 底层物理表名
	FieldSchema string `json:"fieldSchema"`                   // 字段 Schema 定义（JSON）
	SortOrder   int32  `json:"sortOrder"`                     // 排序顺序
}

// UpdateResourceDefinitionRequest 更新资源定义请求
type UpdateResourceDefinitionRequest struct {
	ID          string `json:"id" uri:"id" binding:"required"` // 资源定义 ID
	Name        string `json:"name"`                           // 资源名称
	Icon        string `json:"icon"`                           // 图标 URL
	Description string `json:"description"`                    // 资源描述
	APIScope    string `json:"apiScope"`                       // 对应的 gRPC 接口范围
	FieldSchema string `json:"fieldSchema"`                    // 字段 Schema 定义（JSON）
	SortOrder   int32  `json:"sortOrder"`                      // 排序顺序
	Status      int32  `json:"status"`                         // 状态 (0-禁用，1-启用)
}

// DeleteResourceDefinitionRequest 删除资源定义请求
type DeleteResourceDefinitionRequest struct {
	ID string `json:"id" uri:"id" binding:"required"` // 资源定义 ID
}

// ResourceDefinitionResponse 资源定义响应（时间字段使用 string）
type ResourceDefinitionResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Type        string `json:"type"` // 资源类型（使用字符串，如："cdn"、"dns"、"oss_minio"、"nas"、"ecs"、"rds"）
	Icon        string `json:"icon"`
	Description string `json:"description"`
	FieldSchema string `json:"fieldSchema"`
	SortOrder   int32  `json:"sortOrder"`
	Status      int32  `json:"status"`
	FieldCount  int32  `json:"fieldCount"`
	Activated   bool   `json:"activated"`
}

// ToCategoryResponse 将 pb.ResourceCategoryInfo 转换为响应结构体
func ToCategoryResponse(category *pb.ResourceCategoryInfo) *ResourceCategoryResponse {
	if category == nil {
		return &ResourceCategoryResponse{}
	}

	// 转换资源定义列表
	definitions := make([]ResourceDefinitionResponse, 0, len(category.ResourceDefinitions))
	for _, def := range category.ResourceDefinitions {
		definitions = append(definitions, *ToDefinitionResponse(def))
	}

	return &ResourceCategoryResponse{
		ID:                  category.Id,
		Name:                category.Name,
		Code:                category.Code,
		Type:                category.Type,
		Icon:                category.Icon,
		Description:         category.Description,
		SortOrder:           category.SortOrder,
		Status:              category.Status,
		DefinitionCount:     category.DefinitionCount,
		ResourceDefinitions: definitions,
	}
}

// ToDefinitionResponse 将 pb.ResourceDefinitionInfo 转换为响应结构体
func ToDefinitionResponse(definition *pb.ResourceDefinitionInfo) *ResourceDefinitionResponse {
	if definition == nil {
		return &ResourceDefinitionResponse{}
	}
	return &ResourceDefinitionResponse{
		ID:          definition.Id,
		Name:        definition.Name,
		Code:        definition.Code,
		Type:        definition.Type,
		Icon:        definition.Icon,
		Description: definition.Description,
		FieldSchema: definition.FieldSchema,
		SortOrder:   definition.SortOrder,
		Status:      definition.Status,
		FieldCount:  definition.FieldCount,
		Activated:   definition.Activated,
	}
}

// ===== 用户已开通资源管理 DTO =====

// ListUserResourcesRequest 获取用户已开通资源列表请求
type ListUserResourcesRequest struct {
	ResourceDefID string `json:"resourceDefId" form:"resourceDefId"` // 按资源定义 ID 过滤
	CategoryID    string `json:"categoryId" form:"categoryId"`       // 按分类 ID 过滤
}

// CheckUserResourceStatusRequest 检查用户资源开通状态请求
type CheckUserResourceStatusRequest struct {
	ResourceDefID string `json:"resourceDefId" binding:"required" form:"resourceDefId"` // 资源定义 ID（必填）
}

// CheckUserResourceStatusResponse 检查用户资源开通状态响应
type CheckUserResourceStatusResponse struct {
	IsActivated  bool                  `json:"isActivated"`            // 是否已开通
	UserResource *UserResourceResponse `json:"userResource,omitempty"` // 用户资源信息（如果已开通）
}

// UserResourceCategoryResponse 用户资源分类响应（按分类分组）
type UserResourceCategoryResponse struct {
	Id                  string                 `json:"id"`
	Name                string                 `json:"name"`
	Code                string                 `json:"code"`
	Icon                string                 `json:"icon"`
	Count               int64                  `json:"count"`
	ResourceDefinitions []UserResourceResponse `json:"resourceDefinitions"`
}

// ListUserResourcesGroupedResponse 按分类分组的用户资源列表响应
type ListUserResourcesGroupedResponse struct {
	Categories []UserResourceCategoryResponse `json:"categories"`
	Total      int64                          `json:"total"` // 总资源数
}

// ActivateUserResourceRequest 开通用户资源请求
type ActivateUserResourceRequest struct {
	ResourceDefID string `json:"resourceDefId" binding:"required"` // 资源定义 ID
	AccountID     string `json:"accountId"`                        // 关联的云厂商账号 ID（可选）
}

// DeactivateUserResourceRequest 关闭用户资源请求
type DeactivateUserResourceRequest struct {
	ResourceDefID string `json:"resourceDefId" binding:"required"` // 资源定义 ID
}

// BatchActivateUserResourcesRequest 批量开通用户资源请求
type BatchActivateUserResourcesRequest struct {
	ResourceDefIDs []string `json:"resourceDefIds" binding:"required,min=1"` // 资源定义 ID 列表
	AccountID      string   `json:"accountId"`                               // 关联的云厂商账号 ID（可选，批量开通时使用同一个账号）
}

// BatchActivateUserResourcesResponse 批量开通用户资源响应
type BatchActivateUserResourcesResponse struct {
	SuccessCount int32    `json:"successCount"` // 成功开通的数量
	FailedIDs    []string `json:"failedIds"`    // 失败的 ID 列表
	Message      string   `json:"message"`      // 结果描述
}

// UserResourceResponse 用户已开通资源响应
type UserResourceResponse struct {
	Name          string `json:"name,omitempty"`
	Code          string `json:"code,omitempty"`
	Icon          string `json:"icon,omitempty"`
	ResourceDefID string `json:"resourceDefId"`
	AccountID     string `json:"accountId,omitempty"` // 关联的云厂商账号 ID（可选）
	Status        int32  `json:"status"`
	ActivatedAt   string `json:"activatedAt"`
	DeactivatedAt string `json:"deactivatedAt"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`

	// 资源详情（WithDetail=true 时返回）
	CategoryID   string `json:"categoryId,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
	CategoryCode string `json:"categoryCode,omitempty"`
}

// ListUserResourcesResponse 获取用户已开通资源列表响应
type ListUserResourcesResponse struct {
	UserResources []UserResourceResponse `json:"userResources"`
	Total         int64                  `json:"total"`
}

// UserResourceStatsResponse 用户资源统计响应
type UserResourceStatsResponse struct {
	TotalActivated int64                  `json:"totalActivated"` // 已开通资源总数
	CategoryStats  []CategoryStatResponse `json:"categoryStats"`  // 按分类统计
}

// CategoryStatResponse 分类统计响应
type CategoryStatResponse struct {
	CategoryID   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	Count        int64  `json:"count"`
}

// UserResourceWithDetail 带详情的用户资源
type UserResourceWithDetail struct {
	ID            string `json:"id"`
	UserID        string `json:"userId"`
	ResourceDefID string `json:"resourceDefId"`
	Status        int32  `json:"status"`
	ActivatedAt   string `json:"activatedAt"`
	DeactivatedAt string `json:"deactivatedAt"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	CategoryID    string `json:"categoryId"`
	CategoryName  string `json:"categoryName"`
	CategoryCode  string `json:"categoryCode"`
	ResourceName  string `json:"resourceName"`
	ResourceCode  string `json:"resourceCode"`
	ResourceIcon  string `json:"resourceIcon"`
}

type ResourceOperationRequest struct {
	UserID    string                `json:"userId"`
	Vendor    enums.CloudVendorType `json:"vendor"`
	Operation enums.Operation       `json:"operation"`
	AccountID string                `json:"accountId"`
	Params    map[string]any        `json:"params"`
}

func (r *ResourceOperationRequest) ToPbTask() *pb.ResourceTask {
	t := &pb.ResourceTask{
		UserId:    r.UserID,
		Vendor:    r.Vendor.String(),
		Operation: r.Operation.String(),
		AccountId: r.AccountID,
		Params:    mapToProtoAny(r.Params),
	}
	return t
}

// mapToProtoAny 将 map[string]any 转换为 *anypb.Any
func mapToProtoAny(m map[string]any) *anypb.Any {
	if m == nil {
		return nil
	}
	s, err := structpb.NewStruct(m)
	if err != nil {
		log.GetLogger().Error("convert map to structpb.Struct failed", zap.Error(err))
		return nil
	}
	mapAny, err := anypb.New(s)
	if err != nil {
		log.GetLogger().Error("create proto.Any from struct failed", zap.Error(err))
		return nil
	}
	return mapAny
}
