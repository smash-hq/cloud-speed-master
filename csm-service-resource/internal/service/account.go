package service

import (
	"context"
	"csm-common/errorx"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/global"
	"csm-common/log"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
	"github.com/cloud-speed/csm-service-resource/internal/model"
	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// AccountService 云厂商账号服务
type AccountService struct {
	sdkManager *sdk.VendorSDKManager
}

// NewAccountService 创建账号服务实例
func NewAccountService() *AccountService {
	return &AccountService{
		sdkManager: sdk.GetManager(),
	}
}

// ListCloudVendorAccounts 获取云厂商账号列表（支持高级筛选）
// Admin 用户查询所有账号，非 admin 用户只查询自己的账号
func (s *AccountService) ListCloudVendorAccounts(ctx context.Context, req *dto.ListCloudVendorAccountsRequest) (*dto.ListCloudVendorAccountsResponse, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.Bool("is_operator", isOperator),
		zap.Any("request", req))

	// 决定查询范围：admin 查询所有，非 admin 只查询自己的
	var queryUserID string
	if isOperator && req.UserID != "" {
		// admin 指定了具体用户，按指定用户查询
		queryUserID = req.UserID
	} else if isOperator {
		// admin 未指定用户，查询所有
		queryUserID = ""
	} else {
		// 非 admin 用户，强制查询自己的账号
		queryUserID = csm_ctx.GetUserID(ctx)
	}

	logger = logger.With(zap.String("query_user_id", queryUserID))

	query := global.CSMDB.Model(&model.CloudVendorAccount{})

	// 条件过滤
	if req.Id != "" {
		query = query.Where("id = ?", req.Id)
	}
	if queryUserID != "" {
		query = query.Where("user_id = ?", queryUserID)
	}
	if req.VendorType != "" {
		query = query.Where("vendor_type = ?", req.VendorType)
	}
	if req.ManageType != "" {
		query = query.Where("manage_type = ?", req.ManageType)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.ApplyStatus != nil {
		query = query.Where("apply_status = ?", *req.ApplyStatus)
	}

	// 资源类型过滤（需要解析 JSON 字段）
	if len(req.Resources) > 0 {
		// 查询包含所有指定资源的账号
		for _, resource := range req.Resources {
			query = query.Where("resources LIKE ?", "%"+resource+"%")
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Failed to count cloud vendor accounts", zap.Error(err))
		return nil, err
	}

	var accounts []model.CloudVendorAccount
	offset := int((req.Page - 1) * req.PageSize)
	if err := query.Offset(offset).Limit(int(req.PageSize)).Order("created_at DESC").Find(&accounts).Error; err != nil {
		logger.Error("Failed to list cloud vendor accounts", zap.Error(err))
		return nil, err
	}

	accountInfos := make([]dto.CloudVendorAccountInfo, 0, len(accounts))
	for _, account := range accounts {
		accountInfos = append(accountInfos, dto.CloudVendorAccountInfo{
			CloudVendorAccount: account,
		})
	}

	logger.Info("List cloud vendor accounts successfully",
		zap.Int64("total", total),
		zap.Int("count", len(accountInfos)))

	return &dto.ListCloudVendorAccountsResponse{
		Accounts: accountInfos,
		Total:    total,
	}, nil
}

// GetCloudVendorAccount 获取单个云厂商账号详情
// Admin 用户可以查看所有账号，非 admin 用户只能查看自己的账号
func (s *AccountService) GetCloudVendorAccount(ctx context.Context, id string) (*dto.CloudVendorAccountInfo, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	currentUserID := csm_ctx.GetUserID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("current_user_id", currentUserID),
		zap.String("account_id", id),
		zap.Bool("is_operator", isOperator))

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid account ID format")
	}

	var account model.CloudVendorAccount
	if err := global.CSMDB.First(&account, "id = ?", parsedID).Error; err != nil {
		logger.Error("Cloud vendor account not found", zap.Error(err))
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// 非 admin 用户只能查看自己的账号
	if !isOperator && account.UserID != currentUserID {
		logger.Warn("Access denied: user can only access their own accounts")
		return nil, errors.New("access denied")
	}

	logger.Info("Get cloud vendor account successfully")

	return &dto.CloudVendorAccountInfo{
		CloudVendorAccount: account,
	}, nil
}

// CreateCloudVendorAccount 创建云厂商账号（托管模式）
func (s *AccountService) CreateCloudVendorAccount(ctx context.Context, req *dto.CreateCloudVendorAccountRequest) (*model.CloudVendorAccount, error) {
	userID := csm_ctx.GetUserID(ctx)
	if userID == "" {
		userID = req.UserID // 使用请求参数中的 UserID 作为备用
	}
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 1. 验证必填字段
	if userID == "" {
		return nil, errors.New("user_id is required")
	}
	if req.VendorType == "" {
		return nil, errors.New("vendor_type is required")
	}
	if req.ManageType != string(enums.AccountManageTypeHost) {
		return nil, errors.New("only hosted account creation is supported")
	}
	if req.AccountName == "" {
		return nil, errors.New("account_name is required")
	}

	// 2. 验证认证信息格式
	var credentials map[string]interface{}
	if err := json.Unmarshal([]byte(req.Credentials), &credentials); err != nil {
		logger.Error("Invalid credentials JSON format", zap.Error(err))
		return nil, fmt.Errorf("invalid credentials format: %w", err)
	}

	// 3. 创建账号记录（认证信息暂不加密，以 JSON 格式存储）
	account := model.CloudVendorAccount{
		UserID:          userID,
		VendorType:      enums.CloudVendorType(req.VendorType),
		ManageType:      enums.AccountManageType(req.ManageType),
		AccountName:     req.AccountName,
		AccountVendorID: req.AccountID,
		AccountEmail:    req.AccountEmail,
		Credentials:     req.Credentials,
		Region:          req.Region,
		Description:     req.Description,
		Status:          enums.AccountStatusEnabled,
		Verified:        false,
		ApplyStatus:     enums.ApplyStatusOpened, // 托管模式默认已开通
	}

	if err := global.CSMDB.Create(&account).Error; err != nil {
		logger.Error("Failed to create cloud vendor account", zap.Error(err))
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	logger.Info("Cloud vendor account created successfully",
		zap.String("account_id", account.ID.String()),
		zap.String("vendor", req.VendorType),
		zap.String("manage_type", req.ManageType))

	return &account, nil
}

// UpdateCloudVendorAccount 更新云厂商账号信息
// Admin 用户可以更新所有账号，非 admin 用户只能更新自己的账号
func (s *AccountService) UpdateCloudVendorAccount(ctx context.Context, req *dto.UpdateCloudVendorAccountRequest) (*model.CloudVendorAccount, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	currentUserID := csm_ctx.GetUserID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("current_user_id", currentUserID),
		zap.String("account_id", req.ID),
		zap.Bool("is_operator", isOperator))

	parsedID, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, errors.New("invalid account ID format")
	}

	// 1. 获取现有账号
	var account model.CloudVendorAccount
	if err := global.CSMDB.First(&account, "id = ?", parsedID).Error; err != nil {
		logger.Error("Cloud vendor account not found", zap.Error(err))
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// 非 admin 用户只能更新自己的账号
	if !isOperator && account.UserID != currentUserID {
		logger.Warn("Access denied: user can only update their own accounts")
		return nil, errors.New("access denied")
	}

	// 2. 更新字段
	if req.AccountName != "" {
		account.AccountName = req.AccountName
	}
	if req.AccountEmail != "" {
		account.AccountEmail = req.AccountEmail
	}
	if req.Credentials != "" {
		// 验证 JSON 格式
		var credentials map[string]interface{}
		if err := json.Unmarshal([]byte(req.Credentials), &credentials); err != nil {
			logger.Error("Invalid credentials JSON format", zap.Error(err))
			return nil, fmt.Errorf("invalid credentials format: %w", err)
		}

		account.Credentials = req.Credentials

		// 清除 SDK 缓存，以便下次使用新凭证
		s.sdkManager.ClearAllDrivers()
	}
	if req.Region != "" {
		account.Region = req.Region
	}
	if req.Description != "" {
		account.Description = req.Description
	}
	if req.Status != nil && *req.Status != "" {
		account.Status = enums.AccountStatus(*req.Status)
	}

	// 3. 保存更新
	if err := global.CSMDB.Save(&account).Error; err != nil {
		logger.Error("Failed to update cloud vendor account", zap.Error(err))
		return nil, fmt.Errorf("failed to update account: %w", err)
	}

	logger.Info("Cloud vendor account updated successfully")

	return &account, nil
}

// DeleteCloudVendorAccount 删除云厂商账号
// Admin 用户可以删除所有账号，非 admin 用户只能删除自己的账号（且必须是托管类型 Host）
func (s *AccountService) DeleteCloudVendorAccount(ctx context.Context, req *dto.DeleteCloudVendorAccountRequest) error {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	currentUserID := csm_ctx.GetUserID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("current_user_id", currentUserID),
		zap.String("account_id", req.ID),
		zap.Bool("is_operator", isOperator))

	parsedID, err := uuid.Parse(req.ID)
	if err != nil {
		return errors.New("invalid account ID format")
	}

	// 1. 获取账号信息
	var account model.CloudVendorAccount
	if err := global.CSMDB.First(&account, "id = ?", parsedID).Error; err != nil {
		logger.Error("Cloud vendor account not found", zap.Error(err))
		return fmt.Errorf("account not found: %w", err)
	}

	// 2. 权限检查
	if !isOperator {
		// 非 admin 用户只能操作自己的账号
		if account.UserID != currentUserID {
			logger.Warn("Access denied: user can only delete their own accounts")
			return errors.New("access denied")
		}

		// 非 admin 用户只能删除托管类型(Host)的账号，不能删除官方申请类型(Apply)的账号
		if account.ManageType != enums.AccountManageTypeHost {
			logger.Warn("Access denied: cannot delete official account (Apply type)",
				zap.String("manage_type", string(account.ManageType)))
			return errors.New("cannot delete official account, only host accounts can be deleted")
		}
	}

	// 3. 检查是否有依赖资源（TODO: 实现资源依赖检查）
	// if hasResources, err := s.hasDependentResources(account.ID); err != nil {
	// 	return fmt.Errorf("failed to check resource dependencies: %w", err)
	// } else if hasResources {
	// 	return errors.New("cannot delete account with dependent resources")
	// }

	// 4. 清除 SDK 缓存
	s.sdkManager.ClearAllDrivers()

	// 5. 删除账号记录
	if err := global.CSMDB.Delete(&account).Error; err != nil {
		logger.Error("Failed to delete cloud vendor account", zap.Error(err))
		return fmt.Errorf("failed to delete account: %w", err)
	}

	logger.Info("Cloud vendor account deleted successfully",
		zap.String("manage_type", string(account.ManageType)))

	return nil
}

// VerifyCloudVendorAccount 验证云厂商账号凭证
// Admin 用户可以验证所有账号，非 admin 用户只能验证自己的账号
func (s *AccountService) VerifyCloudVendorAccount(ctx context.Context, req *dto.VerifyCloudVendorAccountRequest) (*dto.VerifyCloudVendorAccountResponse, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	currentUserID := csm_ctx.GetUserID(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.String("current_user_id", currentUserID),
		zap.String("account_id", req.ID),
		zap.Bool("is_operator", isOperator))

	parsedID, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, errors.New("invalid account ID format")
	}

	// 1. 获取账号信息
	var account model.CloudVendorAccount
	if err := global.CSMDB.First(&account, "id = ?", parsedID).Error; err != nil {
		logger.Error("Cloud vendor account not found", zap.Error(err))
		return nil, fmt.Errorf("account not found: %w", err)
	}

	// 非 admin 用户只能验证自己的账号
	if !isOperator && account.UserID != currentUserID {
		logger.Warn("Access denied: user can only verify their own accounts")
		return nil, errors.New("access denied")
	}

	// 2. 直接使用认证信息验证连接（暂不解密）
	_ = account.Credentials

	// 3. 获取 SDK 驱动尝试验证连接
	driver, err := s.sdkManager.GetDriver(ctx, account.ID.String(), enums.ResourceTypeDNS)
	if err != nil {
		logger.Error("Failed to get SDK driver", zap.Error(err))
		return &dto.VerifyCloudVendorAccountResponse{
			Verified: false,
			Message:  fmt.Sprintf("Failed to connect: %v", err),
		}, nil
	}

	// 4. 验证连接（不同类型账号验证方式不同，这里以 DNS 为例）
	if driver != nil {
		validate, err := driver.Validate(ctx)
		if err != nil {
			logger.Error("Failed to validate connection", zap.Error(err))
			return &dto.VerifyCloudVendorAccountResponse{
				Verified: false,
				Message:  fmt.Sprintf("Failed to validate connection: %v", err),
			}, nil
		}
		account.Verified = validate.Valid
		account.VerifiedAt = new(time.Now().Unix())
		if err := global.CSMDB.Save(&account).Error; err != nil {
			logger.Warn("Failed to update verification status", zap.Error(err))
		}
		if !validate.Valid {
			logger.Info("Cloud vendor account verified failed")
			return &dto.VerifyCloudVendorAccountResponse{
				Verified: false,
				Message:  fmt.Sprintf("Failed to validate connection: %v", validate.Message),
			}, nil
		}

		logger.Info("Cloud vendor account verified successfully")

		return &dto.VerifyCloudVendorAccountResponse{
			Verified: true,
			Message:  "Verification successful",
		}, nil
	}

	return &dto.VerifyCloudVendorAccountResponse{
		Verified: false,
		Message:  "Verification failed",
	}, nil
}

// ApplyCloudVendorAccount 申请云厂商账号（平台托管模式）
func (s *AccountService) ApplyCloudVendorAccount(ctx context.Context, req *dto.ApplyCloudVendorAccountRequest) (*model.CloudVendorApply, error) {
	userID := csm_ctx.GetUserID(ctx)
	if userID == "" {
		userID = req.UserID // 使用请求参数中的 UserID 作为备用
	}
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	// 1. 验证必填字段
	if userID == "" {
		return nil, errors.New("user_id is required")
	}
	if req.VendorType == "" {
		return nil, errors.New("vendor_type is required")
	}
	if req.AccountName == "" {
		return nil, errors.New("account_name is required")
	}

	// 2. 创建申请记录
	apply := model.CloudVendorApply{
		UserID:       userID,
		VendorType:   enums.CloudVendorType(req.VendorType),
		CompanyName:  req.CompanyName,
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
		ApplyStatus:  enums.ApplyStatusPending,
	}

	if err := global.CSMDB.Create(&apply).Error; err != nil {
		logger.Error("Failed to create cloud vendor apply", zap.Error(err))
		return nil, fmt.Errorf("failed to create apply: %w", err)
	}

	logger.Info("Cloud vendor account application submitted successfully",
		zap.String("apply_id", apply.ID.String()))

	return &apply, nil
}

// AuditCloudVendorApply 审核云厂商账号申请
func (s *AccountService) AuditCloudVendorApply(ctx context.Context, req *dto.AuditCloudVendorApplyRequest) (*model.CloudVendorApply, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.String("apply_id", req.ID))

	parsedID, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, errors.New("invalid apply ID format")
	}

	// 1. 获取申请记录
	var apply model.CloudVendorApply
	if err := global.CSMDB.First(&apply, "id = ?", parsedID).Error; err != nil {
		logger.Error("Cloud vendor apply not found", zap.Error(err))
		return nil, fmt.Errorf("apply not found: %w", err)
	}

	// 2. 检查申请状态
	if apply.ApplyStatus != enums.ApplyStatusPending {
		logger.Error("Apply is not in pending status", zap.String("current_status", string(apply.ApplyStatus)))
		return nil, errors.New("apply is not in pending status")
	}

	// 3. 更新审核信息
	apply.ApplyStatus = enums.ApplyStatus(req.AuditStatus)
	apply.AuditRemark = req.AuditRemark
	apply.AuditorID = req.AuditorID
	apply.AuditedAt = new(time.Now().Unix())

	var accountId string

	// 4. 如果审核通过，更新为开通中状态
	if req.AuditStatus == string(enums.ApplyStatusApproved) {
		apply.ApplyStatus = enums.ApplyStatusOpening

		// 创建云厂商账号记录（待录入密钥）
		account, err := s.createCloudVendorAccountAfterApproval(ctx, &apply)
		if err != nil {
			logger.Error("Failed to create cloud vendor account after approval", zap.Error(err))
			return nil, fmt.Errorf("failed to create account: %w", err)
		}
		accountId = account.ID.String()
		logger.Info("Cloud vendor account created successfully, waiting for credentials input",
			zap.String("account_id", account.ID.String()))
	}

	// 5. 保存审核结果
	apply.AccountID = accountId
	if err := global.CSMDB.Save(&apply).Error; err != nil {
		logger.Error("Failed to save audit result", zap.Error(err))
		return nil, fmt.Errorf("failed to save audit result: %w", err)
	}

	logger.Info("Cloud vendor apply audited successfully",
		zap.String("audit_status", req.AuditStatus))

	return &apply, nil
}

// InputCloudVendorCredentials 录入云厂商账号密钥（审批后）
func (s *AccountService) InputCloudVendorCredentials(ctx context.Context, req *dto.InputCloudVendorCredentialsRequest) (*dto.InputCloudVendorCredentialsResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.String("account_id", req.AccountID))

	// 1. 解析账号 ID
	parsedAccountID, err := uuid.Parse(req.AccountID)
	if err != nil {
		return nil, errorx.New(errorx.CodeInvalidParam, "invalid account ID format")
	}

	// 2. 获取账号记录
	var account model.CloudVendorAccount
	if err := global.CSMDB.First(&account, "id = ?", parsedAccountID).Error; err != nil {
		logger.Error("Cloud vendor account not found", zap.Error(err))
		return nil, errorx.New(errorx.CodeInvalidParam, "account not found")
	}

	// 3. 检查是否为待录入状态
	if account.ApplyStatus != enums.ApplyStatusOpening {
		logger.Error("Account is not in opening status", zap.String("apply_status", string(account.ApplyStatus)))
		return nil, errors.New("account is not in opening status")
	}

	// 4. 验证凭证（调用云厂商 API）
	account.Credentials = req.Credentials
	verified, err := s.verifyCredentials(ctx, &account)
	if err != nil {
		logger.Warn("Credentials verification failed", zap.Error(err))
		account.Verified = false
	} else {
		account.Verified = verified
		if verified {
			account.VerifiedAt = new(time.Now().Unix())
		}
	}

	// 5. 保存更新
	account.ApplyStatus = enums.ApplyStatusOpened
	if err := global.CSMDB.Save(&account).Error; err != nil {
		logger.Error("Failed to save account credentials", zap.Error(err))
		return nil, fmt.Errorf("failed to save credentials: %w", err)
	}
	logger.Info("Cloud vendor credentials input successfully",
		zap.Bool("verified", account.Verified),
		zap.String("apply_status", string(account.ApplyStatus)))

	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, errorx.New(errorx.CodeInvalidParam, "invalid ID format")
	}
	var apply model.CloudVendorApply
	if err := global.CSMDB.First(&apply, "id = ?", id).Error; err != nil {
		logger.Error("Apply not found", zap.Error(err))
		return nil, errorx.New(errorx.CodeInvalidParam, "apply not found")
	}
	apply.ApplyStatus = enums.ApplyStatusOpened

	if err := global.CSMDB.Save(&apply).Error; err != nil {
		logger.Error("Failed to save apply", zap.Error(err))
		return nil, fmt.Errorf("failed to save apply: %w", err)
	}
	logger.Info("Apply updated successfully",
		zap.String("apply_id", apply.ID.String()))

	return &dto.InputCloudVendorCredentialsResponse{
		Account:  &account,
		Verified: account.Verified,
	}, nil
}

// ListCloudVendorApplies 获取云厂商账号申请列表
func (s *AccountService) ListCloudVendorApplies(ctx context.Context, req *dto.ListCloudVendorAppliesRequest) (*dto.ListCloudVendorAppliesResponse, error) {
	userID := csm_ctx.GetUserID(ctx)
	requestID := csm_ctx.GetRequestID(ctx)
	logger := log.GetLogger().With(
		zap.String("user_id", userID),
		zap.String("request_id", requestID),
		zap.Any("request", req))

	query := global.CSMDB.Model(&model.CloudVendorApply{})

	// 条件过滤
	if req.UserID != "" {
		query = query.Where("user_id = ?", req.UserID)
	}
	if req.VendorType != "" {
		query = query.Where("vendor_type = ?", req.VendorType)
	}
	if req.ApplyStatus != nil {
		query = query.Where("apply_status = ?", *req.ApplyStatus)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Error("Failed to count cloud vendor applies", zap.Error(err))
		return nil, err
	}

	var applies []model.CloudVendorApply
	offset := int((req.Page - 1) * req.PageSize)
	if err := query.Offset(offset).Limit(int(req.PageSize)).Order("created_at DESC").Find(&applies).Error; err != nil {
		logger.Error("Failed to list cloud vendor applies", zap.Error(err))
		return nil, err
	}

	applyInfos := make([]dto.CloudVendorApplyInfo, 0, len(applies))
	for _, apply := range applies {
		applyInfos = append(applyInfos, dto.CloudVendorApplyInfo{
			CloudVendorApply: apply,
		})
	}

	logger.Info("List cloud vendor applies successfully",
		zap.Int64("total", total),
		zap.Int("count", len(applyInfos)))

	return &dto.ListCloudVendorAppliesResponse{
		Applies: applyInfos,
		Total:   total,
	}, nil
}

// GetAccountStatistics 获取云厂商账号统计信息（按厂商类型分类统计 + 总量统计）
// Admin 用户统计所有账号，非 admin 用户只统计自己的账号
func (s *AccountService) GetAccountStatistics(ctx context.Context, req *dto.GetAccountStatisticsRequest) (*dto.GetAccountStatisticsResponse, error) {
	requestID := csm_ctx.GetRequestID(ctx)
	isOperator := csm_ctx.IsOperator(ctx)
	logger := log.GetLogger().With(
		zap.String("request_id", requestID),
		zap.Bool("is_operator", isOperator),
		zap.Any("request", req))

	// 决定统计范围：admin 统计所有，非 admin 统计自己的
	var queryUserID string
	if isOperator {
		queryUserID = req.UserID // admin 可以指定用户
	} else {
		queryUserID = csm_ctx.GetUserID(ctx) // 非 admin 强制统计自己的
	}

	logger = logger.With(zap.String("query_user_id", queryUserID))

	query := global.CSMDB.Model(&model.CloudVendorAccount{})

	// 如果指定了 UserID，则只统计该用户的账号
	if queryUserID != "" {
		query = query.Where("user_id = ?", queryUserID)
	}

	// 1. 全局汇总统计（使用 GROUP BY () 进行无分组聚合）
	type GlobalStat struct {
		Total      int64 `gorm:"column:total"`
		Enabled    int64 `gorm:"column:enabled"`
		Disabled   int64 `gorm:"column:disabled"`
		Verified   int64 `gorm:"column:verified"`
		Unverified int64 `gorm:"column:unverified"`
	}

	var globalStat GlobalStat
	if err := query.Select(`
		COUNT(*) as total,
		SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as enabled,
		SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as disabled,
		SUM(CASE WHEN verified = ? THEN 1 ELSE 0 END) as verified,
		SUM(CASE WHEN verified = ? THEN 1 ELSE 0 END) as unverified
	`, enums.AccountStatusEnabled, enums.AccountStatusDisabled, true, false).
		Scan(&globalStat).Error; err != nil {
		logger.Error("Failed to count global statistics", zap.Error(err))
		return nil, fmt.Errorf("failed to count global statistics: %w", err)
	}

	// 2. 按厂商类型分组统计
	type VendorStat struct {
		VendorType string `gorm:"column:vendor_type"`
		Total      int64  `gorm:"column:total"`
		Enabled    int64  `gorm:"column:enabled"`
		Disabled   int64  `gorm:"column:disabled"`
		Verified   int64  `gorm:"column:verified"`
	}

	var vendorStats []VendorStat
	if err := query.Select(`
		vendor_type,
		COUNT(*) as total,
		SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as enabled,
		SUM(CASE WHEN status = ? THEN 1 ELSE 0 END) as disabled,
		SUM(CASE WHEN verified = ? THEN 1 ELSE 0 END) as verified
	`, enums.AccountStatusEnabled, enums.AccountStatusDisabled, true).
		Group("vendor_type").
		Scan(&vendorStats).Error; err != nil {
		logger.Error("Failed to group by vendor type", zap.Error(err))
		return nil, fmt.Errorf("failed to group by vendor type: %w", err)
	}

	// 3. 转换为响应格式
	totalByVendor := make([]dto.VendorTypeStatistic, 0, len(vendorStats))
	for _, stat := range vendorStats {
		// 获取厂商名称（从枚举或配置中获取）
		vendorName := getVendorName(stat.VendorType)

		totalByVendor = append(totalByVendor, dto.VendorTypeStatistic{
			VendorType: stat.VendorType,
			VendorName: vendorName,
			Total:      stat.Total,
			Enabled:    stat.Enabled,
			Disabled:   stat.Disabled,
			Verified:   stat.Verified,
			Unverified: stat.Total - stat.Verified,
		})
	}

	logger.Info("Get account statistics successfully",
		zap.Int64("total", globalStat.Total),
		zap.Int("vendor_types", len(totalByVendor)))

	return &dto.GetAccountStatisticsResponse{
		TotalAccounts:   globalStat.Total,
		TotalByVendor:   totalByVendor,
		EnabledCount:    globalStat.Enabled,
		DisabledCount:   globalStat.Disabled,
		VerifiedCount:   globalStat.Verified,
		UnverifiedCount: globalStat.Unverified,
	}, nil
}

// createCloudVendorAccountAfterApproval 审批通过后创建云厂商账号记录（待录入密钥）
func (s *AccountService) createCloudVendorAccountAfterApproval(ctx context.Context, apply *model.CloudVendorApply) (*model.CloudVendorAccount, error) {
	logger := log.GetLogger().With(
		zap.String("apply_id", apply.ID.String()),
		zap.String("user_id", apply.UserID))

	// 生成账号名称（默认格式：厂商类型 - 联系人名 - 时间戳）
	accountName := fmt.Sprintf("%s-%s-%d",
		apply.VendorType,
		apply.ContactName,
		time.Now().Unix())

	// 创建账号记录（Credentials 为空，等待管理员录入）
	account := &model.CloudVendorAccount{
		UserID:          apply.UserID,
		VendorType:      apply.VendorType,
		ManageType:      enums.AccountManageTypeApply, // 申请模式
		AccountName:     accountName,
		AccountVendorID: "", // 暂时为空，录入密钥时填写
		AccountEmail:    apply.ContactEmail,
		Credentials:     "", // 空凭证，等待录入
		PlatformUserID:  apply.UserID,
		ApplyStatus:     apply.ApplyStatus, // 同步申请状态（Opening）
		ApplyRemark:     apply.AuditRemark,
		Status:          enums.AccountStatusEnabled,
		Verified:        false, // 未验证，需要录入密钥后验证
		Region:          "",    // 默认区域，可在录入时指定
		Resources:       "[]",  // 初始化为空 JSON 数组
		Description:     fmt.Sprintf("由申请单 %s 自动生成", apply.ID.String()),
	}

	// 保存账号记录
	if err := global.CSMDB.Create(account).Error; err != nil {
		logger.Error("Failed to create cloud vendor account", zap.Error(err))
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	logger.Info("Cloud vendor account created successfully (pending credentials)",
		zap.String("account_id", account.ID.String()))

	return account, nil
}

// verifyCredentials 验证云厂商凭证（调用对应厂商 API）
func (s *AccountService) verifyCredentials(ctx context.Context, account *model.CloudVendorAccount) (bool, error) {
	logger := log.GetLogger().With(zap.String("account_id", account.ID.String()))

	// 直接使用传入的 account 参数创建驱动实例，避免重复查询数据库
	driver, err := s.sdkManager.CreateDriverFromAccount(account, enums.ResourceTypeCDN)
	if err != nil {
		logger.Error("Failed to create SDK driver for verification", zap.Error(err))
		return false, fmt.Errorf("failed to create driver: %w", err)
	}

	valid, err := driver.Validate(ctx)
	if err != nil {
		logger.Error("Credentials validation failed", zap.Error(err))
		return false, err
	}
	if !valid.Valid {
		logger.Warn("Invalid credentials")
		return false, errors.New("invalid credentials")
	}

	logger.Info("Credentials verified successfully")
	return true, nil
}

// hasDependentResources 检查账号是否有依赖的资源（TODO: 实现）
func (s *AccountService) hasDependentResources(accountID int64) (bool, error) {
	// TODO: 检查 CDN、DNS、存储等资源是否依赖此账号
	return false, nil
}

// getVendorName 根据厂商类型编码获取厂商名称
func getVendorName(vendorType string) string {
	vendorNames := map[string]string{
		"Aliyun":     "阿里云",
		"Tencent":    "腾讯云",
		"Huawei":     "华为云",
		"Aws":        "亚马逊 AWS",
		"Azure":      "微软 Azure",
		"GCP":        "谷歌云",
		"Cloudflare": "Cloudflare",
	}

	if name, ok := vendorNames[vendorType]; ok {
		return name
	}
	return vendorType // 如果没有找到映射，返回原始编码
}

// ListUserIdsByVendor 根据厂商类型获取所有用户ID列表（去重）
func (s *AccountService) ListUserIdsByVendor(ctx context.Context, vendorType string) ([]string, error) {
	logger := log.GetLogger().With(zap.String("vendor_type", vendorType))

	var userIDs []string
	if err := global.CSMDB.WithContext(ctx).
		Model(&model.CloudVendorAccount{}).
		Where("vendor_type = ?", vendorType).
		Distinct("user_id").
		Pluck("user_id", &userIDs).Error; err != nil {
		logger.Error("Failed to list user IDs by vendor", zap.Error(err))
		return nil, fmt.Errorf("failed to list user IDs by vendor: %w", err)
	}

	logger.Info("List user IDs by vendor successfully",
		zap.String("vendor_type", vendorType),
		zap.Int("count", len(userIDs)))

	return userIDs, nil
}

// ListUserIdsByAccountId 根据云厂商账号ID获取关联的用户ID列表（为后续一对多绑定预留）
func (s *AccountService) ListUserIdsByAccountId(ctx context.Context, accountID string) ([]string, error) {
	logger := log.GetLogger().With(zap.String("account_id", accountID))

	parsedID, err := uuid.Parse(accountID)
	if err != nil {
		return nil, errors.New("invalid account ID format")
	}

	var userIDs []string
	if err := global.CSMDB.WithContext(ctx).
		Model(&model.CloudVendorAccount{}).
		Where("id = ?", parsedID).
		Pluck("user_id", &userIDs).Error; err != nil {
		logger.Error("Failed to list user IDs by account ID", zap.Error(err))
		return nil, fmt.Errorf("failed to list user IDs by account ID: %w", err)
	}

	logger.Info("List user IDs by account ID successfully",
		zap.String("account_id", accountID),
		zap.Int("count", len(userIDs)))

	return userIDs, nil
}
