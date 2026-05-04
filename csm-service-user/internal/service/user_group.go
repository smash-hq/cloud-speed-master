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
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserGroupService struct {
	pb.UnimplementedUserGroupServiceServer
	db     *gorm.DB
	logger *log.Logger
}

func NewUserGroupService() *UserGroupService {
	return &UserGroupService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// CreateUserGroup 创建用户分组
func (s *UserGroupService) CreateUserGroup(ctx context.Context, req *pb.CreateUserGroupRequest) (*pb.CreateUserGroupResponse, error) {
	if req.Name == "" {
		return nil, errorx.New(10040, "分组名称不能为空")
	}

	// 校验分组是否存在
	var count int64
	err := s.db.WithContext(ctx).Model(&model.UserGroup{}).Where("name = ?", req.Name).Count(&count).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 校验分组名称失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建分组失败")
	}
	if count > 0 {
		return nil, errorx.New(10041, "分组名称已存在")
	}

	// 保存分组信息
	userGroup := &model.UserGroup{Name: req.Name}
	if req.Remark != "" {
		userGroup.Remark = &req.Remark
	}

	err = s.db.WithContext(ctx).Create(userGroup).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 创建分组失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建分组失败")
	}

	return &pb.CreateUserGroupResponse{}, nil
}

// DeleteUserGroup 删除用户分组
func (s *UserGroupService) DeleteUserGroup(ctx context.Context, req *pb.DeleteUserGroupRequest) (*pb.DeleteUserGroupResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10042, "分组 ID 不能为空")
	}

	// 查询用户分组
	var userGroup model.UserGroup
	err := s.db.WithContext(ctx).Where("id = ?", req.Id).First(&userGroup).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10043, "分组不存在")
		}
		s.logger.WithTraceID(ctx).Error("[用户分组] 查询分组失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除分组失败")
	}

	// 分组下存在未删除的用户不能删除（关联查询用户表）
	var memberCount int64
	err = s.db.WithContext(ctx).
		Model(&model.UserGroupRelation{}).
		Joins("JOIN users ON users.id = user_group_relations.user_id").
		Where("user_group_relations.group_id = ? AND users.deleted_at IS NULL", req.Id).
		Count(&memberCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 统计分组人数失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除分组失败")
	}
	if memberCount > 0 {
		return nil, errorx.New(10044, "分组下仍有用户，不能删除")
	}

	// 删除分组
	err = s.db.WithContext(ctx).Delete(&userGroup).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 删除分组失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除分组失败")
	}

	return &pb.DeleteUserGroupResponse{}, nil
}

// GetUserGroup 查询单个用户分组详情
func (s *UserGroupService) GetUserGroup(ctx context.Context, req *pb.GetUserGroupRequest) (*pb.GetUserGroupResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10042, "分组 ID 不能为空")
	}

	// 判断分组是否存在
	var userGroup model.UserGroup
	if err := s.db.WithContext(ctx).Where("id = ?", req.Id).First(&userGroup).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10043, "分组不存在")
		}
		s.logger.WithTraceID(ctx).Error("[用户分组] 查询分组失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询分组失败")
	}

	// 获取分组对应的人数
	memberCount, err := s.countMembers(ctx, userGroup.ID.String())
	if err != nil {
		return nil, err
	}

	return &pb.GetUserGroupResponse{UserGroup: modelUserGroupToPb(&userGroup, memberCount)}, nil
}

// ListUserGroups 分页查询用户分组列表
func (s *UserGroupService) ListUserGroups(ctx context.Context, req *pb.ListUserGroupsRequest) (*pb.ListUserGroupsResponse, error) {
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

	query := s.db.WithContext(ctx).Model(&model.UserGroup{})
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.GroupId != "" {
		query.Where("id = ?", req.GroupId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 查询分组总数失败", zap.Error(err))
		return nil, err
	}

	var groups []model.UserGroup
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(int(offset)).Limit(int(pageSize)).Find(&groups).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 查询分组列表失败", zap.Error(err))
		return nil, err
	}

	memberCountMap, err := s.countMembersByGroupIDs(ctx, groups)
	if err != nil {
		return nil, err
	}

	pbGroups := make([]*pb.UserGroup, 0, len(groups))
	for i := range groups {
		pbGroups = append(pbGroups, modelUserGroupToPb(&groups[i], memberCountMap[groups[i].ID.String()]))
	}

	return &pb.ListUserGroupsResponse{
		UserGroups: pbGroups,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: int32((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}, nil
}

// countMembers 统计单个分组的有效成员数
func (s *UserGroupService) countMembers(ctx context.Context, groupID string) (int64, error) {
	var memberCount int64
	err := s.db.WithContext(ctx).Model(&model.UserGroupRelation{}).Where("group_id = ?", groupID).Count(&memberCount).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 统计分组人数失败", zap.String("group_id", groupID), zap.Error(err))
		return 0, errorx.New(errorx.CodeInternalError, "查询分组失败")
	}
	return memberCount, nil
}

// countMembersByGroupIDs 批量统计分组人数，避免列表页逐条查询
func (s *UserGroupService) countMembersByGroupIDs(ctx context.Context, groups []model.UserGroup) (map[string]int64, error) {
	result := make(map[string]int64, len(groups))
	if len(groups) == 0 {
		return result, nil
	}

	groupIDs := make([]string, 0, len(groups))
	for _, group := range groups {
		groupIDs = append(groupIDs, group.ID.String())
	}

	type groupMemberCount struct {
		GroupID     string
		MemberCount int64
	}

	var rows []groupMemberCount
	if err := s.db.WithContext(ctx).
		Model(&model.UserGroupRelation{}).
		Select("group_id, COUNT(*) AS member_count").
		Where("group_id IN ?", groupIDs).
		Group("group_id").
		Scan(&rows).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[用户分组] 批量统计分组人数失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询分组失败")
	}

	for _, row := range rows {
		result[row.GroupID] = row.MemberCount
	}

	return result, nil
}

// modelUserGroupToPb 将分组模型转换为协议对象。
func modelUserGroupToPb(group *model.UserGroup, memberCount int64) *pb.UserGroup {
	remark := ""
	if group.Remark != nil {
		remark = *group.Remark
	}

	return &pb.UserGroup{
		Id:          group.ID.String(),
		CreatedAt:   group.CreatedAt.Format(time.DateTime),
		UpdatedAt:   group.UpdatedAt.Format(time.DateTime),
		Name:        group.Name,
		Remark:      remark,
		MemberCount: memberCount,
	}
}
