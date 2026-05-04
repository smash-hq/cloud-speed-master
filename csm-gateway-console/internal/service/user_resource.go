package service

import (
	"context"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
)

// UserResourceService 用户已开通资源服务
type UserResourceService struct {
	timeout time.Duration
}

// NewUserResourceService 创建用户已开通资源服务实例
func NewUserResourceService() *UserResourceService {
	return &UserResourceService{
		timeout: 30 * time.Second,
	}
}

// ListUserResources 获取用户已开通资源列表
func (s *UserResourceService) ListUserResources(ctx context.Context, req *dto.ListUserResourcesRequest) (*pb.ListResourceCategoriesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.ListUserResources(ctx, &pb.ListUserResourcesRequest{
		ResourceDefId: req.ResourceDefID,
		CategoryId:    req.CategoryID,
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ActivateUserResource 开通用户资源
func (s *UserResourceService) ActivateUserResource(ctx context.Context, req *dto.ActivateUserResourceRequest) (*dto.UserResourceResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.ActivateUserResource(ctx, &pb.ActivateUserResourceRequest{
		ResourceDefId: req.ResourceDefID,
	})
	if err != nil {
		return nil, err
	}

	ur := resp.UserResource
	return &dto.UserResourceResponse{
		ResourceDefID: ur.ResourceDefId,
		Status:        ur.Status,
		ActivatedAt:   formatTimestamp(ur.ActivatedAt),
		DeactivatedAt: formatTimestamp(ur.DeactivatedAt),
		CreatedAt:     formatTimestamp(ur.CreatedAt),
		UpdatedAt:     formatTimestamp(ur.UpdatedAt),
	}, nil
}

// DeactivateUserResource 关闭用户资源
func (s *UserResourceService) DeactivateUserResource(ctx context.Context, req *dto.DeactivateUserResourceRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().ResourceService.DeactivateUserResource(ctx, &pb.DeactivateUserResourceRequest{
		ResourceDefId: req.ResourceDefID,
	})
	if err != nil {
		return err
	}

	return nil
}

// BatchActivateUserResources 批量开通用户资源
func (s *UserResourceService) BatchActivateUserResources(ctx context.Context, req *dto.BatchActivateUserResourcesRequest) (*dto.BatchActivateUserResourcesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.BatchActivateUserResources(ctx, &pb.BatchActivateUserResourcesRequest{
		ResourceDefIds: req.ResourceDefIDs,
	})
	if err != nil {
		return nil, err
	}

	return &dto.BatchActivateUserResourcesResponse{
		SuccessCount: resp.SuccessCount,
		FailedIDs:    resp.FailedIds,
		Message:      resp.Message,
	}, nil
}

// GetUserResourceStats 获取用户资源统计信息
func (s *UserResourceService) GetUserResourceStats(ctx context.Context) (*dto.UserResourceStatsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.GetUserResourceStats(ctx, &pb.GetUserResourceStatsRequest{})
	if err != nil {
		return nil, err
	}

	// 转换为响应 DTO
	categoryStats := make([]dto.CategoryStatResponse, 0, len(resp.Stats.CategoryStats))
	for _, stat := range resp.Stats.CategoryStats {
		categoryStats = append(categoryStats, dto.CategoryStatResponse{
			CategoryID:   stat.CategoryId,
			CategoryName: stat.CategoryName,
			Count:        stat.Count,
		})
	}

	return &dto.UserResourceStatsResponse{
		TotalActivated: resp.Stats.TotalActivated,
		CategoryStats:  categoryStats,
	}, nil
}

// CheckUserResourceStatus 检查用户资源开通状态
func (s *UserResourceService) CheckUserResourceStatus(ctx context.Context, req *dto.CheckUserResourceStatusRequest) (*dto.CheckUserResourceStatusResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.CheckUserResourceStatus(ctx, &pb.CheckUserResourceStatusRequest{
		ResourceDefId: req.ResourceDefID,
	})
	if err != nil {
		return nil, err
	}

	result := &dto.CheckUserResourceStatusResponse{
		IsActivated: resp.IsActivated,
	}

	// 如果已开通，填充用户资源信息
	if resp.IsActivated && resp.UserResource != nil {
		ur := resp.UserResource
		result.UserResource = &dto.UserResourceResponse{
			ResourceDefID: ur.ResourceDefId,
			Status:        ur.Status,
			ActivatedAt:   formatTimestamp(ur.ActivatedAt),
			DeactivatedAt: formatTimestamp(ur.DeactivatedAt),
			CreatedAt:     formatTimestamp(ur.CreatedAt),
			UpdatedAt:     formatTimestamp(ur.UpdatedAt),
		}
	}

	return result, nil
}

// ===== 辅助方法 =====

func (s *UserResourceService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 30*time.Second)
}

func (s *UserResourceService) getClients() *client.Clients {
	return client.GetClients()
}

// formatTimestamp 将 Unix 时间戳转换为格式化时间字符串 (yyyy-MM-dd HH:mm:ss)
func formatTimestamp(timestamp int64) string {
	if timestamp == 0 {
		return ""
	}
	return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
}
