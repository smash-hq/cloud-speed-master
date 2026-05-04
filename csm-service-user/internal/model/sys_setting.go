package model

import (
	"csm-common/db"
	"encoding/json"
)

// SystemSetting 系统配置
type SystemSetting struct {
	db.CommonModel
	UpdatedBy    json.RawMessage `gorm:"column:updated_by;type:jsonb;comment:最后更新人(JSON，包含user_id和username)" json:"updatedBy"`
	SettingTitle string          `gorm:"column:setting_title;type:varchar;not null;comment:该配置项名称" json:"settingTitle"`
	SettingKey   string          `gorm:"column:setting_key;type:varchar;not null;uniqueIndex:u_idx_system_setting_setting_key;comment:配置项唯一标识Key" json:"settingKey"`
	SettingValue string          `gorm:"column:setting_value;type:varchar;not null;comment:配置项的值" json:"settingValue"`
	GroupName    string          `gorm:"column:group_name;type:varchar;not null;comment:配置分组名称" json:"groupName"`
	Description  string          `gorm:"column:description;type:varchar;comment:用户界面上展示关于该字段的描述" json:"description"`
	Remark       string          `gorm:"column:remark;type:varchar;comment:仅后端在数据库查看的备注信息" json:"remark"`
}

func (SystemSetting) TableName() string {
	return "sys_setting"
}
