package model

import (
	"csm-common/db"
)

type Role struct {
	db.CommonModel
	Name        string  `gorm:"type:varchar(128);not null;unique"`              // 角色唯一标识
	DisplayName string  `gorm:"type:varchar(255);not null" json:"displayName"`  // 显示名称
	Description *string `gorm:"type:varchar(500)" json:"description,omitempty"` // 可空字段建议用指针
	Type        string  `gorm:"type:varchar(64);default:custom" json:"type"`    // system/custom
}

func (r Role) TableName() string {
	return "roles"
}
