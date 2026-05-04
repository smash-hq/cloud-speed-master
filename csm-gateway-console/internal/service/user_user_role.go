package service

import (
	"context"
	"csm-common/log"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"go.uber.org/zap"
)

// UserRoleService 用户角色服务
type UserRoleService struct {
	timeout time.Duration
}

func NewUserRoleService() *UserRoleService {
	return &UserRoleService{timeout: 180 * time.Second}
}

func (s *UserRoleService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// AddUserRole 为用户添加角色
func (s *UserRoleService) AddUserRole(ctx context.Context, req *dto.AddUserRoleRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserRoleService.AddUserRole(ctx, &pb.AddUserRoleRequest{
		UserId:  req.UserId,
		RoleIds: req.RoleIds,
	})
	if err != nil {
		log.GetLogger().Error("[用户角色] 批量添加角色失败", zap.String("user_id", req.UserId), zap.Error(err))
		return err
	}
	return nil
}

// RemoveUserRole 移除用户的某个角色
func (s *UserRoleService) RemoveUserRole(ctx context.Context, userRoleID string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserRoleService.RemoveUserRole(ctx, &pb.RemoveUserRoleRequest{
		Id: userRoleID,
	})
	if err != nil {
		log.GetLogger().Error("[用户角色] 移除角色失败", zap.String("id", userRoleID), zap.Error(err))
		return err
	}
	return nil
}

// UpdateUserRole 修改用户角色关联记录的角色
func (s *UserRoleService) UpdateUserRole(ctx context.Context, req *dto.UpdateUserRoleRequest) (*pb.UpdateUserRoleResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserRoleService.UpdateUserRole(ctx, &pb.UpdateUserRoleRequest{
		Id:     req.Id,
		RoleId: req.RoleId,
	})
	if err != nil {
		log.GetLogger().Error("[用户角色] 修改角色失败", zap.String("id", req.Id), zap.String("role_id", req.RoleId), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// GetUserRoles 获取用户拥有的角色关联记录列表
func (s *UserRoleService) GetUserRoles(ctx context.Context, userID string) (*pb.GetUserRolesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserRoleService.GetUserRoles(ctx, &pb.GetUserRolesRequest{UserId: userID})
	if err != nil {
		log.GetLogger().Error("[用户角色] 查询用户角色失败", zap.String("user_id", userID), zap.Error(err))
		return nil, err
	}
	return resp, nil
}
