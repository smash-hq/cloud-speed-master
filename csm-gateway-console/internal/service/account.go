package service

import (
	"context"
	"fmt"
	"time"

	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"go.uber.org/zap"
)

// AccountService 云厂商账号服务
type AccountService struct {
	timeout time.Duration
}

// NewAccountService 创建账号服务
func NewAccountService() *AccountService {
	return &AccountService{
		timeout: 60 * time.Second,
	}
}

// getClients 获取全局 gRPC 客户端
func (s *AccountService) getClients() *client.Clients {
	return client.GetClients()
}

// withTimeout 添加超时控制
func (s *AccountService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// ListCloudVendorAccounts 查询云厂商账号列表
func (s *AccountService) ListCloudVendorAccounts(ctx context.Context, req *dto.ListCloudVendorAccountsRequest) (*pb.ListCloudVendorAccountsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.ListCloudVendorAccountsRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Id:          req.ID,
		UserId:      req.UserID,
		VendorType:  req.VendorType,
		ManageType:  string(req.ManageType),
		Status:      req.Status,
		ApplyStatus: req.ApplyStatus,
		Resources:   req.Resources,
	}

	resp, err := s.getClients().ResourceService.ListCloudVendorAccounts(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 查询云厂商账号列表失败", zap.Error(err))
		return nil, fmt.Errorf("查询账号列表失败：%w", err)
	}

	return resp, nil
}

// GetCloudVendorAccount 获取云厂商账号详情
func (s *AccountService) GetCloudVendorAccount(ctx context.Context, id string) (*pb.GetCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.GetCloudVendorAccount(ctx, &pb.GetCloudVendorAccountRequest{
		Id: id,
	})
	if err != nil {
		log.GetLogger().Error("[账号] 获取云厂商账号详情失败", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("获取账号详情失败：%w", err)
	}

	return resp, nil
}

// CreateCloudVendorAccount 创建云厂商账号（托管模式）
func (s *AccountService) CreateCloudVendorAccount(ctx context.Context, req *dto.CreateCloudVendorAccountRequest) (*pb.HostCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.HostCloudVendorAccountRequest{
		VendorType:   req.VendorType, // 直接使用字符串
		AccountName:  req.AccountName,
		AccountId:    req.AccountID,
		AccountEmail: req.AccountEmail,
		Credentials:  req.Credentials,
		Region:       req.Region,
		Description:  req.Description,
	}

	resp, err := s.getClients().ResourceService.HostCloudVendorAccount(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 创建云厂商账号失败", zap.String("account_name", req.AccountName), zap.Error(err))
		return nil, fmt.Errorf("创建账号失败：%w", err)
	}

	return resp, nil
}

// UpdateCloudVendorAccount 更新云厂商账号
func (s *AccountService) UpdateCloudVendorAccount(ctx context.Context, req *dto.UpdateCloudVendorAccountRequest) (*pb.UpdateCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.UpdateCloudVendorAccountRequest{
		Id:           req.ID,
		AccountName:  req.AccountName,
		AccountEmail: req.AccountEmail,
		Credentials:  req.Credentials,
		Region:       req.Region,
		Description:  req.Description,
		Status:       req.Status.String(),
	}

	resp, err := s.getClients().ResourceService.UpdateCloudVendorAccount(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 更新云厂商账号失败", zap.String("id", req.ID), zap.Error(err))
		return nil, fmt.Errorf("更新账号失败：%w", err)
	}

	return resp, nil
}

// DeleteCloudVendorAccount 删除云厂商账号
func (s *AccountService) DeleteCloudVendorAccount(ctx context.Context, id string) (*pb.DeleteCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.DeleteCloudVendorAccount(ctx, &pb.DeleteCloudVendorAccountRequest{
		Id: id,
	})
	if err != nil {
		log.GetLogger().Error("[账号] 删除云厂商账号失败", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("删除账号失败：%w", err)
	}

	return resp, nil
}

// VerifyCloudVendorAccount 验证云厂商账号
func (s *AccountService) VerifyCloudVendorAccount(ctx context.Context, id string) (*pb.VerifyCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().ResourceService.VerifyCloudVendorAccount(ctx, &pb.VerifyCloudVendorAccountRequest{
		Id: id,
	})
	if err != nil {
		log.GetLogger().Error("[账号] 验证云厂商账号失败", zap.String("id", id), zap.Error(err))
		return nil, fmt.Errorf("验证账号失败：%w", err)
	}

	return resp, nil
}

// ApplyCloudVendorAccount 申请云厂商账号（平台托管模式）
func (s *AccountService) ApplyCloudVendorAccount(ctx context.Context, req *dto.ApplyCloudVendorAccountRequest) (*pb.ApplyCloudVendorAccountResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.ApplyCloudVendorAccountRequest{
		VendorType:   req.VendorType, // 直接使用字符串
		AccountName:  req.AccountName,
		AccountEmail: req.AccountEmail,
		CompanyName:  req.CompanyName,
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
		Description:  req.Description,
	}

	resp, err := s.getClients().ResourceService.ApplyCloudVendorAccount(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 申请云厂商账号失败", zap.String("account_name", req.AccountName), zap.Error(err))
		return nil, fmt.Errorf("申请账号失败：%w", err)
	}

	return resp, nil
}

// ListCloudVendorApplies 查询账号申请列表
func (s *AccountService) ListCloudVendorApplies(ctx context.Context, req *dto.ListCloudVendorAppliesRequest) (*pb.ListCloudVendorAppliesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.ListCloudVendorAppliesRequest{
		Pagination: &pb.PaginationRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		UserId:      req.UserId,
		VendorType:  req.VendorType,
		ApplyStatus: req.ApplyStatus,
	}

	resp, err := s.getClients().ResourceService.ListCloudVendorApplies(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 查询账号申请列表失败", zap.Error(err))
		return nil, fmt.Errorf("查询申请列表失败：%w", err)
	}

	return resp, nil
}

// AuditCloudVendorApply 审核账号申请
func (s *AccountService) AuditCloudVendorApply(ctx context.Context, req *dto.AuditCloudVendorApplyRequest) (*pb.AuditCloudVendorApplyResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.AuditCloudVendorApplyRequest{
		Id:          req.ID,
		ApplyStatus: req.ApplyStatus,
		AuditRemark: req.AuditRemark,
	}

	resp, err := s.getClients().ResourceService.AuditCloudVendorApply(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 审核账号申请失败", zap.String("id", req.ID), zap.Error(err))
		return nil, fmt.Errorf("审核失败：%w", err)
	}

	return resp, nil
}

// InputCloudVendorCredentials 录入云厂商账号密钥（审批后）
func (s *AccountService) InputCloudVendorCredentials(ctx context.Context, req *dto.InputCloudVendorCredentialsRequest) (*dto.InputCloudVendorCredentialsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.InputCloudVendorCredentialsRequest{
		Id:          req.ID,
		AccountId:   req.AccountID,
		Credentials: req.Credentials,
	}

	resp, err := s.getClients().ResourceService.InputCloudVendorCredentials(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 录入密钥失败", zap.String("account_id", req.AccountID), zap.Error(err))
		return nil, fmt.Errorf("录入失败：%w", err)
	}

	return &dto.InputCloudVendorCredentialsResponse{
		Account:  dto.ToCloudVendorAccountVO(resp.Account),
		Verified: resp.Verified,
	}, nil
}

// GetAccountStatistics 获取云厂商账号统计信息
func (s *AccountService) GetAccountStatistics(ctx context.Context, req *dto.GetAccountStatisticsRequest) (*pb.GetAccountStatisticsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	pbReq := &pb.GetAccountStatisticsRequest{
		UserId: req.UserID,
	}

	resp, err := s.getClients().ResourceService.GetAccountStatistics(ctx, pbReq)
	if err != nil {
		log.GetLogger().Error("[账号] 获取云厂商账号统计信息失败", zap.Error(err))
		return nil, fmt.Errorf("获取统计信息失败：%w", err)
	}

	return resp, nil
}
