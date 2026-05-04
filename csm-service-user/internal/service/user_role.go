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

// UserRoleService 用户角色关联服务
type UserRoleService struct {
	pb.UnimplementedUserRoleServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewUserRoleService 创建用户角色服务实例
func NewUserRoleService() *UserRoleService {
	return &UserRoleService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// AddUserRole 用户添加角色
func (s *UserRoleService) AddUserRole(ctx context.Context, req *pb.AddUserRoleRequest) (*pb.AddUserRoleResponse, error) {
	// 校验请求参数、解析并去重 UUID
	userUUID, roleUUIDs, err := validateAddUserRoleRequest(req)
	if err != nil {
		return nil, err
	}

	// 校验所有角色存在
	var roleCount int64
	err = global.CSMDB.WithContext(ctx).Model(&model.Role{}).
		Where("id IN ?", req.RoleIds).Count(&roleCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 校验角色失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "添加角色失败")
	}
	if int(roleCount) != len(roleUUIDs) {
		return nil, errorx.New(10031, "存在不合法的角色 ID")
	}

	// 查询用户已有角色，过滤重复
	var existRoleIDs []string
	err = global.CSMDB.WithContext(ctx).Model(&model.UserRole{}).
		Select("role_id").
		Where("user_id = ? AND role_id IN ?", req.UserId, req.RoleIds).
		Pluck("role_id", &existRoleIDs).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 检查角色关联失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "添加角色失败")
	}

	existSet := make(map[string]struct{}, len(existRoleIDs))
	for _, rid := range existRoleIDs {
		existSet[rid] = struct{}{}
	}

	// 过滤掉用户已拥有的角色，构造待插入记录
	toCreate := make([]model.UserRole, 0, len(roleUUIDs))
	for _, roleUUID := range roleUUIDs {
		if _, ok := existSet[roleUUID.String()]; ok {
			continue
		}
		toCreate = append(toCreate, model.UserRole{UserID: userUUID, RoleID: roleUUID})
	}

	if len(toCreate) == 0 {
		return &pb.AddUserRoleResponse{}, nil
	}

	err = global.CSMDB.WithContext(ctx).Create(&toCreate).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 添加角色失败", zap.String("user_id", req.UserId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "添加角色失败")
	}

	s.logger.WithTraceID(ctx).Info("[用户角色] 批量添加成功", zap.String("user_id", req.UserId), zap.Int("count", len(toCreate)))
	return &pb.AddUserRoleResponse{}, nil
}

// RemoveUserRole 移除用户的某个角色
func (s *UserRoleService) RemoveUserRole(ctx context.Context, req *pb.RemoveUserRoleRequest) (*pb.RemoveUserRoleResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10030, "用户角色关联 ID 不能为空")
	}

	userRole := &model.UserRole{}
	result := global.CSMDB.WithContext(ctx).
		Where("id", req.Id).
		Delete(userRole)
	if result.Error != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 移除角色失败", zap.String("id", req.Id), zap.Error(result.Error))
		return nil, errorx.New(errorx.CodeInternalError, "移除角色失败")
	}
	if result.RowsAffected == 0 {
		return nil, errorx.New(10034, "用户未拥有该角色")
	}

	s.logger.WithTraceID(ctx).Info("[用户角色] 移除成功", zap.String("id", req.Id), zap.String("user_id", userRole.UserID.String()), zap.String("role_id", userRole.RoleID.String()))
	return &pb.RemoveUserRoleResponse{}, nil
}

// UpdateUserRole 修改用户角色关联记录的角色
func (s *UserRoleService) UpdateUserRole(ctx context.Context, req *pb.UpdateUserRoleRequest) (*pb.UpdateUserRoleResponse, error) {
	if req.Id == "" || req.RoleId == "" {
		return nil, errorx.New(10030, "关联记录 ID 和角色 ID 不能为空")
	}

	roleUUID, err := uuid.Parse(req.RoleId)
	if err != nil {
		return nil, errorx.New(10033, "无效的角色 ID 格式")
	}

	var record model.UserRole
	err = global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10036, "用户角色关联记录不存在")
		}
		s.logger.WithTraceID(ctx).Error("[用户角色] 查询关联记录失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改角色失败")
	}

	// 检查新角色是否存在
	var roleCount int64
	err = global.CSMDB.WithContext(ctx).Model(&model.Role{}).Where("id = ?", req.RoleId).Count(&roleCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 校验角色失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改角色失败")
	}
	if roleCount == 0 {
		return nil, errorx.New(10031, "角色不存在")
	}

	// 检查该用户是否已有新角色（避免重复）
	var existCount int64
	err = global.CSMDB.WithContext(ctx).Model(&model.UserRole{}).
		Where("user_id = ? AND role_id = ? AND id != ?", record.UserID, req.RoleId, req.Id).Count(&existCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 检查角色关联失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改角色失败")
	}
	if existCount > 0 {
		return nil, errorx.New(10035, "用户已拥有该角色")
	}

	record.RoleID = roleUUID
	err = global.CSMDB.WithContext(ctx).Save(&record).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 修改角色失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "修改角色失败")
	}

	s.logger.WithTraceID(ctx).Info("[用户角色] 修改成功", zap.String("id", req.Id), zap.String("role_id", req.RoleId))
	return &pb.UpdateUserRoleResponse{UserRole: modelUserRoleToPb(&record)}, nil
}

// GetUserRoles 获取用户的角色关联记录列表（含角色详情）
func (s *UserRoleService) GetUserRoles(ctx context.Context, req *pb.GetUserRolesRequest) (*pb.GetUserRolesResponse, error) {
	if req.UserId == "" {
		return nil, errorx.New(10030, "用户 ID 不能为空")
	}

	// 查询用户角色关联记录
	var records []model.UserRole
	err := global.CSMDB.WithContext(ctx).
		Where("user_id = ?", req.UserId).
		Order("created_at DESC").
		Find(&records).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户角色] 查询用户角色失败", zap.String("user_id", req.UserId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询角色失败")
	}

	// 收集所有角色 ID，批量查询角色详情
	roleIDs := make([]string, 0, len(records))
	for i := range records {
		roleIDs = append(roleIDs, records[i].RoleID.String())
	}

	roleMap := make(map[string]*model.Role, len(roleIDs))
	if len(roleIDs) > 0 {
		var roles []model.Role
		if err = global.CSMDB.WithContext(ctx).Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
			s.logger.WithTraceID(ctx).Error("[用户角色] 批量查询角色详情失败", zap.Error(err))
			return nil, errorx.New(errorx.CodeInternalError, "查询角色失败")
		}
		for i := range roles {
			roleMap[roles[i].ID.String()] = &roles[i]
		}
	}

	// 组装响应，填充角色详情
	pbRecords := make([]*pb.UserRoleRecord, 0, len(records))
	for i := range records {
		rec := modelUserRoleToPb(&records[i])
		if role, ok := roleMap[records[i].RoleID.String()]; ok {
			rec.Role = modelRoleToPb(role)
		}
		pbRecords = append(pbRecords, rec)
	}

	return &pb.GetUserRolesResponse{UserRoles: pbRecords}, nil
}

func modelUserRoleToPb(r *model.UserRole) *pb.UserRoleRecord {
	return &pb.UserRoleRecord{
		Id:        r.ID.String(),
		UserId:    r.UserID.String(),
		RoleId:    r.RoleID.String(),
		CreatedAt: r.CreatedAt.Format(time.DateTime),
	}
}

// validateAddUserRoleRequest 校验 AddUserRole 请求参数
func validateAddUserRoleRequest(req *pb.AddUserRoleRequest) (userUUID uuid.UUID, roleUUIDs []uuid.UUID, err error) {
	if req.UserId == "" {
		return uuid.Nil, nil, errorx.New(10030, "用户 ID 不能为空")
	}
	if len(req.RoleIds) == 0 {
		return uuid.Nil, nil, errorx.New(10030, "角色 ID 列表不能为空")
	}

	userUUID, err = uuid.Parse(req.UserId)
	if err != nil {
		return uuid.Nil, nil, errorx.ErrInvalidParamUserID
	}

	roleUUIDs, err = parseAndDeduplicateRoleIDs(req.RoleIds)
	if err != nil {
		return uuid.Nil, nil, err
	}

	return userUUID, roleUUIDs, nil
}

// parseAndDeduplicateRoleIDs 校验角色 ID 列表的 UUID 格式并去除重复项
func parseAndDeduplicateRoleIDs(roleIDs []string) ([]uuid.UUID, error) {
	seen := make(map[string]struct{}, len(roleIDs))
	result := make([]uuid.UUID, 0, len(roleIDs))

	for _, rid := range roleIDs {
		if _, ok := seen[rid]; ok {
			continue
		}
		seen[rid] = struct{}{}
		roleUUID, err := uuid.Parse(rid)
		if err != nil {
			return nil, errorx.New(10033, "无效的角色 ID 格式："+rid)
		}
		result = append(result, roleUUID)
	}

	return result, nil
}
