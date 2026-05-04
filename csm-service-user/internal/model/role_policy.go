package model

import (
	"time"

	"github.com/google/uuid"
)

type RolePolicy struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`

	RoleID   uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_role_policy" json:"roleId"`
	PolicyID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_role_policy" json:"policyId"`
}

func (RolePolicy) TableName() string {
	return "role_policies"
}
