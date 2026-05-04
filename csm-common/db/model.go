package db

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IModel 模型基础接口
type IModel interface {
	GetID() uuid.UUID
	GetField(name string) (interface{}, error)
}

// CommonModel UUID 主键模型
type CommonModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CreatedAt time.Time      `gorm:"type:timestamp;default:current_timestamp;autoCreateTime;comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"type:timestamp;default:current_timestamp;autoUpdateTime;comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// GetID 获取模型 ID
func (m *CommonModel) GetID() uuid.UUID {
	return m.ID
}

// GetField 获取字段值（通过反射实现）
func (m *CommonModel) GetField(name string) (interface{}, error) {
	switch name {
	case "id", "ID":
		return m.ID, nil
	default:
		return nil, fmt.Errorf("field %s not found", name)
	}
}
