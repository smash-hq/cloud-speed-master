package service

import (
	"context"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
)

// ===== 资源分类管理请求结构 =====

// ListResourceCategoriesRequest 获取资源分类列表请求（一次性返回全部）
type ListResourceCategoriesRequest struct {
	Type   string
	Status int32
}

// CreateResourceCategoryRequest 创建资源分类请求
type CreateResourceCategoryRequest struct {
	Name        string
	Code        string
	Type        string
	Icon        string
	Description string
	SortOrder   int32
}

// UpdateResourceCategoryRequest 更新资源分类请求
type UpdateResourceCategoryRequest struct {
	ID          string
	Name        string
	Icon        string
	Description string
	SortOrder   int32
	Status      int32
}

// DeleteResourceCategoryRequest 删除资源分类请求
type DeleteResourceCategoryRequest struct {
	ID string
}

// ===== 资源定义管理请求结构 =====

// CreateResourceDefinitionRequest 创建资源定义请求
type CreateResourceDefinitionRequest struct {
	CategoryID  string
	Name        string
	Code        string
	Type        string // 资源类型（使用字符串，如："cdn"、"dns"、"oss_minio"、"nas"、"ecs"、"rds"）
	Icon        string
	Description string
	APIScope    string
	TableName   string
	FieldSchema string
	SortOrder   int32
}

// UpdateResourceDefinitionRequest 更新资源定义请求
type UpdateResourceDefinitionRequest struct {
	ID          string
	Name        string
	Icon        string
	Description string
	APIScope    string
	FieldSchema string
	SortOrder   int32
	Status      int32
}

// DeleteResourceDefinitionRequest 删除资源定义请求
type DeleteResourceDefinitionRequest struct {
	ID string
}

// ResourceService 资源服务
type ResourceService struct {
	timeout time.Duration
}

// NewResourceService 创建资源服务
func NewResourceService() *ResourceService {
	return &ResourceService{
		timeout: 30 * time.Second,
	}
}

func (s *ResourceService) getClients() *client.Clients { return client.GetClients() }
func (s *ResourceService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// ===== 资源分类管理方法 =====

// ListResourceCategories 获取资源分类列表（一次性返回全部）
func (s *ResourceService) ListResourceCategories(ctx context.Context, req *ListResourceCategoriesRequest) (*pb.ListResourceCategoriesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.ListResourceCategories(ctx, &pb.ListResourceCategoriesRequest{
		Type:   req.Type,
		Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateResourceCategory 创建资源分类
func (s *ResourceService) CreateResourceCategory(ctx context.Context, req *CreateResourceCategoryRequest) (*pb.CreateResourceCategoryResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.CreateResourceCategory(ctx, &pb.CreateResourceCategoryRequest{
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateResourceCategory 更新资源分类
func (s *ResourceService) UpdateResourceCategory(ctx context.Context, req *UpdateResourceCategoryRequest) (*pb.UpdateResourceCategoryResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.UpdateResourceCategory(ctx, &pb.UpdateResourceCategoryRequest{
		Id:          req.ID,
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteResourceCategory 删除资源分类
func (s *ResourceService) DeleteResourceCategory(ctx context.Context, req *DeleteResourceCategoryRequest) (*pb.DeleteResourceCategoryResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.DeleteResourceCategory(ctx, &pb.DeleteResourceCategoryRequest{
		Id: req.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ===== 资源定义管理方法 =====

// CreateResourceDefinition 创建资源定义
func (s *ResourceService) CreateResourceDefinition(ctx context.Context, req *CreateResourceDefinitionRequest) (*pb.CreateResourceDefinitionResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.CreateResourceDefinition(ctx, &pb.CreateResourceDefinitionRequest{
		CategoryId:  req.CategoryID,
		Name:        req.Name,
		Code:        req.Code,
		Type:        req.Type,
		Icon:        req.Icon,
		Description: req.Description,
		ApiScope:    req.APIScope,
		TableName:   req.TableName,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateResourceDefinition 更新资源定义
func (s *ResourceService) UpdateResourceDefinition(ctx context.Context, req *UpdateResourceDefinitionRequest) (*pb.UpdateResourceDefinitionResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.UpdateResourceDefinition(ctx, &pb.UpdateResourceDefinitionRequest{
		Id:          req.ID,
		Name:        req.Name,
		Icon:        req.Icon,
		Description: req.Description,
		ApiScope:    req.APIScope,
		FieldSchema: req.FieldSchema,
		SortOrder:   req.SortOrder,
		Status:      req.Status,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteResourceDefinition 删除资源定义
func (s *ResourceService) DeleteResourceDefinition(ctx context.Context, req *DeleteResourceDefinitionRequest) (*pb.DeleteResourceDefinitionResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.DeleteResourceDefinition(ctx, &pb.DeleteResourceDefinitionRequest{
		Id: req.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ===== 用户已开通资源管理 =====

// ActivateUserResourceRequest 开通用户资源请求
type ActivateUserResourceRequest struct {
	UserID        string
	ResourceDefID string
}

// DeactivateUserResourceRequest 关闭用户资源请求
type DeactivateUserResourceRequest struct {
	UserID        string
	ResourceDefID string
}

// BatchActivateUserResourcesRequest 批量开通用户资源请求
type BatchActivateUserResourcesRequest struct {
	UserID         string
	ResourceDefIDs []string
}

// ActivateUserResource 开通用户资源
func (s *ResourceService) ActivateUserResource(ctx context.Context, req *ActivateUserResourceRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().ResourceService.ActivateUserResource(ctx, &pb.ActivateUserResourceRequest{
		UserId:        req.UserID,
		ResourceDefId: req.ResourceDefID,
	})
	if err != nil {
		return err
	}
	return nil
}

// DeactivateUserResource 关闭用户资源
func (s *ResourceService) DeactivateUserResource(ctx context.Context, req *DeactivateUserResourceRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().ResourceService.DeactivateUserResource(ctx, &pb.DeactivateUserResourceRequest{
		UserId:        req.UserID,
		ResourceDefId: req.ResourceDefID,
	})
	if err != nil {
		return err
	}
	return nil
}

// BatchActivateUserResources 批量开通用户资源
func (s *ResourceService) BatchActivateUserResources(ctx context.Context, req *BatchActivateUserResourcesRequest) (*pb.BatchActivateUserResourcesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.BatchActivateUserResources(ctx, &pb.BatchActivateUserResourcesRequest{
		UserId:         req.UserID,
		ResourceDefIds: req.ResourceDefIDs,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Operation 资源操作
func (s *ResourceService) Operation(ctx context.Context, req *pb.ExecuteResourceTaskRequest) (*pb.ExecuteResourceTaskResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.ExecuteResourceTask(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
