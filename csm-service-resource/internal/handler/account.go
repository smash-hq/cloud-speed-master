package handler

import (
	"context"

	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
)

// ResourceHandler 资源服务处理器

// ===== 云厂商账号管理 =====

// ListCloudVendorAccounts 获取云厂商账号列表
func (h *ResourceHandler) ListCloudVendorAccounts(ctx context.Context, req *pb.ListCloudVendorAccountsRequest) (*pb.ListCloudVendorAccountsResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ListCloudVendorAccounts called")

	// 转换分页参数
	page := int32(1)
	pageSize := int32(10)
	if req.Pagination != nil {
		page = req.Pagination.Page
		pageSize = req.Pagination.PageSize
	}

	// 转换状态参数（直接使用string）
	var statusPtr *string
	if req.Status != "" {
		statusPtr = &req.Status
	}

	var applyStatusPtr *string
	if req.ApplyStatus != "" {
		applyStatusPtr = &req.ApplyStatus
	}

	svcReq := &dto.ListCloudVendorAccountsRequest{
		Id:          req.Id,
		UserID:      req.UserId,
		Page:        page,
		PageSize:    pageSize,
		VendorType:  req.VendorType,
		ManageType:  req.ManageType,
		Status:      statusPtr,
		ApplyStatus: applyStatusPtr,
		Resources:   req.Resources,
	}

	resp, err := h.accountService.ListCloudVendorAccounts(ctx, svcReq)
	if err != nil {
		logger.Error("ListCloudVendorAccounts failed", zap.Error(err))
		return nil, err
	}

	// 转换为 proto 消息（直接使用string）
	accounts := make([]*pb.CloudVendorAccount, 0, len(resp.Accounts))
	for _, acc := range resp.Accounts {
		var verifiedAt int64
		if acc.VerifiedAt != nil {
			verifiedAt = *acc.VerifiedAt
		}
		accounts = append(accounts, &pb.CloudVendorAccount{
			Id:             acc.ID.String(),
			UserId:         acc.UserID,
			VendorType:     string(acc.VendorType),
			ManageType:     string(acc.ManageType),
			AccountName:    acc.AccountName,
			AccountId:      acc.AccountVendorID,
			AccountEmail:   acc.AccountEmail,
			PlatformUserId: acc.PlatformUserID,
			ApplyStatus:    string(acc.ApplyStatus),
			ApplyRemark:    acc.ApplyRemark,
			Status:         string(acc.Status),
			Verified:       acc.Verified,
			VerifiedAt:     verifiedAt,
			Credentials:    acc.Credentials,
			Region:         acc.Region,
			Resources:      acc.Resources,
			Description:    acc.Description,
			CreatedAt:      acc.CreatedAt.Unix(),
			UpdatedAt:      acc.UpdatedAt.Unix(),
		})
	}

	return &pb.ListCloudVendorAccountsResponse{
		Header:   newHeader(ctx),
		Accounts: accounts,
		Pagination: &pb.PaginationResponse{
			Page:     page,
			PageSize: pageSize,
			Total:    resp.Total,
		},
	}, nil
}

// GetCloudVendorAccount 获取云厂商账号详情
func (h *ResourceHandler) GetCloudVendorAccount(ctx context.Context, req *pb.GetCloudVendorAccountRequest) (*pb.GetCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id))
	logger.Info("GetCloudVendorAccount called")

	account, err := h.accountService.GetCloudVendorAccount(ctx, req.Id)
	if err != nil {
		logger.Error("GetCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	var verifiedAt int64
	if account.VerifiedAt != nil {
		verifiedAt = *account.VerifiedAt
	}

	return &pb.GetCloudVendorAccountResponse{
		Header: newHeader(ctx),
		Account: &pb.CloudVendorAccount{
			Id:             account.ID.String(),
			UserId:         account.UserID,
			VendorType:     string(account.VendorType),
			ManageType:     string(account.ManageType),
			AccountName:    account.AccountName,
			AccountId:      account.AccountVendorID,
			AccountEmail:   account.AccountEmail,
			PlatformUserId: account.PlatformUserID,
			ApplyStatus:    string(account.ApplyStatus),
			ApplyRemark:    account.ApplyRemark,
			Status:         string(account.Status),
			Verified:       account.Verified,
			VerifiedAt:     verifiedAt,
			Credentials:    account.Credentials,
			Region:         account.Region,
			Resources:      account.Resources,
			Description:    account.Description,
			CreatedAt:      account.CreatedAt.Unix(),
			UpdatedAt:      account.UpdatedAt.Unix(),
		},
	}, nil
}

// HostCloudVendorAccount 托管云厂商账号
func (h *ResourceHandler) HostCloudVendorAccount(ctx context.Context, req *pb.HostCloudVendorAccountRequest) (*pb.HostCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("HostCloudVendorAccount called")

	svcReq := &dto.CreateCloudVendorAccountRequest{
		VendorType:   req.VendorType,
		ManageType:   "Host", // 托管模式
		AccountName:  req.AccountName,
		AccountID:    req.AccountId,
		AccountEmail: req.AccountEmail,
		Credentials:  req.Credentials,
		Region:       req.Region,
		Description:  req.Description,
	}

	account, err := h.accountService.CreateCloudVendorAccount(ctx, svcReq)
	if err != nil {
		logger.Error("HostCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	var verifiedAt int64
	if account.VerifiedAt != nil {
		verifiedAt = *account.VerifiedAt
	}

	return &pb.HostCloudVendorAccountResponse{
		Header: newHeader(ctx),
		Account: &pb.CloudVendorAccount{
			Id:             account.ID.String(),
			UserId:         account.UserID,
			VendorType:     string(account.VendorType),
			ManageType:     string(account.ManageType),
			AccountName:    account.AccountName,
			AccountId:      account.AccountVendorID,
			AccountEmail:   account.AccountEmail,
			PlatformUserId: account.PlatformUserID,
			ApplyStatus:    string(account.ApplyStatus),
			Status:         string(account.Status),
			Verified:       account.Verified,
			VerifiedAt:     verifiedAt,
			Credentials:    account.Credentials,
			Region:         account.Region,
			Resources:      account.Resources,
			Description:    account.Description,
			CreatedAt:      account.CreatedAt.Unix(),
			UpdatedAt:      account.UpdatedAt.Unix(),
		},
	}, nil
}

// UpdateCloudVendorAccount 更新云厂商账号
func (h *ResourceHandler) UpdateCloudVendorAccount(ctx context.Context, req *pb.UpdateCloudVendorAccountRequest) (*pb.UpdateCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id), zap.Any("request", req))
	logger.Info("UpdateCloudVendorAccount called")

	svcReq := &dto.UpdateCloudVendorAccountRequest{
		ID:           req.Id,
		AccountName:  req.AccountName,
		AccountEmail: req.AccountEmail,
		Credentials:  req.Credentials,
		Region:       req.Region,
		Description:  req.Description,
		Status:       &req.Status,
	}

	if req.Status != "" {
		svcReq.Status = &req.Status
	}

	account, err := h.accountService.UpdateCloudVendorAccount(ctx, svcReq)
	if err != nil {
		logger.Error("UpdateCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	var verifiedAt int64
	if account.VerifiedAt != nil {
		verifiedAt = *account.VerifiedAt
	}

	return &pb.UpdateCloudVendorAccountResponse{
		Header: newHeader(ctx),
		Account: &pb.CloudVendorAccount{
			Id:             account.ID.String(),
			UserId:         account.UserID,
			VendorType:     string(account.VendorType),
			ManageType:     string(account.ManageType),
			AccountName:    account.AccountName,
			AccountId:      account.AccountVendorID,
			AccountEmail:   account.AccountEmail,
			PlatformUserId: account.PlatformUserID,
			ApplyStatus:    string(account.ApplyStatus),
			Status:         string(account.Status),
			Verified:       account.Verified,
			VerifiedAt:     verifiedAt,
			Credentials:    account.Credentials,
			Region:         account.Region,
			Resources:      account.Resources,
			Description:    account.Description,
			CreatedAt:      account.CreatedAt.Unix(),
			UpdatedAt:      account.UpdatedAt.Unix(),
		},
	}, nil
}

// DeleteCloudVendorAccount 删除云厂商账号
func (h *ResourceHandler) DeleteCloudVendorAccount(ctx context.Context, req *pb.DeleteCloudVendorAccountRequest) (*pb.DeleteCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id))
	logger.Info("DeleteCloudVendorAccount called")

	err := h.accountService.DeleteCloudVendorAccount(ctx, &dto.DeleteCloudVendorAccountRequest{
		ID: req.Id,
	})
	if err != nil {
		logger.Error("DeleteCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	return &pb.DeleteCloudVendorAccountResponse{
		Header: newHeader(ctx),
	}, nil
}

// VerifyCloudVendorAccount 验证云厂商账号
func (h *ResourceHandler) VerifyCloudVendorAccount(ctx context.Context, req *pb.VerifyCloudVendorAccountRequest) (*pb.VerifyCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id))
	logger.Info("VerifyCloudVendorAccount called")

	resp, err := h.accountService.VerifyCloudVendorAccount(ctx, &dto.VerifyCloudVendorAccountRequest{
		ID: req.Id,
	})
	if err != nil {
		logger.Error("VerifyCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	return &pb.VerifyCloudVendorAccountResponse{
		Header:   newHeader(ctx),
		Verified: resp.Verified,
		Message:  resp.Message,
	}, nil
}

// ApplyCloudVendorAccount 申请云厂商账号
func (h *ResourceHandler) ApplyCloudVendorAccount(ctx context.Context, req *pb.ApplyCloudVendorAccountRequest) (*pb.ApplyCloudVendorAccountResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ApplyCloudVendorAccount called")

	svcReq := &dto.ApplyCloudVendorAccountRequest{
		VendorType:   req.VendorType,
		AccountName:  req.AccountName,
		AccountEmail: req.AccountEmail,
		CompanyName:  req.CompanyName,
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
		Description:  req.Description,
	}

	apply, err := h.accountService.ApplyCloudVendorAccount(ctx, svcReq)
	if err != nil {
		logger.Error("ApplyCloudVendorAccount failed", zap.Error(err))
		return nil, err
	}

	var auditedAt int64
	if apply.AuditedAt != nil {
		auditedAt = *apply.AuditedAt
	}

	return &pb.ApplyCloudVendorAccountResponse{
		Header: newHeader(ctx),
		Apply: &pb.CloudVendorApply{
			Id:              apply.ID.String(),
			UserId:          apply.UserID,
			VendorType:      string(apply.VendorType),
			CompanyName:     apply.CompanyName,
			ContactName:     apply.ContactName,
			ContactPhone:    apply.ContactPhone,
			ContactEmail:    apply.ContactEmail,
			BusinessLicense: apply.BusinessLicense,
			IdCardFront:     apply.IDCardFront,
			IdCardBack:      apply.IDCardBack,
			ApplyStatus:     string(apply.ApplyStatus),
			AuditRemark:     apply.AuditRemark,
			AuditorId:       apply.AuditorID,
			AuditedAt:       auditedAt,
			CreatedAt:       apply.CreatedAt.Unix(),
			UpdatedAt:       apply.UpdatedAt.Unix(),
		},
	}, nil
}

// ListCloudVendorApplies 获取云厂商账号申请列表
func (h *ResourceHandler) ListCloudVendorApplies(ctx context.Context, req *pb.ListCloudVendorAppliesRequest) (*pb.ListCloudVendorAppliesResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("ListCloudVendorApplies called")

	// 转换分页参数
	page := int32(1)
	pageSize := int32(10)
	if req.Pagination != nil {
		page = req.Pagination.Page
		pageSize = req.Pagination.PageSize
	}

	// 转换状态参数（直接使用string）
	var applyStatusPtr *string
	if req.ApplyStatus != "" {
		applyStatusPtr = &req.ApplyStatus
	}

	svcReq := &dto.ListCloudVendorAppliesRequest{
		UserID:      req.UserId,
		Page:        page,
		PageSize:    pageSize,
		VendorType:  req.VendorType,
		ApplyStatus: applyStatusPtr,
	}

	resp, err := h.accountService.ListCloudVendorApplies(ctx, svcReq)
	if err != nil {
		logger.Error("ListCloudVendorApplies failed", zap.Error(err))
		return nil, err
	}

	// 转换为 proto 消息
	applies := make([]*pb.CloudVendorApply, 0, len(resp.Applies))
	for _, apply := range resp.Applies {
		var auditedAt int64
		if apply.AuditedAt != nil {
			auditedAt = *apply.AuditedAt
		}
		applies = append(applies, &pb.CloudVendorApply{
			Id:              apply.ID.String(),
			UserId:          apply.UserID,
			AccountId:       apply.AccountID,
			VendorType:      string(apply.VendorType),
			CompanyName:     apply.CompanyName,
			ContactName:     apply.ContactName,
			ContactPhone:    apply.ContactPhone,
			ContactEmail:    apply.ContactEmail,
			BusinessLicense: apply.BusinessLicense,
			IdCardFront:     apply.IDCardFront,
			IdCardBack:      apply.IDCardBack,
			ApplyStatus:     string(apply.ApplyStatus),
			AuditRemark:     apply.AuditRemark,
			AuditorId:       apply.AuditorID,
			AuditedAt:       auditedAt,
			CreatedAt:       apply.CreatedAt.Unix(),
			UpdatedAt:       apply.UpdatedAt.Unix(),
		})
	}

	return &pb.ListCloudVendorAppliesResponse{
		Header:  newHeader(ctx),
		Applies: applies,
		Pagination: &pb.PaginationResponse{
			Page:     page,
			PageSize: pageSize,
			Total:    resp.Total,
		},
	}, nil
}

// AuditCloudVendorApply 审核云厂商账号申请
func (h *ResourceHandler) AuditCloudVendorApply(ctx context.Context, req *pb.AuditCloudVendorApplyRequest) (*pb.AuditCloudVendorApplyResponse, error) {
	logger := log.GetLogger().With(zap.String("id", req.Id), zap.Any("request", req))
	logger.Info("AuditCloudVendorApply called")

	svcReq := &dto.AuditCloudVendorApplyRequest{
		ID:          req.Id,
		AuditStatus: req.ApplyStatus,
		AuditRemark: req.AuditRemark,
	}

	apply, err := h.accountService.AuditCloudVendorApply(ctx, svcReq)
	if err != nil {
		logger.Error("AuditCloudVendorApply failed", zap.Error(err))
		return nil, err
	}

	var auditedAt int64
	if apply.AuditedAt != nil {
		auditedAt = *apply.AuditedAt
	}

	return &pb.AuditCloudVendorApplyResponse{
		Header: newHeader(ctx),
		Apply: &pb.CloudVendorApply{
			Id:           apply.ID.String(),
			UserId:       apply.UserID,
			VendorType:   string(apply.VendorType),
			CompanyName:  apply.CompanyName,
			ContactName:  apply.ContactName,
			ContactPhone: apply.ContactPhone,
			ContactEmail: apply.ContactEmail,
			ApplyStatus:  string(apply.ApplyStatus),
			AuditRemark:  apply.AuditRemark,
			AuditorId:    apply.AuditorID,
			AuditedAt:    auditedAt,
			CreatedAt:    apply.CreatedAt.Unix(),
			UpdatedAt:    apply.UpdatedAt.Unix(),
		},
	}, nil
}

// InputCloudVendorCredentials 录入云厂商账号密钥（审批后）
func (h *ResourceHandler) InputCloudVendorCredentials(ctx context.Context, req *pb.InputCloudVendorCredentialsRequest) (*pb.InputCloudVendorCredentialsResponse, error) {
	logger := log.GetLogger().With(zap.String("account_id", req.AccountId), zap.Any("request", req))
	logger.Info("InputCloudVendorCredentials called")

	svcReq := &dto.InputCloudVendorCredentialsRequest{
		ID:          req.Id,
		AccountID:   req.AccountId,
		Credentials: req.Credentials,
	}

	resp, err := h.accountService.InputCloudVendorCredentials(ctx, svcReq)
	if err != nil {
		logger.Error("InputCloudVendorCredentials failed", zap.Error(err))
		return nil, err
	}

	var verifiedAt int64
	if resp.Account.VerifiedAt != nil {
		verifiedAt = *resp.Account.VerifiedAt
	}

	return &pb.InputCloudVendorCredentialsResponse{
		Header: newHeader(ctx),
		Account: &pb.CloudVendorAccount{
			Id:           resp.Account.ID.String(),
			UserId:       resp.Account.UserID,
			VendorType:   string(resp.Account.VendorType),
			ManageType:   string(resp.Account.ManageType),
			AccountName:  resp.Account.AccountName,
			AccountId:    resp.Account.AccountVendorID,
			AccountEmail: resp.Account.AccountEmail,
			ApplyStatus:  string(resp.Account.ApplyStatus),
			Status:       string(resp.Account.Status),
			Verified:     resp.Account.Verified,
			VerifiedAt:   verifiedAt,
			Region:       resp.Account.Region,
			Description:  resp.Account.Description,
			CreatedAt:    resp.Account.CreatedAt.Unix(),
			UpdatedAt:    resp.Account.UpdatedAt.Unix(),
		},
		Verified: resp.Verified,
	}, nil
}

// GetAccountStatistics 获取云厂商账号统计信息
func (h *ResourceHandler) GetAccountStatistics(ctx context.Context, req *pb.GetAccountStatisticsRequest) (*pb.GetAccountStatisticsResponse, error) {
	logger := log.GetLogger().With(zap.Any("request", req))
	logger.Info("GetAccountStatistics called")

	svcReq := &dto.GetAccountStatisticsRequest{
		UserID: req.UserId,
	}

	resp, err := h.accountService.GetAccountStatistics(ctx, svcReq)
	if err != nil {
		logger.Error("GetAccountStatistics failed", zap.Error(err))
		return nil, err
	}

	// 转换为 proto 消息
	totalByVendor := make([]*pb.VendorTypeStatistic, 0, len(resp.TotalByVendor))
	for _, stat := range resp.TotalByVendor {
		totalByVendor = append(totalByVendor, &pb.VendorTypeStatistic{
			VendorType: stat.VendorType,
			VendorName: stat.VendorName,
			Total:      stat.Total,
			Enabled:    stat.Enabled,
			Disabled:   stat.Disabled,
			Verified:   stat.Verified,
			Unverified: stat.Unverified,
		})
	}

	return &pb.GetAccountStatisticsResponse{
		Header:          newHeader(ctx),
		TotalAccounts:   resp.TotalAccounts,
		TotalByVendor:   totalByVendor,
		EnabledCount:    resp.EnabledCount,
		DisabledCount:   resp.DisabledCount,
		VerifiedCount:   resp.VerifiedCount,
		UnverifiedCount: resp.UnverifiedCount,
	}, nil
}

// ListUserIdsByVendor 根据厂商类型获取所有用户ID列表
func (h *ResourceHandler) ListUserIdsByVendor(ctx context.Context, req *pb.ListUserIdsByVendorRequest) (*pb.ListUserIdsByVendorResponse, error) {
	logger := log.GetLogger().With(zap.String("vendor_type", req.VendorType))
	logger.Info("ListUserIdsByVendor called")

	userIDs, err := h.accountService.ListUserIdsByVendor(ctx, req.VendorType)
	if err != nil {
		logger.Error("ListUserIdsByVendor failed", zap.Error(err))
		return nil, err
	}

	return &pb.ListUserIdsByVendorResponse{
		Header:  newHeader(ctx),
		UserIds: userIDs,
	}, nil
}

// ListUserIdsByAccountId 根据云厂商账号ID获取关联的用户ID列表
func (h *ResourceHandler) ListUserIdsByAccountId(ctx context.Context, req *pb.ListUserIdsByAccountIdRequest) (*pb.ListUserIdsByAccountIdResponse, error) {
	logger := log.GetLogger().With(zap.String("account_id", req.AccountId))
	logger.Info("ListUserIdsByAccountId called")

	userIDs, err := h.accountService.ListUserIdsByAccountId(ctx, req.AccountId)
	if err != nil {
		logger.Error("ListUserIdsByAccountId failed", zap.Error(err))
		return nil, err
	}

	return &pb.ListUserIdsByAccountIdResponse{
		Header:  newHeader(ctx),
		UserIds: userIDs,
	}, nil
}
