package dto

import "csm-protocol/pb"

// AddUserGroupRelationRequest 用户绑定分组请求。
type AddUserGroupRelationRequest struct {
	UserId  string `json:"userId" binding:"required"`
	GroupId string `json:"groupId" binding:"required"`
}

// GetUserGroupRelationsByUserIDRequest 按用户查询分组关联请求。
type GetUserGroupRelationsByUserIDRequest struct {
	UserId string `form:"userId" binding:"required"`
}

// GetUserGroupRelationsByGroupIDRequest 按分组查询用户关联请求。
type GetUserGroupRelationsByGroupIDRequest struct {
	GroupId string `form:"groupId" binding:"required"`
}

// UserGroupRelationVO 用户分组关联响应对象。
type UserGroupRelationVO struct {
	Id        string `json:"id"`
	UserId    string `json:"userId"`
	GroupId   string `json:"groupId"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ToUserGroupRelationVO 协议对象转关联视图对象。
func ToUserGroupRelationVO(relation *pb.UserGroupRelation) *UserGroupRelationVO {
	if relation == nil {
		return nil
	}

	return &UserGroupRelationVO{
		Id:        relation.Id,
		UserId:    relation.UserId,
		GroupId:   relation.GroupId,
		CreatedAt: relation.CreatedAt,
		UpdatedAt: relation.UpdatedAt,
	}
}

// ToUserGroupRelationVOList 批量转换关联视图对象。
func ToUserGroupRelationVOList(relations []*pb.UserGroupRelation) []*UserGroupRelationVO {
	result := make([]*UserGroupRelationVO, 0, len(relations))
	for _, relation := range relations {
		result = append(result, ToUserGroupRelationVO(relation))
	}
	return result
}
