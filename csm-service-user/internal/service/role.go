package service

import (
	"context"
	"csm-common/log"
	"errors"
	"time"

	"csm-common/errorx"
	"csm-common/global"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RoleService 角色服务
type RoleService struct {
	pb.UnimplementedRoleServiceServer
	db     *gorm.DB
	logger *log.Logger
}

// NewRoleService 创建角色服务实例
func NewRoleService() *RoleService {
	return &RoleService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// CreateRole 创建角色
func (r *RoleService) CreateRole(ctx context.Context, req *pb.CreateRoleRequest) (*pb.CreateRoleResponse, error) {
	if req.Name == "" || req.DisplayName == "" {
		return nil, errorx.New(10020, "角色标识和显示名称不能为空")
	}

	// 检查角色名称是否已存在
	var count int64
	err := global.CSMDB.WithContext(ctx).Model(&model.Role{}).Where("name = ?", req.Name).Count(&count).Error
	if err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 检查角色名称失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建角色失败")
	}
	if count > 0 {
		return nil, errorx.New(10024, "角色标识已存在")
	}

	roleType := req.Type
	if roleType == "" {
		roleType = "custom"
	}

	role := &model.Role{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Type:        roleType,
	}
	if req.Description != "" {
		role.Description = &req.Description
	}

	err = global.CSMDB.WithContext(ctx).Create(role).Error
	if err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 创建角色失败", zap.String("name", req.Name), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "创建角色失败")
	}

	r.logger.WithTraceID(ctx).Info("[角色] 创建成功", zap.String("id", role.ID.String()), zap.String("name", role.Name))
	return &pb.CreateRoleResponse{Role: modelRoleToPb(role)}, nil
}

// UpdateRole 更新角色（name 不可修改）
func (r *RoleService) UpdateRole(ctx context.Context, req *pb.UpdateRoleRequest) (*pb.UpdateRoleResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10021, "角色 ID 不能为空")
	}

	var role model.Role
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10022, "角色不存在")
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

	if len(updates) == 0 {
		return &pb.UpdateRoleResponse{Role: modelRoleToPb(&role)}, nil
	}

	err = global.CSMDB.WithContext(ctx).Model(&role).Updates(updates).Error
	if err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 更新角色失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "更新角色失败")
	}

	r.logger.WithTraceID(ctx).Info("[角色] 更新成功", zap.String("id", req.Id))
	return &pb.UpdateRoleResponse{Role: modelRoleToPb(&role)}, nil
}

// DeleteRole 删除角色
func (r *RoleService) DeleteRole(ctx context.Context, req *pb.DeleteRoleRequest) (*pb.DeleteRoleResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10021, "角色 ID 不能为空")
	}

	var role model.Role
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10022, "角色不存在")
		}
		return nil, err
	}

	//if role.Type == "system" {
	//	return nil, errorx.New(10023, "系统内置角色不允许删除")
	//}

	err = global.CSMDB.WithContext(ctx).Delete(&role).Error
	if err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 删除角色失败", zap.String("id", req.Id), zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "删除角色失败")
	}

	r.logger.WithTraceID(ctx).Info("[角色] 删除成功", zap.String("id", req.Id))
	return &pb.DeleteRoleResponse{}, nil
}

// GetRole 获取单个角色
func (r *RoleService) GetRole(ctx context.Context, req *pb.GetRoleRequest) (*pb.GetRoleResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10021, "角色 ID 不能为空")
	}

	var role model.Role
	err := global.CSMDB.WithContext(ctx).Where("id = ?", req.Id).First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10022, "角色不存在")
		}
		r.logger.WithTraceID(ctx).Error("[角色] 查询角色失败", zap.String("id", req.Id), zap.Error(err))
		return nil, err
	}

	return &pb.GetRoleResponse{Role: modelRoleToPb(&role)}, nil
}

// ListRoles 分页查询角色列表
func (r *RoleService) ListRoles(ctx context.Context, req *pb.ListRolesRequest) (*pb.ListRolesResponse, error) {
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

	query := global.CSMDB.WithContext(ctx).Model(&model.Role{})
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 查询角色总数失败", zap.Error(err))
		return nil, err
	}

	var roles []model.Role
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&roles).Error
	if err != nil {
		r.logger.WithTraceID(ctx).Error("[角色] 查询角色列表失败", zap.Error(err))
		return nil, err
	}

	pbRoles := make([]*pb.Role, 0, len(roles))
	for i := range roles {
		pbRoles = append(pbRoles, modelRoleToPb(&roles[i]))
	}

	return &pb.ListRolesResponse{
		Roles: pbRoles,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: int32((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}, nil
}

// modelRoleToPb 将 model.Role 转换为 pb.Role
func modelRoleToPb(r *model.Role) *pb.Role {
	desc := ""
	if r.Description != nil {
		desc = *r.Description
	}
	return &pb.Role{
		Id:          r.ID.String(),
		CreatedAt:   r.CreatedAt.Format(time.DateTime),
		UpdatedAt:   r.UpdatedAt.Format(time.DateTime),
		Name:        r.Name,
		DisplayName: r.DisplayName,
		Description: desc,
		Type:        r.Type,
	}
}
