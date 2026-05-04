package dto

import (
	"encoding/json"

	"csm-protocol/pb"
)

// CreatePolicyRequest 创建策略请求
type CreatePolicyRequest struct {
	Name           string          `json:"name"           binding:"required"`
	DisplayName    string          `json:"displayName"    binding:"required"`
	Description    string          `json:"description"`
	PolicyDocument json.RawMessage `json:"policyDocument" binding:"required"`
	Type           string          `json:"type"` // system / custom，默认 custom
}

// UpdatePolicyRequest 更新策略请求（name 不可修改）
type UpdatePolicyRequest struct {
	DisplayName    string          `json:"displayName"`
	Description    string          `json:"description"`
	PolicyDocument json.RawMessage `json:"policyDocument"`
}

// ListPoliciesRequest 分页查询策略请求
type ListPoliciesRequest struct {
	Page     int32  `form:"page"`
	PageSize int32  `form:"pageSize"`
	Name     string `form:"name"` // 模糊搜索
	Type     string `form:"type"` // system / custom
}

// PolicyVO 策略响应视图
type PolicyVO struct {
	Id             string `json:"id"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
	Name           string `json:"name"`
	DisplayName    string `json:"displayName"`
	Description    string `json:"description"`
	PolicyDocument string `json:"policyDocument"`
	Type           string `json:"type"`
}

// ToPolicyVO pb.Policy → PolicyVO
func ToPolicyVO(p *pb.Policy) *PolicyVO {
	if p == nil {
		return nil
	}
	return &PolicyVO{
		Id:             p.Id,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
		Name:           p.Name,
		DisplayName:    p.DisplayName,
		Description:    p.Description,
		PolicyDocument: p.PolicyDocument,
		Type:           p.Type,
	}
}

// ToPolicyVOList []*pb.Policy → []*PolicyVO
func ToPolicyVOList(policies []*pb.Policy) []*PolicyVO {
	result := make([]*PolicyVO, 0, len(policies))
	for _, p := range policies {
		result = append(result, ToPolicyVO(p))
	}
	return result
}
