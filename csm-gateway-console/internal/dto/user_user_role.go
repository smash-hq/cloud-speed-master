package dto

import "csm-protocol/pb"

// AddUserRoleRequest 为用户添加角色请求
type AddUserRoleRequest struct {
	UserId  string   `json:"userId"   binding:"required"`
	RoleIds []string `json:"roleIds"  binding:"required,min=1"`
}

// GetUserRolesRequest 获取用户角色列表请求
type GetUserRolesRequest struct {
	UserId string `form:"userId" binding:"required"`
}

// RemoveUserRoleRequest 移除用户角色请求
type RemoveUserRoleRequest struct {
	UserId string `json:"userId" binding:"required"`
}

// UpdateUserRoleRequest 修改用户角色关联记录请求
type UpdateUserRoleRequest struct {
	Id     string `json:"id"     binding:"required"`
	RoleId string `json:"roleId" binding:"required"`
}

// UserRoleRecordVO 用户角色关联记录响应视图（不含角色详情，用于写操作响应）
type UserRoleRecordVO struct {
	Id        string `json:"id"`
	UserId    string `json:"userId"`
	RoleId    string `json:"roleId"`
	CreatedAt string `json:"createdAt"`
}

// ToUserRoleRecordVO pb.UserRoleRecord → UserRoleRecordVO
func ToUserRoleRecordVO(r *pb.UserRoleRecord) *UserRoleRecordVO {
	if r == nil {
		return nil
	}
	return &UserRoleRecordVO{
		Id:        r.Id,
		UserId:    r.UserId,
		RoleId:    r.RoleId,
		CreatedAt: r.CreatedAt,
	}
}

// UserRoleWithDetailVO 用户角色关联记录 + 角色详情（用于查询响应）
type UserRoleWithDetailVO struct {
	Id        string  `json:"id"`
	UserId    string  `json:"userId"`
	RoleId    string  `json:"roleId"`
	CreatedAt string  `json:"createdAt"`
	Role      *RoleVO `json:"role"`
}

// ToUserRoleWithDetailVO pb.UserRoleRecord → UserRoleWithDetailVO
func ToUserRoleWithDetailVO(r *pb.UserRoleRecord) *UserRoleWithDetailVO {
	if r == nil {
		return nil
	}
	return &UserRoleWithDetailVO{
		Id:        r.Id,
		UserId:    r.UserId,
		RoleId:    r.RoleId,
		CreatedAt: r.CreatedAt,
		Role:      ToRoleVO(r.Role),
	}
}

// ToUserRoleWithDetailVOList []*pb.UserRoleRecord → []*UserRoleWithDetailVO
func ToUserRoleWithDetailVOList(records []*pb.UserRoleRecord) []*UserRoleWithDetailVO {
	result := make([]*UserRoleWithDetailVO, 0, len(records))
	for _, r := range records {
		result = append(result, ToUserRoleWithDetailVO(r))
	}
	return result
}
