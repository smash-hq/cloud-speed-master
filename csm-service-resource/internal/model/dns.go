package model

import (
	"csm-common/db"
	"csm-common/enums"

	"github.com/google/uuid"
)

// DNSRecord DNS 记录表
type DNSRecord struct {
	db.CommonModel
	ZoneID     uuid.UUID           `gorm:"column:zone_id;type:uuid;not null;index;comment:所属区域 ID"`
	ZoneName   string              `gorm:"column:zone_name;size:255;index;comment:区域名称"`
	Name       string              `gorm:"column:name;size:255;not null;comment:主机记录"`
	Type       enums.DNSRecordType `gorm:"column:type;not null;comment:记录类型"`
	Value      string              `gorm:"column:value;size:512;not null;comment:记录值"`
	TTL        int32               `gorm:"column:ttl;default:600;comment:TTL(秒)"`
	Priority   int32               `gorm:"column:priority;default:0;comment:MX 记录优先级"`
	Proxied    bool                `gorm:"column:proxied;default:false;comment:是否开启 CDN 代理"`
	Status     int32               `gorm:"column:status;default:1;comment:状态"`
	UserID     string              `gorm:"column:user_id;size:36;index;comment:用户 ID（UUID 格式）;index;comment:用户 ID"`
	AccountID  string              `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID（UUID 格式）;index;comment:云厂商账号 ID"`
	ExternalID string              `gorm:"column:external_id;size:255;comment:厂商记录 ID"`
}

// TableName 指定表名
func (DNSRecord) TableName() string {
	return "dns_record"
}
