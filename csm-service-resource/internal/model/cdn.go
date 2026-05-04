package model

import (
	"context"
	"errors"
	"time"

	"csm-common/db"
	"csm-common/enums"

	"gorm.io/gorm"
)

// CDNDomain CDN 域名实际资源表
type CDNDomain struct {
	db.CommonModel
	Domain string                `gorm:"column:domain;size:255;not null;comment:CDN 域名"`
	Origin string                `gorm:"column:origin;size:255;comment:回源地址"`
	Status enums.DeployStateType `gorm:"column:status;size:20;default:'Creating';comment:状态：Creating/Deploying/Running/Paused/Failed/Deleted"`
	UserID string                `gorm:"column:user_id;size:36;index;comment:用户 ID（UUID 格式）"`
	Vendor string                `gorm:"column:vendor;size:50;comment:云厂商类型"`

	// 关联的任务 ID（当前正在执行的任务）
	CurrentTaskID string `gorm:"column:current_task_id;size:36;index;comment:当前任务 ID"`

	// 厂商返回的信息
	ExternalID  string `gorm:"column:external_id;size:255;comment:厂商资源 ID"`
	CNAME       string `gorm:"column:cname;size:255;comment:CDN 接入点"`
	NameServers string `gorm:"column:name_servers;size:512;comment:NS 列表（逗号分隔）"`

	// SSL 信息
	SSLStatus string `gorm:"column:ssl_status;size:50;comment:SSL 状态"`
	SSLID     string `gorm:"column:ssl_id;size:255;comment:SSL 证书 ID"`

	// 业务信息
	BusinessType string `gorm:"column:business_type;size:50;comment:业务类型：video, download, web"`

	// 部署状态
	LastError  string     `gorm:"column:last_error;type:text;comment:最近一次错误信息"`
	DeployedAt *time.Time `gorm:"column:deployed_at;comment:部署成功时间"`
}

// TableName 指定表名
func (CDNDomain) TableName() string {
	return "cdn_domain"
}

// ============================================================================
// CDNDomainRepo CDN 域名仓储
// ============================================================================

// CDNDomainRepo CDN 域名数据访问层
type CDNDomainRepo struct {
	db *gorm.DB
}

// NewCDNDomainRepo 创建 CDN 域名仓储实例
func NewCDNDomainRepo(db *gorm.DB) *CDNDomainRepo {
	return &CDNDomainRepo{db: db}
}

// Create 创建 CDN 域名记录
func (r *CDNDomainRepo) Create(ctx context.Context, cdn *CDNDomain) error {
	return r.db.WithContext(ctx).Create(cdn).Error
}

// GetByID 根据 ID 获取 CDN 域名记录
func (r *CDNDomainRepo) GetByID(ctx context.Context, id string) (*CDNDomain, error) {
	var cdn CDNDomain
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&cdn).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("cdn domain not found")
		}
		return nil, err
	}
	return &cdn, nil
}

// GetByDomain 根据域名获取 CDN 记录
func (r *CDNDomainRepo) GetByDomain(ctx context.Context, domain string) (*CDNDomain, error) {
	var cdn CDNDomain
	err := r.db.WithContext(ctx).Where("domain = ?", domain).Take(&cdn).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("cdn domain not found")
		}
		return nil, err
	}
	return &cdn, nil
}

// UpdateStatus 更新 CDN 状态
func (r *CDNDomainRepo) UpdateStatus(ctx context.Context, id string, status enums.DeployStateType) error {
	return r.db.WithContext(ctx).Model(&CDNDomain{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

// UpdateOnSuccess 更新 CDN 部署成功状态
func (r *CDNDomainRepo) UpdateOnSuccess(ctx context.Context, id, externalID, cname, taskID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&CDNDomain{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":          enums.DeployStateTypeActivate,
			"external_id":     externalID,
			"cname":           cname,
			"current_task_id": taskID,
			"deployed_at":     now,
			"last_error":      "",
			"updated_at":      now,
		}).Error
}

// UpdateOnFailed 更新 CDN 部署失败状态
func (r *CDNDomainRepo) UpdateOnFailed(ctx context.Context, id, errorMsg, taskID string) error {
	return r.db.WithContext(ctx).Model(&CDNDomain{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":          enums.DeployStateTypeFailed,
			"last_error":      errorMsg,
			"current_task_id": taskID,
			"updated_at":      time.Now(),
		}).Error
}

// UpdateTaskID 更新当前任务 ID
func (r *CDNDomainRepo) UpdateTaskID(ctx context.Context, id, taskID string) error {
	return r.db.WithContext(ctx).Model(&CDNDomain{}).
		Where("id = ?", id).
		Update("current_task_id", taskID).Error
}

// ListByUser 获取用户的所有 CDN 记录
func (r *CDNDomainRepo) ListByUser(ctx context.Context, userID string) ([]*CDNDomain, error) {
	var list []*CDNDomain
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&list).Error
	return list, err
}

// Delete 删除 CDN 记录（软删除）
func (r *CDNDomainRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&CDNDomain{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("cdn domain not found")
	}
	return nil
}
