package service

import (
	"context"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserGroupRelationService struct {
	pb.UnimplementedUserGroupRelationServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewUserGroupRelationService 创建用户分组关联服务实例。
func NewUserGroupRelationService() *UserGroupRelationService {
	return &UserGroupRelationService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// AddUserGroupRelation 为用户绑定分组
func (s *UserGroupRelationService) AddUserGroupRelation(ctx context.Context, req *pb.AddUserGroupRelationRequest) (*pb.AddUserGroupRelationResponse, error) {
	if req.UserId == "" || req.GroupId == "" {
		return nil, errorx.New(10045, "用户 ID 和分组 ID 不能为空")
	}

	// 参数校验
	userUUID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, errorx.New(10046, "无效的用户 ID 格式")
	}
	groupUUID, err := uuid.Parse(req.GroupId)
	if err != nil {
		return nil, errorx.New(10047, "无效的分组 ID 格式")
	}

	err = s.checkUserExists(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	err = s.checkGroupExists(ctx, req.GroupId)
	if err != nil {
		return nil, err
	}

	// 用户只能属于一个分组，检查是否已绑定任意分组
	var count int64
	err = s.db.WithContext(ctx).Model(&model.UserGroupRelation{}).
		Where("user_id = ?", req.UserId).
		Count(&count).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组关联] 校验重复绑定失败", zap.String("user_id", req.UserId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定分组失败")
	}
	if count > 0 {
		return nil, errorx.New(10048, "用户已绑定分组，每个用户只能属于一个分组")
	}

	// 用户绑定分组
	relation := &model.UserGroupRelation{
		UserID:  userUUID,
		GroupID: groupUUID,
	}
	err = s.db.WithContext(ctx).Create(relation).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组关联] 绑定分组失败", zap.String("user_id", req.UserId), zap.String("group_id", req.GroupId), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "绑定分组失败")
	}

	return &pb.AddUserGroupRelationResponse{}, nil
}

// RemoveUserGroupRelation 删除指定用户的所有分组关联记录
func (s *UserGroupRelationService) RemoveUserGroupRelation(ctx context.Context, req *pb.RemoveUserGroupRelationRequest) (*pb.RemoveUserGroupRelationResponse, error) {
	if req.UserId == "" {
		return nil, errorx.New(10049, "用户 ID 不能为空")
	}

	result := s.db.WithContext(ctx).
		Where("user_id = ?", req.UserId).
		Delete(&model.UserGroupRelation{})
	if result.Error != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组关联] 删除关联记录失败", zap.String("user_id", req.UserId), zap.Error(result.Error))
		return nil, errorx.New(errorx.CodeInternalError, "移除分组失败")
	}
	if result.RowsAffected == 0 {
		return nil, errorx.New(10050, "该用户未绑定任何分组")
	}

	s.logger.WithTraceID(ctx).Info("[用户分组关联] 移除成功", zap.String("user_id", req.UserId), zap.Int64("count", result.RowsAffected))
	return &pb.RemoveUserGroupRelationResponse{}, nil
}

// checkUserExists 校验用户是否存在
func (s *UserGroupRelationService) checkUserExists(ctx context.Context, userID string) error {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.Users{}).Where("id = ?", userID).Count(&count).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组关联] 校验用户失败", zap.String("user_id", userID), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "绑定分组失败")
	}
	if count == 0 {
		return errorx.New(10051, "用户不存在")
	}
	return nil
}

// checkGroupExists 校验分组是否存在
func (s *UserGroupRelationService) checkGroupExists(ctx context.Context, groupID string) error {
	var count int64
	err := s.db.WithContext(ctx).Model(&model.UserGroup{}).Where("id = ?", groupID).Count(&count).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组关联] 校验分组失败", zap.String("group_id", groupID), zap.Error(err))
		return errorx.New(errorx.CodeInternalError, "绑定分组失败")
	}
	if count == 0 {
		return errorx.New(10043, "分组不存在")
	}
	return nil
}
