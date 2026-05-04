package model

import "csm-common/db"

// DNSZone DNS 区域表
type DNSZone struct {
	db.CommonModel
	Domain    string `gorm:"column:domain;size:255;not null;unique;comment:域名"`
	Status    int32  `gorm:"column:status;default:1;comment:状态：0-配置中，1-active，2-pending"`
	UserID    string `gorm:"column:user_id;size:36;index;comment:用户 ID（UUID 格式）;index;comment:用户 ID"`
	AccountID string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID（UUID 格式）;index;comment:云厂商账号 ID"`

	// 厂商返回的信息
	ExternalID  string `gorm:"column:external_id;size:255;comment:厂商 Zone ID"`
	NameServers string `gorm:"column:name_servers;size:512;comment:NS 列表（逗号分隔）"`
	NSStatus    string `gorm:"column:ns_status;size:50;comment:NS 匹配状态"`
}

// TableName 指定表名
func (DNSZone) TableName() string {
	return "dns_zone"
}
