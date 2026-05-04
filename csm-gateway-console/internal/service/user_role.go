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

// RoleService 角色服务
type RoleService struct {
	timeout time.Duration
}

func NewRoleService() *RoleService {
	return &RoleService{timeout: 15 * time.Second}
}

func (s *RoleService) getClients() *client.Clients {
	return client.GetClients()
}

func (s *RoleService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// CreateRole 创建角色
func (s *RoleService) CreateRole(ctx context.Context, req *dto.CreateRoleRequest) (*pb.CreateRoleResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().RoleService.CreateRole(ctx, &pb.CreateRoleRequest{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		Type:        req.Type,
	})
	if err != nil {
		log.GetLogger().Error("[角色] 创建角色失败", zap.String("name", req.Name), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(ctx context.Context, id string, req *dto.UpdateRoleRequest) (*pb.UpdateRoleResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().RoleService.UpdateRole(ctx, &pb.UpdateRoleRequest{
		Id:          id,
		DisplayName: req.DisplayName,
		Description: req.Description,
	})
	if err != nil {
		log.GetLogger().Error("[角色] 更新角色失败", zap.String("id", id), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// DeleteRole 删除角色
func (s *RoleService) DeleteRole(ctx context.Context, id string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().RoleService.DeleteRole(ctx, &pb.DeleteRoleRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[角色] 删除角色失败", zap.String("id", id), zap.Error(err))
		return err
	}
	return nil
}

// GetRole 获取单个角色
func (s *RoleService) GetRole(ctx context.Context, id string) (*pb.GetRoleResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().RoleService.GetRole(ctx, &pb.GetRoleRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[角色] 获取角色失败", zap.String("id", id), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// ListRoles 分页查询角色列表
func (s *RoleService) ListRoles(ctx context.Context, req *dto.ListRolesRequest) (*pb.ListRolesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().RoleService.ListRoles(ctx, &pb.ListRolesRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Name: req.Name,
		Type: req.Type,
	})
	if err != nil {
		log.GetLogger().Error("[角色] 查询角色列表失败", zap.Error(err))
		return nil, err
	}
	return resp, nil
}
