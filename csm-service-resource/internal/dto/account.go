package dto

import (
	"github.com/cloud-speed/csm-service-resource/internal/model"
)

// ===== 云厂商账号相关 =====

// ListCloudVendorAccountsRequest 获取云厂商账号列表请求
type ListCloudVendorAccountsRequest struct {
	Id          string   `json:"id"`
	Page        int32    `json:"page"`
	PageSize    int32    `json:"pageSize"`
	UserID      string   `json:"userId"`
	VendorType  string   `json:"vendorType"` // "Aliyun", "Tencent", "Huawei", "Aws", "Azure", "GCP"
	ManageType  string   `json:"manageType"` // Apply-申请新账号，Host-托管已有账号
	Status      *string  `json:"status"`
	ApplyStatus *string  `json:"applyStatus"`
	Resources   []string `json:"resources"` // 已开通的资源类型列表
}

// ListCloudVendorAccountsResponse 获取云厂商账号列表响应
type ListCloudVendorAccountsResponse struct {
	Accounts []CloudVendorAccountInfo `json:"accounts"`
	Total    int64                    `json:"total"`
}

// CloudVendorAccountInfo 云厂商账号信息
type CloudVendorAccountInfo struct {
	model.CloudVendorAccount
}

// CreateCloudVendorAccountRequest 创建云厂商账号请求（托管模式）
type CreateCloudVendorAccountRequest struct {
	UserID       string `json:"userId"`
	VendorType   string `json:"vendorType"` // "Aliyun", "Tencent", "Huawei", "Aws", "Azure", "GCP"
	ManageType   string `json:"manageType"` // Apply-申请新账号，Host-托管已有账号
	AccountName  string `json:"accountName"`
	AccountID    string `json:"accountId"`
	AccountEmail string `json:"accountEmail"`
	Credentials  string `json:"credentials"` // JSON 格式
	Region       string `json:"region"`
	Description  string `json:"description"`
}

// UpdateCloudVendorAccountRequest 更新云厂商账号请求
type UpdateCloudVendorAccountRequest struct {
	ID           string  `json:"id"`
	AccountName  string  `json:"accountName"`
	AccountEmail string  `json:"accountEmail"`
	Credentials  string  `json:"credentials"` // JSON 格式，可选
	Region       string  `json:"region"`
	Description  string  `json:"description"`
	Status       *string `json:"status"`
}

// DeleteCloudVendorAccountRequest 删除云厂商账号请求
type DeleteCloudVendorAccountRequest struct {
	ID string `json:"id"`
}

// GetCloudVendorAccountRequest 获取云厂商账号详情请求
type GetCloudVendorAccountRequest struct {
	ID string `json:"id"`
}

// VerifyCloudVendorAccountRequest 验证云厂商账号请求
type VerifyCloudVendorAccountRequest struct {
	ID string `json:"id"`
}

// VerifyCloudVendorAccountResponse 验证云厂商账号响应
type VerifyCloudVendorAccountResponse struct {
	Verified bool   `json:"verified"`
	Message  string `json:"message"`
}

// ===== 云厂商账号申请相关 =====

// ListCloudVendorAppliesRequest 获取云厂商账号申请列表请求
type ListCloudVendorAppliesRequest struct {
	Page        int32   `json:"page"`
	PageSize    int32   `json:"pageSize"`
	UserID      string  `json:"userId"`
	VendorType  string  `json:"vendorType"` // "Aliyun", "Tencent", "Huawei", "Aws", "Azure", "GCP"
	ApplyStatus *string `json:"applyStatus"`
}

// ListCloudVendorAppliesResponse 获取云厂商账号申请列表响应
type ListCloudVendorAppliesResponse struct {
	Applies []CloudVendorApplyInfo `json:"applies"`
	Total   int64                  `json:"total"`
}

// CloudVendorApplyInfo 云厂商账号申请信息
type CloudVendorApplyInfo struct {
	model.CloudVendorApply
}

// ApplyCloudVendorAccountRequest 申请云厂商账号请求
type ApplyCloudVendorAccountRequest struct {
	UserID       string `json:"userId"`
	VendorType   string `json:"vendorType"` // "Aliyun", "Tencent", "Huawei", "Aws", "Azure", "GCP"
	AccountName  string `json:"accountName"`
	AccountEmail string `json:"accountEmail"`
	CompanyName  string `json:"companyName"`
	ContactName  string `json:"contactName"`
	ContactPhone string `json:"contactPhone"`
	ContactEmail string `json:"contactEmail"`
	Description  string `json:"description"`
}

// AuditCloudVendorApplyRequest 审核云厂商账号申请请求
type AuditCloudVendorApplyRequest struct {
	ID          string `json:"id"`
	AuditStatus string `json:"auditStatus"` // Approved-通过，Rejected-拒绝
	AuditRemark string `json:"auditRemark"`
	AuditorID   string `json:"auditorId"`
}

// InputCloudVendorCredentialsRequest 录入云厂商账号密钥请求（审批后）
type InputCloudVendorCredentialsRequest struct {
	ID          string `json:"id"`
	AccountID   string `json:"accountId" binding:"required"`   // 账号 ID（UUID 格式）
	Credentials string `json:"credentials" binding:"required"` // JSON 格式的认证信息
}

// InputCloudVendorCredentialsResponse 录入云厂商账号密钥响应
type InputCloudVendorCredentialsResponse struct {
	Account  *model.CloudVendorAccount `json:"account"`
	Verified bool                      `json:"verified"` // 是否验证通过
}

// ===== 云厂商账号统计相关 =====

// GetAccountStatisticsRequest 获取云厂商账号统计请求
type GetAccountStatisticsRequest struct {
	UserID string `json:"userId"` // 可选，指定用户则统计该用户的账号
}

// VendorTypeStatistic 厂商类型统计信息
type VendorTypeStatistic struct {
	VendorType string `json:"vendorType"` // 厂商类型编码
	VendorName string `json:"vendorName"` // 厂商名称
	Total      int64  `json:"total"`      // 该类型的账号总数
	Enabled    int64  `json:"enabled"`    // 启用状态的账号数
	Disabled   int64  `json:"disabled"`   // 禁用状态的账号数
	Verified   int64  `json:"verified"`   // 已验证的账号数
	Unverified int64  `json:"unverified"` // 未验证的账号数
}

// GetAccountStatisticsResponse 获取云厂商账号统计响应
type GetAccountStatisticsResponse struct {
	TotalAccounts   int64                 `json:"totalAccounts"`   // 账号总量
	TotalByVendor   []VendorTypeStatistic `json:"totalByVendor"`   // 按厂商类型分类统计
	EnabledCount    int64                 `json:"enabledCount"`    // 启用状态总量
	DisabledCount   int64                 `json:"disabledCount"`   // 禁用状态总量
	VerifiedCount   int64                 `json:"verifiedCount"`   // 已验证总量
	UnverifiedCount int64                 `json:"unverifiedCount"` // 未验证总量
}
