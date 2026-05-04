package model

import (
	"csm-common/db"
	"encoding/json"
)

type Policy struct {
	db.CommonModel
	Name           string          `gorm:"type:varchar(128);not null;unique;comment:策略唯一标识名" json:"name"`
	DisplayName    string          `gorm:"type:varchar(255);not null;comment:策略显示名称" json:"displayName"`
	Description    *string         `gorm:"type:varchar(500);comment:策略描述" json:"description,omitempty"`
	PolicyDocument json.RawMessage `gorm:"type:jsonb;not null;comment:JSON格式的权限策略文档" json:"policyDocument"`
	Type           string          `gorm:"type:varchar(64);default:custom;comment:策略类型: system, custom" json:"type"`
}

func (Policy) TableName() string {
	return "policies"
}
