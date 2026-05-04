package service

import (
	"context"
	"time"

	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"go.uber.org/zap"
)

// RolePolicyService 角色策略关联服务
type RolePolicyService struct {
	timeout time.Duration
}

func NewRolePolicyService() *RolePolicyService {
	return &RolePolicyService{timeout: 15 * time.Second}
}

func (s *RolePolicyService) getClients() *client.Clients {
	return client.GetClients()
}

func (s *RolePolicyService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// AddRolePolicy 角色批量绑定策略
func (s *RolePolicyService) AddRolePolicy(ctx context.Context, req *dto.AddRolePolicyRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().RolePolicyService.AddRolePolicy(ctx, &pb.AddRolePolicyRequest{
		RoleId:    req.RoleID,
		PolicyIds: req.PolicyIDs,
	})
	if err != nil {
		log.GetLogger().Error("[角色策略] 批量绑定策略失败", zap.String("role_id", req.RoleID), zap.Error(err))
		return err
	}
	return nil
}

// RemoveRolePolicy 解绑角色策略
func (s *RolePolicyService) RemoveRolePolicy(ctx context.Context, id string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().RolePolicyService.RemoveRolePolicy(ctx, &pb.RemoveRolePolicyRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[角色策略] 解绑策略失败", zap.String("id", id), zap.Error(err))
		return err
	}
	return nil
}

// UpdateRolePolicy 修改角色策略关联记录
func (s *RolePolicyService) UpdateRolePolicy(ctx context.Context, id string, req *dto.UpdateRolePolicyRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().RolePolicyService.UpdateRolePolicy(ctx, &pb.UpdateRolePolicyRequest{
		Id:       id,
		PolicyId: req.PolicyID,
	})
	if err != nil {
		log.GetLogger().Error("[角色策略] 修改策略失败", zap.String("id", id), zap.Error(err))
		return err
	}
	return nil
}

// GetRolePolicyListByRoleId 获取角色绑定的策略列表
func (s *RolePolicyService) GetRolePolicyListByRoleId(ctx context.Context, roleID string) (*pb.GetRolePolicyListByRoleIdResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().RolePolicyService.GetRolePolicyListByRoleId(ctx, &pb.GetRolePolicyListByRoleIdRequest{RoleId: roleID})
	if err != nil {
		log.GetLogger().Error("[角色策略] 查询策略列表失败", zap.String("role_id", roleID), zap.Error(err))
		return nil, err
	}
	return resp, nil
}
