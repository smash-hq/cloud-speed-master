package dto

import "csm-protocol/pb"

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	Name        string `json:"name"         binding:"required"`
	DisplayName string `json:"displayName" binding:"required"`
	Description string `json:"description"`
	Type        string `json:"type"` // system / custom，默认 custom
}

// UpdateRoleRequest 更新角色请求（name 不可修改）
type UpdateRoleRequest struct {
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
}

// ListRolesRequest 分页查询角色请求
type ListRolesRequest struct {
	Page     int32  `form:"page"`
	PageSize int32  `form:"pageSize"`
	Name     string `form:"name"` // 模糊搜索
	Type     string `form:"type"` // system / custom
}

// RoleVO 角色响应视图
type RoleVO struct {
	Id          string `json:"id"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// ToRoleVO pb.Role → RoleVO
func ToRoleVO(r *pb.Role) *RoleVO {
	if r == nil {
		return nil
	}
	return &RoleVO{
		Id:          r.Id,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		Name:        r.Name,
		DisplayName: r.DisplayName,
		Description: r.Description,
		Type:        r.Type,
	}
}

// ToRoleVOList []*pb.Role → []*RoleVO
func ToRoleVOList(roles []*pb.Role) []*RoleVO {
	result := make([]*RoleVO, 0, len(roles))
	for _, r := range roles {
		result = append(result, ToRoleVO(r))
	}
	return result
}
