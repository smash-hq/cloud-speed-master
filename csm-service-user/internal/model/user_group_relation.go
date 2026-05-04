package model

import (
	"csm-common/db"

	"github.com/google/uuid"
)

// UserGroupRelation 用户和分组的关联表
type UserGroupRelation struct {
	db.CommonModel
	UserID  uuid.UUID `gorm:"type:uuid;not null;index:idx_user_group_relations_user_id;uniqueIndex:uk_user_group_active,where:deleted_at IS NULL"`
	GroupID uuid.UUID `gorm:"type:uuid;not null;index:idx_user_group_relations_group_id;uniqueIndex:uk_user_group_active,where:deleted_at IS NULL"`
}

func (UserGroupRelation) TableName() string {
	return "user_group_relations"
}
