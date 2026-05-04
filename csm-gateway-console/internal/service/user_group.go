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

type UserGroupService struct {
	timeout time.Duration
}

// NewUserGroupService 创建用户分组网关服务
func NewUserGroupService() *UserGroupService {
	return &UserGroupService{timeout: 15 * time.Second}
}

// withTimeout 为分组请求统一添加超时控制
func (s *UserGroupService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// CreateUserGroup 转发创建分组请求到
func (s *UserGroupService) CreateUserGroup(ctx context.Context, req *dto.CreateUserGroupRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserGroupService.CreateUserGroup(ctx, &pb.CreateUserGroupRequest{
		Name:   req.Name,
		Remark: req.Remark,
	})
	if err != nil {
		log.GetLogger().Error("[用户分组] 创建分组失败", zap.String("name", req.Name), zap.Error(err))
		return err
	}

	return nil
}

// DeleteUserGroup 转发删除分组请求到
func (s *UserGroupService) DeleteUserGroup(ctx context.Context, id string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserGroupService.DeleteUserGroup(ctx, &pb.DeleteUserGroupRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[用户分组] 删除分组失败", zap.String("id", id), zap.Error(err))
		return err
	}

	return nil
}

// GetUserGroup 转发查询分组详情请求到
func (s *UserGroupService) GetUserGroup(ctx context.Context, id string) (*pb.GetUserGroupResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserGroupService.GetUserGroup(ctx, &pb.GetUserGroupRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[用户分组] 查询分组详情失败", zap.String("id", id), zap.Error(err))
		return nil, err
	}

	return resp, nil
}

// ListUserGroups 转发分页查询分组请求到
func (s *UserGroupService) ListUserGroups(ctx context.Context, req *dto.ListUserGroupsRequest) (*pb.ListUserGroupsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserGroupService.ListUserGroups(ctx, &pb.ListUserGroupsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Name:    req.Name,
		GroupId: req.GroupId,
	})
	if err != nil {
		log.GetLogger().Error("[用户分组] 查询分组列表失败", zap.Error(err))
		return nil, err
	}

	return resp, nil
}
