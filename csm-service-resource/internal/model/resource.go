package model

import (
	"csm-common/db"

	"github.com/google/uuid"
)

// ===== 资源分类管理相关模型 =====

// ResourceCategory 资源分类表（一级分类：如"网络与 DNC"、"存储"）
type ResourceCategory struct {
	db.CommonModel
	Name        string `gorm:"column:name;size:100;not null;unique;comment:分类名称（如：网络与 DNC、存储）"`
	Code        string `gorm:"column:code;size:50;not null;unique;comment:分类编码（如：network_dnc、storage）"`
	Type        string `gorm:"column:type;size:50;not null;comment:资源大类类型（如：network、storage、compute、database）"`
	Icon        string `gorm:"column:icon;size:255;comment:图标 URL/路径"`
	Description string `gorm:"column:description;size:512;comment:分类描述"`
	SortOrder   int32  `gorm:"column:sort_order;default:0;comment:排序顺序"`
	Status      int32  `gorm:"column:status;default:1;comment:状态：0-禁用，1-启用"`

	// 关联关系
	ResourceDefinitions []ResourceDefinition `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

// TableName 指定表名
func (ResourceCategory) TableName() string {
	return "resource_category"
}

// ResourceDefinition 资源定义表（二级分类：具体资源类型，如 CDN 域名、OSS Bucket）
type ResourceDefinition struct {
	db.CommonModel
	CategoryID  uuid.UUID `gorm:"column:category_id;type:uuid;not null;index;comment:所属分类 ID"`
	Name        string    `gorm:"column:name;size:100;not null;comment:资源名称（如：CDN 域名、OSS Bucket）"`
	Code        string    `gorm:"column:code;size:50;not null;unique;comment:资源编码（如：cdn_domain、oss_bucket）"`
	Type        string    `gorm:"column:type;size:50;not null;comment:资源类型（如：cdn、dns、oss_minio、nas、ecs、rds）"`
	Icon        string    `gorm:"column:icon;size:255;comment:图标 URL/路径"`
	Description string    `gorm:"column:description;size:512;comment:资源描述"`
	APIScope    string    `gorm:"column:api_scope;size:255;comment:对应的 gRPC 接口范围"`
	DBTableName string    `gorm:"column:table_name;size:100;comment:底层物理表名"`
	FieldSchema string    `gorm:"column:field_schema;type:text;comment:字段 Schema 定义（JSON 格式）"`
	SortOrder   int32     `gorm:"column:sort_order;default:0;comment:排序顺序"`
	Status      int32     `gorm:"column:status;default:1;comment:状态：0-禁用，1-启用"`

	// 关联关系
	Category ResourceCategory `gorm:"foreignKey:CategoryID"`
}

// TableName 指定表名
func (ResourceDefinition) TableName() string {
	return "resource_definition"
}

// ===== 用户已开通资源相关模型 =====

// UserResource 用户已开通的资源表（记录用户开通了哪些资源类型）
type UserResource struct {
	db.CommonModel
	UserID        string     `gorm:"column:user_id;size:36;not null;index:idx_user_resource_status;comment:用户 ID（UUID 格式）"`
	ResourceDefID uuid.UUID  `gorm:"column:resource_def_id;type:uuid;not null;index:idx_user_resource_status;comment:资源定义 ID（关联 resource_definition）"`
	AccountID     *uuid.UUID `gorm:"column:account_id;type:uuid;index:idx_user_resource_status;comment:关联的云厂商账号 ID（可选，开通时指定）"`
	Status        int32      `gorm:"column:status;default:1;comment:状态：0-禁用，1-启用"`
	ActivatedAt   *int64     `gorm:"column:activated_at;comment:开通时间戳"`
	DeactivatedAt *int64     `gorm:"column:deactivated_at;comment:关闭时间戳"`

	// 关联关系（用于预加载）
	ResourceDefinition ResourceDefinition `gorm:"foreignKey:ResourceDefID"`
}

// TableName 指定表名
func (UserResource) TableName() string {
	return "user_resource"
}
