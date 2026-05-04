package model

import (
	"csm-common/db"
	"time"

	"github.com/google/uuid"
)

// Plan 套餐表
type Plan struct {
	db.CommonModel
	Name         string `gorm:"column:name;size:128;not null;comment:套餐名称"`
	Description  string `gorm:"column:description;size:512;comment:套餐描述"`
	Details      string `gorm:"column:details;type:jsonb;comment:套餐详情（JSON）"`
	Price        int64  `gorm:"column:price;not null;comment:价格（分/月）"`
	BillingCycle int32  `gorm:"column:billing_cycle;not null;comment:计费周期（月）"`
	Status       int32  `gorm:"column:status;default:1;comment:状态：0-下架，1-上架"`
}

func (Plan) TableName() string {
	return "plan"
}

// UserPlan 用户套餐关联表
type UserPlan struct {
	db.CommonModel
	UserID     uuid.UUID `gorm:"column:user_id;not null;comment:用户ID"`
	PlanID     uuid.UUID `gorm:"column:plan_id;not null;comment:套餐ID"`
	StartedAt  time.Time `gorm:"column:started_at;type:date;not null;comment:开通日期"`
	ExpireAt   time.Time `gorm:"column:expire_at;type:date;not null;comment:到期日期"`
	Status     int32     `gorm:"column:status;default:1;comment:状态：0-过期，1-生效中"`
	SourceType int32     `gorm:"column:source_type;default:0;comment:来源类型：0-试用，1-购买"`
}

func (UserPlan) TableName() string {
	return "user_plan"
}
