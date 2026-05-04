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

// PolicyService 策略服务
type PolicyService struct {
	timeout time.Duration
}

func NewPolicyService() *PolicyService {
	return &PolicyService{timeout: 15 * time.Second}
}

func (s *PolicyService) getClients() *client.Clients {
	return client.GetClients()
}

func (s *PolicyService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// CreatePolicy 创建策略
func (s *PolicyService) CreatePolicy(ctx context.Context, req *dto.CreatePolicyRequest) (*pb.CreatePolicyResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pdByte, err := req.PolicyDocument.MarshalJSON()
	if err != nil {
		return nil, err
	}

	resp, err := s.getClients().PolicyService.CreatePolicy(ctx, &pb.CreatePolicyRequest{
		Name:           req.Name,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		PolicyDocument: string(pdByte),
		Type:           req.Type,
	})
	if err != nil {
		log.GetLogger().Error("[策略] 创建策略失败", zap.String("name", req.Name), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// UpdatePolicy 更新策略
func (s *PolicyService) UpdatePolicy(ctx context.Context, id string, req *dto.UpdatePolicyRequest) (*pb.UpdatePolicyResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	bytes, err := req.PolicyDocument.MarshalJSON()
	if err != nil {
		return nil, err
	}
	resp, err := s.getClients().PolicyService.UpdatePolicy(ctx, &pb.UpdatePolicyRequest{
		Id:             id,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		PolicyDocument: string(bytes),
	})
	if err != nil {
		log.GetLogger().Error("[策略] 更新策略失败", zap.String("id", id), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// DeletePolicy 删除策略
func (s *PolicyService) DeletePolicy(ctx context.Context, id string) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().PolicyService.DeletePolicy(ctx, &pb.DeletePolicyRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[策略] 删除策略失败", zap.String("id", id), zap.Error(err))
		return err
	}
	return nil
}

// GetPolicy 获取单个策略
func (s *PolicyService) GetPolicy(ctx context.Context, id string) (*pb.GetPolicyResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().PolicyService.GetPolicy(ctx, &pb.GetPolicyRequest{Id: id})
	if err != nil {
		log.GetLogger().Error("[策略] 获取策略失败", zap.String("id", id), zap.Error(err))
		return nil, err
	}
	return resp, nil
}

// ListPolicies 分页查询策略列表
func (s *PolicyService) ListPolicies(ctx context.Context, req *dto.ListPoliciesRequest) (*pb.ListPoliciesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().PolicyService.ListPolicies(ctx, &pb.ListPoliciesRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Name: req.Name,
		Type: req.Type,
	})
	if err != nil {
		log.GetLogger().Error("[策略] 查询策略列表失败", zap.Error(err))
		return nil, err
	}
	return resp, nil
}
