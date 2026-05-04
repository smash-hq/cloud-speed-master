package model

import (
	"csm-common/db"
)

// ===== 存储资源 Model =====

// Bucket OSS Bucket 表
type Bucket struct {
	db.CommonModel
	Name         string `gorm:"column:name;size:255;not null;comment:Bucket 名称"`
	Region       string `gorm:"column:region;size:100;comment:区域"`
	StorageClass string `gorm:"column:storage_class;size:50;comment:存储类型"`
	UserID       string `gorm:"column:user_id;size:36;index;comment:用户 ID"`
	AccountID    string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID"`
	ExternalID   string `gorm:"column:external_id;size:255;comment:厂商 Bucket ID"`
}

// TableName 指定表名
func (Bucket) TableName() string {
	return "storage_bucket"
}

// FileSystem NAS 文件系统表
type FileSystem struct {
	db.CommonModel
	Name       string `gorm:"column:name;size:255;not null;comment:文件系统名称"`
	Region     string `gorm:"column:region;size:100;comment:区域"`
	Protocol   string `gorm:"column:protocol;size:50;comment:协议类型（NFS, SMB）"`
	CapacityGB int64  `gorm:"column:capacity_gb;comment:容量（GB）"`
	UserID     string `gorm:"column:user_id;size:36;index;comment:用户 ID"`
	AccountID  string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID"`
	ExternalID string `gorm:"column:external_id;size:255;comment:厂商文件系统 ID"`
	Status     string `gorm:"column:status;size:50;comment:状态"`
}

// TableName 指定表名
func (FileSystem) TableName() string {
	return "storage_file_system"
}

// ===== 数据库资源 Model =====

// DBInstance RDS 实例表
type DBInstance struct {
	db.CommonModel
	Name          string `gorm:"column:name;size:255;not null;comment:实例名称"`
	Engine        string `gorm:"column:engine;size:50;comment:数据库引擎（MySQL, PostgreSQL 等）"`
	Version       string `gorm:"column:version;size:50;comment:版本"`
	Region        string `gorm:"column:region;size:100;comment:区域"`
	InstanceClass string `gorm:"column:instance_class;size:100;comment:实例规格"`
	StorageGB     int64  `gorm:"column:storage_gb;comment:存储容量（GB）"`
	Endpoint      string `gorm:"column:endpoint;size:255;comment:连接地址"`
	Port          int32  `gorm:"column:port;comment:端口"`
	UserID        string `gorm:"column:user_id;size:36;index;comment:用户 ID"`
	AccountID     string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID"`
	ExternalID    string `gorm:"column:external_id;size:255;comment:厂商实例 ID"`
	Status        string `gorm:"column:status;size:50;comment:状态（running, stopped, restarting）"`
}

// TableName 指定表名
func (DBInstance) TableName() string {
	return "database_instance"
}

// Database 数据库表（Instance 内的具体数据库）
type Database struct {
	db.CommonModel
	InstanceID string `gorm:"column:instance_id;size:36;index;comment:所属实例 ID"`
	Name       string `gorm:"column:name;size:255;not null;comment:数据库名称"`
	Charset    string `gorm:"column:charset;size:50;comment:字符集"`
	Collation  string `gorm:"column:collation;size:50;comment:排序规则"`
	UserID     string `gorm:"column:user_id;size:36;index;comment:用户 ID"`
	AccountID  string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID"`
	ExternalID string `gorm:"column:external_id;size:255;comment:厂商数据库 ID"`
}

// TableName 指定表名
func (Database) TableName() string {
	return "database_db"
}

// CDNCertificate CDN 证书表
type CDNCertificate struct {
	db.CommonModel
	Domain     string `gorm:"column:domain;size:255;not null;comment:域名"`
	Cert       string `gorm:"column:cert;type:text;comment:证书内容"`
	PrivateKey string `gorm:"column:private_key;type:text;comment:私钥（加密存储）"`
	UserID     string `gorm:"column:user_id;size:36;index;comment:用户 ID"`
	AccountID  string `gorm:"column:account_id;size:36;index;comment:云厂商账号 ID"`
	ExternalID string `gorm:"column:external_id;size:255;comment:厂商证书 ID"`
	Status     string `gorm:"column:status;size:50;comment:状态"`
	ExpiresAt  int64  `gorm:"column:expires_at;comment:过期时间戳"`
}

// TableName 指定表名
func (CDNCertificate) TableName() string {
	return "cdn_certificate"
}
