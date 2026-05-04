package service

import (
	"context"
	"errors"
	"time"

	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RolePolicyService 角色策略关联服务
type RolePolicyService struct {
	pb.UnimplementedRolePolicyServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewRolePolicyService 创建角色策略服务实例
func NewRolePolicyService() *RolePolicyService {
	return &RolePolicyService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// AddRolePolicy 为角色批量绑定策略
func (s *RolePolicyService) AddRolePolicy(ctx context.Context, req *pb.AddRolePolicyRequest) (*pb.AddRolePolicyResponse, error) {
	// 校验请求参数、解析并去重 UUID
	roleUUID, policyUUIDs, err := validateAddRolePolicyRequest(req)
	if err != nil {
		return nil, err
	}

	// 检查角色是否存在
	var roleCount int64
	if err = global.CSMDB.WithContext(ctx).Model(&model.Role{}).Where("id = ?", req.RoleId).Count(&roleCount).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 校验角色失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定策略失败")
	}
	if roleCount == 0 {
		return nil, errorx.New(10043, "角色不存在")
	}

	// 校验所有策略存在
	var policyCount int64
	err = global.CSMDB.WithContext(ctx).Model(&model.Policy{}).
		Where("id IN ?", req.PolicyIds).Count(&policyCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 校验策略失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定策略失败")
	}
	if int(policyCount) != len(policyUUIDs) {
		return nil, errorx.New(10044, "存在不合法的策略 ID")
	}

	// 查询角色已绑定的策略，过滤重复
	var existPolicyIDs []string
	err = global.CSMDB.WithContext(ctx).Model(&model.RolePolicy{}).
		Select("policy_id").
		Where("role_id = ? AND policy_id IN ?", req.RoleId, req.PolicyIds).
		Pluck("policy_id", &existPolicyIDs).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 检查策略关联失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定策略失败")
	}

	existSet := make(map[string]struct{}, len(existPolicyIDs))
	for _, pid := range existPolicyIDs {
		existSet[pid] = struct{}{}
	}

	// 过滤掉已绑定的策略，构造待插入记录
	toCreate := make([]model.RolePolicy, 0, len(policyUUIDs))
	for _, policyUUID := range policyUUIDs {
		if _, ok := existSet[policyUUID.String()]; ok {
			continue
		}
		toCreate = append(toCreate, model.RolePolicy{RoleID: roleUUID, PolicyID: policyUUID})
	}

	if len(toCreate) == 0 {
		return &pb.AddRolePolicyResponse{}, nil
	}

	err = global.CSMDB.WithContext(ctx).Create(&toCreate).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 绑定策略失败", zap.String("role_id", req.RoleId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定策略失败")
	}

	s.logger.WithTraceID(ctx).Info("[角色策略] 批量绑定成功", zap.String("role_id", req.RoleId), zap.Int("count", len(toCreate)))
	return &pb.AddRolePolicyResponse{}, nil
}

// RemoveRolePolicy 解绑角色的某个策略
func (s *RolePolicyService) RemoveRolePolicy(ctx context.Context, req *pb.RemoveRolePolicyRequest) (*pb.RemoveRolePolicyResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10040, "关联记录 ID 不能为空")
	}

	result := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).Delete(&model.RolePolicy{})
	if result.Error != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 解绑策略失败", zap.String("id", req.Id), zap.Error(result.Error))
		return nil, errorx.New(errorx.CodeInternalError, "解绑策略失败")
	}
	if result.RowsAffected == 0 {
		return nil, errorx.New(10046, "关联记录不存在")
	}

	s.logger.WithTraceID(ctx).Info("[角色策略] 解绑成功", zap.String("id", req.Id))
	return &pb.RemoveRolePolicyResponse{}, nil
}

// UpdateRolePolicy 修改角色策略关联记录
func (s *RolePolicyService) UpdateRolePolicy(ctx context.Context, req *pb.UpdateRolePolicyRequest) (*pb.UpdateRolePolicyResponse, error) {
	if req.Id == "" || req.PolicyId == "" {
		return nil, errorx.New(10040, "关联记录 ID 和策略 ID 不能为空")
	}

	policyUUID, err := uuid.Parse(req.PolicyId)
	if err != nil {
		return nil, errorx.New(10042, "无效的策略 ID 格式")
	}

	var record model.RolePolicy
	if err = global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10046, "关联记录不存在")
		}
		s.logger.WithTraceID(ctx).Error("[角色策略] 查询关联记录失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改策略失败")
	}

	// 检查新策略是否存在
	var policyCount int64
	if err = global.CSMDB.WithContext(ctx).Model(&model.Policy{}).Where("id = ?", req.PolicyId).Count(&policyCount).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 校验策略失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改策略失败")
	}
	if policyCount == 0 {
		return nil, errorx.New(10044, "策略不存在")
	}

	// 检查该角色是否已绑定新策略（避免重复）
	var existCount int64
	if err = global.CSMDB.WithContext(ctx).Model(&model.RolePolicy{}).
		Where("role_id = ? AND policy_id = ? AND id != ?", record.RoleID, req.PolicyId, req.Id).Count(&existCount).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 检查关联失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改策略失败")
	}
	if existCount > 0 {
		return nil, errorx.New(10045, "该角色已绑定此策略")
	}

	record.PolicyID = policyUUID
	if err = global.CSMDB.WithContext(ctx).Save(&record).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 修改策略失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改策略失败")
	}

	s.logger.WithTraceID(ctx).Info("[角色策略] 修改成功", zap.String("id", req.Id), zap.String("policy_id", req.PolicyId))
	return &pb.UpdateRolePolicyResponse{}, nil
}

// GetRolePolicyListByRoleId 获取角色绑定的策略列表
func (s *RolePolicyService) GetRolePolicyListByRoleId(ctx context.Context, req *pb.GetRolePolicyListByRoleIdRequest) (*pb.GetRolePolicyListByRoleIdResponse, error) {
	if req.RoleId == "" {
		return nil, errorx.New(10040, "角色 ID 不能为空")
	}

	// 查询角色策略关联记录
	var records []model.RolePolicy
	if err := global.CSMDB.WithContext(ctx).Where("role_id = ?", req.RoleId).Find(&records).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 查询角色策略失败", zap.String("role_id", req.RoleId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询策略失败")
	}

	if len(records) == 0 {
		return &pb.GetRolePolicyListByRoleIdResponse{RolePolicies: []*pb.RolePolicyRecord{}}, nil
	}

	// 查询角色详情
	var role model.Role
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.RoleId).First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10041, "角色不存在")
		}
		s.logger.WithTraceID(ctx).Error("[角色策略] 查询角色详情失败", zap.String("role_id", req.RoleId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询策略失败")
	}
	pbRole := modelRoleToPb(&role)

	// 收集所有 policy_id，批量查询策略详情
	policyIDs := make([]string, 0, len(records))
	for i := range records {
		policyIDs = append(policyIDs, records[i].PolicyID.String())
	}

	var policies []model.Policy
	err = global.CSMDB.WithContext(ctx).Where("id IN ?", policyIDs).Order("created_at DESC").Find(&policies).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[角色策略] 批量查询策略详情失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询策略失败")
	}

	policyMap := make(map[string]*model.Policy, len(policies))
	for i := range policies {
		policyMap[policies[i].ID.String()] = &policies[i]
	}

	// 组装响应
	pbRecords := make([]*pb.RolePolicyRecord, 0, len(records))
	for i := range records {
		rec := modelRolePolicyToPb(&records[i])
		rec.Role = pbRole
		if policy, ok := policyMap[records[i].PolicyID.String()]; ok {
			rec.Policy = modelPolicyToPb(policy)
		}
		pbRecords = append(pbRecords, rec)
	}

	return &pb.GetRolePolicyListByRoleIdResponse{RolePolicies: pbRecords}, nil
}

func modelRolePolicyToPb(r *model.RolePolicy) *pb.RolePolicyRecord {
	return &pb.RolePolicyRecord{
		Id:        r.ID.String(),
		RoleId:    r.RoleID.String(),
		PolicyId:  r.PolicyID.String(),
		CreatedAt: r.CreatedAt.Format(time.DateTime),
	}
}

// validateAddRolePolicyRequest 校验 AddRolePolicy 请求参数
func validateAddRolePolicyRequest(req *pb.AddRolePolicyRequest) (roleUUID uuid.UUID, policyUUIDs []uuid.UUID, err error) {
	if req.RoleId == "" {
		return uuid.Nil, nil, errorx.New(10040, "角色 ID 不能为空")
	}
	if len(req.PolicyIds) == 0 {
		return uuid.Nil, nil, errorx.New(10040, "策略 ID 列表不能为空")
	}

	roleUUID, err = uuid.Parse(req.RoleId)
	if err != nil {
		return uuid.Nil, nil, errorx.New(10041, "无效的角色 ID 格式")
	}

	policyUUIDs, err = parseAndDeduplicatePolicyIDs(req.PolicyIds)
	if err != nil {
		return uuid.Nil, nil, err
	}

	return roleUUID, policyUUIDs, nil
}

// parseAndDeduplicatePolicyIDs 校验策略 ID 列表的 UUID 格式并去除重复项
func parseAndDeduplicatePolicyIDs(policyIDs []string) ([]uuid.UUID, error) {
	seen := make(map[string]struct{}, len(policyIDs))
	result := make([]uuid.UUID, 0, len(policyIDs))
	for _, pid := range policyIDs {
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		policyUUID, err := uuid.Parse(pid)
		if err != nil {
			return nil, errorx.New(10042, "无效的策略 ID 格式："+pid)
		}
		result = append(result, policyUUID)
	}
	return result, nil
}
