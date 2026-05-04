package dto

import "csm-protocol/pb"

// CreateUserGroupRequest 创建用户分组请求。
type CreateUserGroupRequest struct {
	Name   string `json:"name" binding:"required"`
	Remark string `json:"remark"`
}

// ListUserGroupsRequest 分页查询用户分组请求。
type ListUserGroupsRequest struct {
	Page     int32  `form:"page"`
	PageSize int32  `form:"pageSize"`
	Name     string `form:"name"`
	GroupId  string `form:"groupId"`
}

// UserGroupVO 用户分组响应对象。
type UserGroupVO struct {
	Id          string `json:"id"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	Name        string `json:"name"`
	Remark      string `json:"remark"`
	MemberCount int64  `json:"memberCount"`
}

// ToUserGroupVO 协议对象转用户分组视图对象。
func ToUserGroupVO(group *pb.UserGroup) *UserGroupVO {
	if group == nil {
		return nil
	}

	return &UserGroupVO{
		Id:          group.Id,
		CreatedAt:   group.CreatedAt,
		UpdatedAt:   group.UpdatedAt,
		Name:        group.Name,
		Remark:      group.Remark,
		MemberCount: group.MemberCount,
	}
}

// ToUserGroupVOList 批量转换用户分组视图对象。
func ToUserGroupVOList(groups []*pb.UserGroup) []*UserGroupVO {
	result := make([]*UserGroupVO, 0, len(groups))
	for _, group := range groups {
		result = append(result, ToUserGroupVO(group))
	}
	return result
}
