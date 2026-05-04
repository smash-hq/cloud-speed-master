package model

import (
	"csm-common/db"
	"time"

	"github.com/google/uuid"
)

// Users 用户模型
type Users struct {
	db.CommonModel
	// 账号核心信息
	Status      string  `gorm:"type:varchar(64);default:'enable'" json:"status"`
	Username    string  `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	Password    string  `gorm:"type:varchar(255);not null" json:"-"`
	Email       string  `gorm:"type:varchar(128);not null" json:"email"`
	PhoneNumber *string `gorm:"type:varchar(20)" json:"phoneNumber"`

	// RAM相关字段
	UserType     string     `gorm:"type:varchar(64);default:'customer'" json:"userType"`
	IsRamUser    bool       `gorm:"default:false;index" json:"isRamUser"`
	ParentUserID *uuid.UUID `gorm:"type:uuid;index" json:"parentUserId"`
	CreatorID    *uuid.UUID `gorm:"type:uuid" json:"creatorId"`

	// 登录与安全
	LoginStatus         string     `gorm:"type:varchar(64);default:'enable'" json:"loginStatus"`
	LastLoginAt         *time.Time `json:"lastLoginAt"`
	FailedLoginAttempts int        `gorm:"default:0" json:"failedLoginAttempts"`
	LockedUntil         *time.Time `json:"lockedUntil"`

	// 其他
	AccessKeyCount int     `gorm:"default:0" json:"accessKeyCount"`
	Remark         *string `gorm:"type:varchar(255)" json:"remark"`

	// 关系
	ParentUser *Users `gorm:"foreignKey:ParentUserID" json:"parent_user,omitempty"`
	Creator    *Users `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
}

func (u *Users) TableName() string {
	return "users"
}
