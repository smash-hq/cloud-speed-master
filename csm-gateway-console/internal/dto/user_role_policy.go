package dto

import "csm-protocol/pb"

// AddRolePolicyRequest 为角色批量绑定策略请求
type AddRolePolicyRequest struct {
	RoleID    string   `json:"roleId"    binding:"required"`
	PolicyIDs []string `json:"policyIds" binding:"required,min=1"`
}

// UpdateRolePolicyRequest 修改角色策略关联请求
type UpdateRolePolicyRequest struct {
	PolicyID string `json:"policyId" binding:"required"`
}

// GetRolePolicyListByRoleIdRequest 查询角色策略列表请求
type GetRolePolicyListByRoleIdRequest struct {
	RoleID string `form:"roleId" binding:"required"`
}

// RolePolicyVO 角色策略关联响应视图
type RolePolicyVO struct {
	Id        string `json:"id"`
	RoleId    string `json:"roleId"`
	PolicyId  string `json:"policyId"`
	CreatedAt string `json:"createdAt"`
}

// ToRolePolicyVO pb.RolePolicyRecord → RolePolicyVO
func ToRolePolicyVO(r *pb.RolePolicyRecord) *RolePolicyVO {
	if r == nil {
		return nil
	}
	return &RolePolicyVO{
		Id:        r.Id,
		RoleId:    r.RoleId,
		PolicyId:  r.PolicyId,
		CreatedAt: r.CreatedAt,
	}
}

// RolePolicyWithDetailVO 角色策略关联记录 + 角色详情 + 策略详情（用于查询响应）
type RolePolicyWithDetailVO struct {
	Id        string    `json:"id"`
	RoleId    string    `json:"roleId"`
	PolicyId  string    `json:"policyId"`
	CreatedAt string    `json:"createdAt"`
	Role      *RoleVO   `json:"role"`
	Policy    *PolicyVO `json:"policy"`
}

// ToRolePolicyWithDetailVO pb.RolePolicyRecord → RolePolicyWithDetailVO
func ToRolePolicyWithDetailVO(r *pb.RolePolicyRecord) *RolePolicyWithDetailVO {
	if r == nil {
		return nil
	}
	return &RolePolicyWithDetailVO{
		Id:        r.Id,
		RoleId:    r.RoleId,
		PolicyId:  r.PolicyId,
		CreatedAt: r.CreatedAt,
		Role:      ToRoleVO(r.Role),
		Policy:    ToPolicyVO(r.Policy),
	}
}

// ToRolePolicyWithDetailVOList []*pb.RolePolicyRecord → []*RolePolicyWithDetailVO
func ToRolePolicyWithDetailVOList(records []*pb.RolePolicyRecord) []*RolePolicyWithDetailVO {
	result := make([]*RolePolicyWithDetailVO, 0, len(records))
	for _, r := range records {
		result = append(result, ToRolePolicyWithDetailVO(r))
	}
	return result
}
