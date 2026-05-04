package model

import "csm-common/db"

// UserGroup 用户分组表
type UserGroup struct {
	db.CommonModel
	Name   string  `gorm:"type:varchar;not null;uniqueIndex:uk_user_groups_name_active,where:deleted_at IS NULL"`
	Remark *string `gorm:"type:varchar"`
}

func (UserGroup) TableName() string {
	return "user_groups"
}
