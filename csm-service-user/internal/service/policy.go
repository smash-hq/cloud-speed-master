package service

import (
	"context"
	"csm-common/log"
	"encoding/json"
	"errors"
	"time"

	"csm-common/errorx"
	"csm-common/global"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PolicyService 策略服务
type PolicyService struct {
	pb.UnimplementedPolicyServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewPolicyService 创建策略服务实例
func NewPolicyService() *PolicyService {
	return &PolicyService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// CreatePolicy 创建策略
func (s *PolicyService) CreatePolicy(ctx context.Context, req *pb.CreatePolicyRequest) (*pb.CreatePolicyResponse, error) {
	if req.Name == "" || req.DisplayName == "" {
		return nil, errorx.New(10030, "策略标识和显示名称不能为空")
	}
	if req.PolicyDocument == "" {
		return nil, errorx.New(10031, "策略文档不能为空")
	}
	if !json.Valid([]byte(req.PolicyDocument)) {
		return nil, errorx.New(10032, "策略文档格式错误，必须为合法的 JSON")
	}

	var count int64
	err := global.CSMDB.WithContext(ctx).Model(&model.Policy{}).Where("name = ?", req.Name).Count(&count).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 检查策略名称失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建策略失败")
	}
	if count > 0 {
		return nil, errorx.New(10033, "策略标识已存在")
	}

	policy := &model.Policy{
		Name:           req.Name,
		DisplayName:    req.DisplayName,
		PolicyDocument: json.RawMessage(req.PolicyDocument),
	}
	if req.Type != "" {
		policy.Type = req.Type
	}
	if req.Description != "" {
		policy.Description = &req.Description
	}

	err = global.CSMDB.WithContext(ctx).Create(policy).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 创建策略失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建策略失败")
	}

	s.logger.WithTraceID(ctx).Info("[策略] 创建成功", zap.String("id", policy.ID.String()), zap.String("name", policy.Name))
	return &pb.CreatePolicyResponse{}, nil
}

// UpdatePolicy 更新策略
func (s *PolicyService) UpdatePolicy(ctx context.Context, req *pb.UpdatePolicyRequest) (*pb.UpdatePolicyResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10034, "策略 ID 不能为空")
	}

	var policy model.Policy
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&policy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10035, "策略不存在")
		}
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.DisplayName != "" {
		updates["display_name"] = req.DisplayName
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.PolicyDocument != "" {
		if !json.Valid([]byte(req.PolicyDocument)) {
			return nil, errorx.New(10032, "策略文档格式错误，必须为合法的 JSON")
		}
		updates["policy_document"] = json.RawMessage(req.PolicyDocument)
	}

	if len(updates) == 0 {
		return &pb.UpdatePolicyResponse{}, nil
	}

	err = global.CSMDB.WithContext(ctx).Model(&policy).Updates(updates).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 更新策略失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "更新策略失败")
	}

	s.logger.WithTraceID(ctx).Info("[策略] 更新成功", zap.String("id", req.Id))
	return &pb.UpdatePolicyResponse{}, nil
}

// DeletePolicy 删除策略
func (s *PolicyService) DeletePolicy(ctx context.Context, req *pb.DeletePolicyRequest) (*pb.DeletePolicyResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10034, "策略 ID 不能为空")
	}

	var policy model.Policy
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&policy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10035, "策略不存在")
		}
		return nil, err
	}

	//if policy.Type == "system" {
	//	return nil, errorx.New(10036, "系统内置策略不允许删除")
	//}

	err = global.CSMDB.WithContext(ctx).Delete(&policy).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 删除策略失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除策略失败")
	}

	s.logger.WithTraceID(ctx).Info("[策略] 删除成功", zap.String("id", req.Id))
	return &pb.DeletePolicyResponse{}, nil
}

// GetPolicy 获取单个策略
func (s *PolicyService) GetPolicy(ctx context.Context, req *pb.GetPolicyRequest) (*pb.GetPolicyResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10034, "策略 ID 不能为空")
	}

	var policy model.Policy
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&policy).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10035, "策略不存在")
		}
		s.logger.WithTraceID(ctx).Error("[策略] 查询策略失败", zap.String("id", req.Id), zap.Error(err))
		return nil, err
	}

	return &pb.GetPolicyResponse{Policy: modelPolicyToPb(&policy)}, nil
}

// ListPolicies 分页查询策略列表
func (s *PolicyService) ListPolicies(ctx context.Context, req *pb.ListPoliciesRequest) (*pb.ListPoliciesResponse, error) {
	page := int32(1)
	pageSize := int32(10)
	if req.Pagination != nil {
		if req.Pagination.Page > 0 {
			page = req.Pagination.Page
		}
		if req.Pagination.PageSize > 0 {
			pageSize = req.Pagination.PageSize
		}
	}

	query := global.CSMDB.WithContext(ctx).Model(&model.Policy{})
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 查询策略总数失败", zap.Error(err))
		return nil, err
	}

	var policies []model.Policy
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&policies).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[策略] 查询策略列表失败", zap.Error(err))
		return nil, err
	}

	pbPolicies := make([]*pb.Policy, 0, len(policies))
	for i := range policies {
		pbPolicies = append(pbPolicies, modelPolicyToPb(&policies[i]))
	}

	return &pb.ListPoliciesResponse{
		Policies: pbPolicies,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: int32((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}, nil
}

// modelPolicyToPb 将 model.Policy 转换为 pb.Policy
func modelPolicyToPb(p *model.Policy) *pb.Policy {
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	return &pb.Policy{
		Id:             p.ID.String(),
		CreatedAt:      p.CreatedAt.Format(time.DateTime),
		UpdatedAt:      p.UpdatedAt.Format(time.DateTime),
		Name:           p.Name,
		DisplayName:    p.DisplayName,
		Description:    desc,
		PolicyDocument: string(p.PolicyDocument),
		Type:           p.Type,
	}
}
