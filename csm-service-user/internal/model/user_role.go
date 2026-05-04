package model

import (
	"time"

	"github.com/google/uuid"
)

type UserRole struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"createdAt"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_user_role" json:"userId"`
	RoleID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_user_role" json:"roleId"`
}

func (r UserRole) TableName() string {
	return "user_roles"
}
