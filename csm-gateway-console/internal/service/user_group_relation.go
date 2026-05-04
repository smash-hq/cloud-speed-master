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

type UserGroupRelationService struct {
	timeout time.Duration
}

// NewUserGroupRelationService 创建用户分组关联网关服务
func NewUserGroupRelationService() *UserGroupRelationService {
	return &UserGroupRelationService{timeout: 15 * time.Second}
}

// withTimeout 为关联请求统一添加超时控制
func (s *UserGroupRelationService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// AddUserGroupRelation 转发用户绑定分组请求
func (s *UserGroupRelationService) AddUserGroupRelation(ctx context.Context, req *dto.AddUserGroupRelationRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserGroupRelationService.AddUserGroupRelation(ctx, &pb.AddUserGroupRelationRequest{
		UserId:  req.UserId,
		GroupId: req.GroupId,
	})
	if err != nil {
		log.GetLogger().Error("[用户分组关联] 绑定分组失败", zap.String("user_id", req.UserId), zap.String("group_id", req.GroupId), zap.Error(err))
		return err
	}

	return nil
}

// RemoveUserGroupRelation 转发删除关联请求
func (s *UserGroupRelationService) RemoveUserGroupRelation(ctx context.Context, uId string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserGroupRelationService.RemoveUserGroupRelation(ctx, &pb.RemoveUserGroupRelationRequest{UserId: uId})
	if err != nil {
		log.GetLogger().Error("[用户分组关联] 移除分组失败", zap.String("user_id", uId), zap.Error(err))
		return err
	}

	return nil
}
