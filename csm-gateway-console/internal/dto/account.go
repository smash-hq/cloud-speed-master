package dto

import (
	"csm-common/enums"
	"csm-common/errorx"
	"errors"
	"time"

	"csm-protocol/pb"
)

// formatTimestamp 将 Unix 时间戳转换为格式化时间字符串 (yyyy-MM-dd HH:mm:ss)
func formatTimestamp(timestamp int64) string {
	if timestamp == 0 {
		return ""
	}
	return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
}

// ===== 云厂商账号管理 DTO =====

// ListCloudVendorAccountsRequest 查询云厂商账号列表请求
type ListCloudVendorAccountsRequest struct {
	ID          string   `json:"id" form:"id"`
	UserID      string   `json:"userId" form:"userId"`
	Page        int32    `json:"page" form:"page"`               // 页码
	PageSize    int32    `json:"pageSize" form:"pageSize"`       // 每页数量
	VendorType  string   `json:"vendorType" form:"vendorType"`   // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	ManageType  string   `json:"manageType" form:"manageType"`   // 管理类型：Apply-申请新账号，Host-托管已有账号
	Status      string   `json:"status" form:"status"`           // 账号状态：Disabled-禁用，Enabled-启用
	ApplyStatus string   `json:"applyStatus" form:"applyStatus"` // 申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通
	Resources   []string `json:"resources" form:"resources"`     // 已开通的资源列表
}

// CreateCloudVendorAccountRequest 创建云厂商账号请求（托管模式）
type CreateCloudVendorAccountRequest struct {
	VendorType   string `json:"vendorType" binding:"required"`  // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	AccountName  string `json:"accountName" binding:"required"` // 账号名称
	AccountID    string `json:"accountId"`                      // 云厂商账号 ID
	AccountEmail string `json:"accountEmail"`                   // 账号邮箱
	Credentials  string `json:"credentials" binding:"required"` // 认证信息（JSON 格式）
	Region       string `json:"region"`                         // 默认区域
	Description  string `json:"description"`                    // 描述
}

func (req *CreateCloudVendorAccountRequest) ValidateParams() error {
	if req.VendorType == "" {
		return errors.New("vendorType is required")
	}
	if req.AccountName == "" {
		return errors.New("accountName is required")
	}
	if req.Credentials == "" {
		return errors.New("credentials is required")
	}
	return nil
}

// UpdateCloudVendorAccountRequest 更新云厂商账号请求
type UpdateCloudVendorAccountRequest struct {
	ID           string              `json:"id" uri:"id" binding:"required"` // 账号 ID（UUID）
	AccountName  string              `json:"accountName"`                    // 账号名称
	AccountEmail string              `json:"accountEmail"`                   // 账号邮箱
	Credentials  string              `json:"credentials"`                    // 认证信息（JSON 格式，可选）
	Region       string              `json:"region"`                         // 默认区域
	Description  string              `json:"description"`                    // 描述
	Status       enums.AccountStatus `json:"status"`                         // 账号状态：Disabled-禁用，Enabled-启用
}

func (req *UpdateCloudVendorAccountRequest) ValidateParams() error {
	if req.ID == "" {
		return errors.New("id is required")
	}
	return nil
}

// ApplyCloudVendorAccountRequest 申请云厂商账号请求（平台托管模式）
type ApplyCloudVendorAccountRequest struct {
	VendorType   string `json:"vendorType" binding:"required"`   // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	AccountName  string `json:"accountName" binding:"required"`  // 账号名称
	AccountEmail string `json:"accountEmail"`                    // 账号邮箱
	CompanyName  string `json:"companyName" binding:"required"`  // 公司名称
	ContactName  string `json:"contactName" binding:"required"`  // 联系人姓名
	ContactPhone string `json:"contactPhone" binding:"required"` // 联系电话
	ContactEmail string `json:"contactEmail" binding:"required"` // 联系邮箱
	Description  string `json:"description"`                     // 描述
}

func (req *ApplyCloudVendorAccountRequest) ValidateParams() error {
	if req.VendorType == "" {
		return errors.New("vendorType is required")
	}
	if req.AccountName == "" {
		return errors.New("accountName is required")
	}
	if req.CompanyName == "" {
		return errors.New("companyName is required")
	}
	if req.ContactName == "" {
		return errors.New("contactName is required")
	}
	if req.ContactPhone == "" {
		return errors.New("contactPhone is required")
	}
	if req.ContactEmail == "" {
		return errors.New("contactEmail is required")
	}
	return nil
}

// AuditCloudVendorApplyRequest 审核账号申请请求
type AuditCloudVendorApplyRequest struct {
	ID          string `json:"id" uri:"id" binding:"required"` // 申请 ID（UUID）
	ApplyStatus string `json:"applyStatus" binding:"required"` // 审核状态：Approved-通过，Rejected-拒绝
	AuditRemark string `json:"auditRemark"`                    // 审核备注
}

func (req *AuditCloudVendorApplyRequest) ValidateParams() error {
	if req.ID == "" {
		return errors.New("id is required")
	}
	if req.ApplyStatus == "" {
		return errors.New("applyStatus is required")
	}
	return nil
}

// ListCloudVendorAppliesRequest 查询账号申请列表请求
type ListCloudVendorAppliesRequest struct {
	Page        int32  `json:"page" form:"page"`         // 页码
	PageSize    int32  `json:"pageSize" form:"pageSize"` // 每页数量
	UserId      string `json:"userId" form:"userId"`
	VendorType  string `json:"vendorType" form:"vendorType"`   // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	ApplyStatus string `json:"applyStatus" form:"applyStatus"` // 申请状态：Pending-待审核，Approved-审核通过，Rejected-审核拒绝，Opening-开通中，Opened-已开通
}

// CloudVendorAccountVO 云厂商账号视图对象
type CloudVendorAccountVO struct {
	ID             string `json:"id"`             // 账号 ID（UUID）
	UserID         string `json:"userId"`         // 用户 ID（UUID）
	VendorType     string `json:"vendorType"`     // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	ManageType     string `json:"manageType"`     // 管理类型：Apply-申请新账号，Host-托管已有账号
	AccountName    string `json:"accountName"`    // 账号名称
	AccountID      string `json:"accountId"`      // 云厂商账号 ID
	AccountEmail   string `json:"accountEmail"`   // 账号邮箱
	PlatformUserID string `json:"platformUserId"` // 平台用户 ID
	ApplyStatus    string `json:"applyStatus"`    // 申请状态：Pending, Approved, Rejected, Opening, Opened
	ApplyRemark    string `json:"applyRemark"`    // 申请备注
	Status         string `json:"status"`         // 账号状态：Disabled, Enabled
	Verified       bool   `json:"verified"`       // 是否已验证
	VerifiedAt     string `json:"verifiedAt"`     // 验证时间
	Credentials    string `json:"credentials"`    // 凭据
	Region         string `json:"region"`         // 默认区域
	Resources      string `json:"resources"`      // 已开通的资源列表（JSON）
	Description    string `json:"description"`    // 描述
	CreatedAt      string `json:"createdAt"`      // 创建时间
	UpdatedAt      string `json:"updatedAt"`      // 更新时间
}

// CloudVendorApplyVO 云厂商账号申请视图对象
type CloudVendorApplyVO struct {
	ID              string `json:"id"`              // 申请 ID（UUID）
	UserID          string `json:"userId"`          // 用户 ID（UUID）
	AccountID       string `json:"accountId"`       // 账号 ID（UUID）
	VendorType      string `json:"vendorType"`      // 厂商类型：Aliyun, Tencent, Huawei, Aws, Azure, GCP
	CompanyName     string `json:"companyName"`     // 公司名称
	ContactName     string `json:"contactName"`     // 联系人姓名
	ContactPhone    string `json:"contactPhone"`    // 联系电话
	ContactEmail    string `json:"contactEmail"`    // 联系邮箱
	BusinessLicense string `json:"businessLicense"` // 营业执照 URL
	IDCardFront     string `json:"idCardFront"`     // 身份证正面 URL
	IDCardBack      string `json:"idCardBack"`      // 身份证反面 URL
	ApplyStatus     string `json:"applyStatus"`     // 申请状态：Pending, Approved, Rejected, Opening, Opened
	AuditRemark     string `json:"auditRemark"`     // 审核备注
	AuditorID       string `json:"auditorId"`       // 审核人 ID（UUID）
	AuditedAt       string `json:"auditedAt"`       // 审核时间
	CreatedAt       string `json:"createdAt"`       // 创建时间
	UpdatedAt       string `json:"updatedAt"`       // 更新时间
}

// ToCloudVendorAccountVO 将 pb.CloudVendorAccount 转换为 VO
func ToCloudVendorAccountVO(acc *pb.CloudVendorAccount) *CloudVendorAccountVO {
	if acc == nil {
		return nil
	}
	return &CloudVendorAccountVO{
		ID:             acc.Id,
		UserID:         acc.UserId,
		VendorType:     acc.VendorType,
		ManageType:     acc.ManageType,
		AccountName:    acc.AccountName,
		AccountID:      acc.AccountId,
		AccountEmail:   acc.AccountEmail,
		PlatformUserID: acc.PlatformUserId,
		ApplyStatus:    acc.ApplyStatus,
		ApplyRemark:    acc.ApplyRemark,
		Status:         acc.Status,
		Verified:       acc.Verified,
		VerifiedAt:     formatTimestamp(acc.VerifiedAt),
		Credentials:    acc.Credentials,
		Region:         acc.Region,
		Resources:      acc.Resources,
		Description:    acc.Description,
		CreatedAt:      formatTimestamp(acc.CreatedAt),
		UpdatedAt:      formatTimestamp(acc.UpdatedAt),
	}
}

// ToCloudVendorApplyVO 将 pb.CloudVendorApply 转换为 VO
func ToCloudVendorApplyVO(apply *pb.CloudVendorApply) *CloudVendorApplyVO {
	if apply == nil {
		return nil
	}
	return &CloudVendorApplyVO{
		ID:              apply.Id,
		UserID:          apply.UserId,
		AccountID:       apply.AccountId,
		VendorType:      apply.VendorType,
		CompanyName:     apply.CompanyName,
		ContactName:     apply.ContactName,
		ContactPhone:    apply.ContactPhone,
		ContactEmail:    apply.ContactEmail,
		BusinessLicense: apply.BusinessLicense,
		IDCardFront:     apply.IdCardFront,
		IDCardBack:      apply.IdCardBack,
		ApplyStatus:     apply.ApplyStatus,
		AuditRemark:     apply.AuditRemark,
		AuditorID:       apply.AuditorId,
		AuditedAt:       formatTimestamp(apply.AuditedAt),
		CreatedAt:       formatTimestamp(apply.CreatedAt),
		UpdatedAt:       formatTimestamp(apply.UpdatedAt),
	}
}

// InputCloudVendorCredentialsRequest 录入云厂商账号密钥请求（RESTful）
type InputCloudVendorCredentialsRequest struct {
	ID          string `json:"id" binding:"required"`
	AccountID   string `json:"accountId" binding:"required"`
	Credentials string `json:"credentials" binding:"required"`
}

func (r *InputCloudVendorCredentialsRequest) ValidateParams() error {
	if r.ID == "" {
		return errorx.New(errorx.CodeInvalidParam, "id is required")
	}
	if r.AccountID == "" {
		return errorx.New(errorx.CodeInvalidParam, "account_id is required")
	}
	if r.Credentials == "" {
		errorx.New(errorx.CodeInvalidParam, "credentials is required")
	}
	return nil
}

// InputCloudVendorCredentialsResponse 录入云厂商账号密钥响应（RESTful）
type InputCloudVendorCredentialsResponse struct {
	Account  *CloudVendorAccountVO `json:"account"`
	Verified bool                  `json:"verified"`
}

// ===== 云厂商账号统计相关 DTO =====

// GetAccountStatisticsRequest 获取云厂商账号统计请求
type GetAccountStatisticsRequest struct {
	UserID string `json:"userId" form:"userId"` // 可选，指定用户则统计该用户的账号
}

// VendorTypeStatisticVO 厂商类型统计信息 VO
type VendorTypeStatisticVO struct {
	VendorType string `json:"vendorType"` // 厂商类型编码
	VendorName string `json:"vendorName"` // 厂商名称
	Total      int64  `json:"total"`      // 该类型的账号总数
	Enabled    int64  `json:"enabled"`    // 启用状态的账号数
	Disabled   int64  `json:"disabled"`   // 禁用状态的账号数
	Verified   int64  `json:"verified"`   // 已验证的账号数
	Unverified int64  `json:"unverified"` // 未验证的账号数
}

// ToVendorTypeStatisticVO 将 pb.VendorTypeStatistic 转换为 VO
func ToVendorTypeStatisticVO(stat *pb.VendorTypeStatistic) *VendorTypeStatisticVO {
	if stat == nil {
		return nil
	}
	return &VendorTypeStatisticVO{
		VendorType: stat.VendorType,
		VendorName: stat.VendorName,
		Total:      stat.Total,
		Enabled:    stat.Enabled,
		Disabled:   stat.Disabled,
		Verified:   stat.Verified,
		Unverified: stat.Unverified,
	}
}

// ToVendorTypeStatisticVOList 将 pb.VendorTypeStatistic 列表转换为 VO 列表
func ToVendorTypeStatisticVOList(stats []*pb.VendorTypeStatistic) []*VendorTypeStatisticVO {
	if len(stats) == 0 {
		return nil
	}
	result := make([]*VendorTypeStatisticVO, 0, len(stats))
	for _, stat := range stats {
		result = append(result, ToVendorTypeStatisticVO(stat))
	}
	return result
}

// GetAccountStatisticsResponse 获取云厂商账号统计响应
type GetAccountStatisticsResponse struct {
	TotalAccounts   int64                    `json:"totalAccounts"`   // 账号总量
	TotalByVendor   []*VendorTypeStatisticVO `json:"totalByVendor"`   // 按厂商类型分类统计
	EnabledCount    int64                    `json:"enabledCount"`    // 启用状态总量
	DisabledCount   int64                    `json:"disabledCount"`   // 禁用状态总量
	VerifiedCount   int64                    `json:"verifiedCount"`   // 已验证总量
	UnverifiedCount int64                    `json:"unverifiedCount"` // 未验证总量
}

// VendorStatItem 厂商统计项
type VendorStatItem struct {
	VendorType string `json:"vendorType"` // 厂商类型（如 aws, cloudflare）
	Count      int64  `json:"count"`      // 该厂商的账户数量
}

// VendorAccountStatsResponse 云厂商账户统计信息响应
type VendorAccountStatsResponse struct {
	TotalAccounts    int64             `json:"totalAccounts"`    // 总账户数
	VerifiedAccounts int64             `json:"verifiedAccounts"` // 已验证账户数
	VendorBreakdown  []*VendorStatItem `json:"vendorBreakdown"`  // 按厂商分类的账户数
}
