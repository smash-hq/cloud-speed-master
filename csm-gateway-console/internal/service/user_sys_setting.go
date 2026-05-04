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

// UserSysSettingService 系统设置服务
// 负责 gateway 到 user-service 的系统设置 gRPC 调用封装
type UserSysSettingService struct {
	timeout time.Duration
}

// NewUserSysSettingService 创建系统设置服务
func NewUserSysSettingService() *UserSysSettingService {
	return &UserSysSettingService{timeout: 15 * time.Second}
}

// withTimeout 为系统设置请求统一添加超时控制
func (s *UserSysSettingService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// GetSysSettingList 获取系统设置列表
func (s *UserSysSettingService) GetSysSettingList(ctx context.Context, req *dto.ListSysSettingRequest) (*pb.GetSysSettingListResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserSysSettingService.GetSysSettingList(ctx, &pb.GetSysSettingListRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		SettingKey:   req.SettingKey,
		SettingTitle: req.SettingTitle,
		GroupName:    req.GroupName,
	})
	if err != nil {
		log.GetLogger().Error("[系统设置] 获取列表失败", zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// GetSysSetting 获取系统设置详情
func (s *UserSysSettingService) GetSysSetting(ctx context.Context, req dto.GetSysSettingRequest) (*pb.GetSysSettingResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := client.GetClients().UserSysSettingService.GetSysSetting(ctx, &pb.GetSysSettingRequest{Id: req.Id, SettingKey: req.SettingKey})
	if err != nil {
		log.GetLogger().Error("[系统设置] 获取详情失败", zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// UpdateSysSetting 更新系统设置
func (s *UserSysSettingService) UpdateSysSetting(ctx context.Context, req *dto.UpdateSysSettingRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := client.GetClients().UserSysSettingService.UpdateSysSetting(ctx, &pb.UpdateSysSettingRequest{
		Id:           req.Id,
		SettingValue: req.SettingValue,
		Remark:       req.Remark,
	})
	if err != nil {
		log.GetLogger().Error("[系统设置] 更新失败", zap.Error(err))
		return err
	}
	return nil
}
