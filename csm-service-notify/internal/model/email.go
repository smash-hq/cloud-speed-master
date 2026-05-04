package model

import (
	"context"
	"csm-common/db"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EmailConfig 邮件服务配置表
// 索引说明：
//   - idx_enabled: 按启用状态筛选
//   - idx_name: 按配置名称筛选
type EmailConfig struct {
	db.CommonModel

	// 配置基本信息
	Name    string `gorm:"column:name;size:128;not null;index:idx_name;comment:配置名称"`
	HostURL string `gorm:"column:host_url;size:255;comment:Host 地址（如 https://xxx.com）"`

	// SMTP 配置
	SMTPServer string `gorm:"column:smtp_server;size:255;not null;comment:SMTP 服务器地址（如 smtp.gmail.com）"`
	SMTPPort   int32  `gorm:"column:smtp_port;not null;comment:SMTP 端口（如 465/587）"`
	SMTPUser   string `gorm:"column:smtp_user;size:255;not null;comment:SMTP 用户名/邮箱地址"`
	SMTPPass   string `gorm:"column:smtp_pass;size:255;not null;comment:SMTP 密码/应用专用密码"`

	// 安全设置
	EnableSSL bool `gorm:"column:enable_ssl;default:true;comment:是否启用 SSL 连接"`

	// 状态控制
	Enabled bool `gorm:"column:enabled;default:true;index:idx_enabled;comment:是否启用"`

	// 其他
	Description string `gorm:"column:description;size:512;comment:配置描述"`
}

// TableName 指定表名
func (EmailConfig) TableName() string {
	return "email_config"
}

// EmailConfigFilter 邮件配置查询过滤条件
type EmailConfigFilter struct {
	ID       string `json:"id,omitempty"`      // 按 ID 筛选
	Name     string `json:"name,omitempty"`    // 按名称筛选/模糊搜索
	Enabled  *bool  `json:"enabled,omitempty"` // 按启用状态筛选
	Page     int32  `json:"page"`              // 页码
	PageSize int32  `json:"page_size"`         // 每页数量
}

// EmailConfigForm 创建/更新邮件配置表单
type EmailConfigForm struct {
	ID          uuid.UUID `json:"id"`                      // 更新时必填
	Name        string    `json:"name" binding:"required"` // 配置名称（必填）
	HostURL     string    `json:"host_url"`                // Host 地址
	SMTPServer  string    `json:"smtp_server"`             // SMTP 服务器
	SMTPPort    int32     `json:"smtp_port"`               // SMTP 端口
	SMTPUser    string    `json:"smtp_user"`               // SMTP 用户名
	SMTPPass    string    `json:"smtp_pass"`               // SMTP 密码
	EnableSSL   *bool     `json:"enable_ssl"`              // 是否启用 SSL（nil=不修改）
	Enabled     *bool     `json:"enabled"`                 // 是否启用（nil=不修改）
	Description string    `json:"description"`             // 配置描述
}

// EmailConfigRepository 邮件配置仓储接口
type EmailConfigRepository interface {
	// Create 创建邮件配置
	Create(ctx context.Context, form *EmailConfigForm) (*EmailConfig, error)

	// Update 更新邮件配置
	Update(ctx context.Context, form *EmailConfigForm) (*EmailConfig, error)

	// Delete 删除邮件配置（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// GetByID 根据 ID 获取配置详情
	GetByID(ctx context.Context, id uuid.UUID) (*EmailConfig, error)

	// GetEnabled 获取已启用的配置（取最新的一条）
	GetEnabled(ctx context.Context) (*EmailConfig, error)

	// List 查询配置列表
	List(ctx context.Context, filter EmailConfigFilter) ([]*EmailConfig, int64, error)

	// SetStatus 设置启用/禁用状态
	SetStatus(ctx context.Context, id uuid.UUID, enabled bool) error

	// ToggleStatus 切换启用/禁用状态，返回切换后的状态
	ToggleStatus(ctx context.Context, id uuid.UUID) (bool, error)
}

// emailConfigRepository 邮件配置仓储实现
type emailConfigRepository struct {
	db *gorm.DB
}

// NewEmailConfigRepo 创建邮件配置仓储实例
func NewEmailConfigRepo(db *gorm.DB) EmailConfigRepository {
	return &emailConfigRepository{db: db}
}

// Create 创建邮件配置
func (r *emailConfigRepository) Create(ctx context.Context, form *EmailConfigForm) (*EmailConfig, error) {
	cfg := &EmailConfig{
		Name:        form.Name,
		HostURL:     form.HostURL,
		SMTPServer:  form.SMTPServer,
		SMTPPort:    form.SMTPPort,
		SMTPUser:    form.SMTPUser,
		SMTPPass:    form.SMTPPass,
		Enabled:     true,
		EnableSSL:   true,
		Description: form.Description,
	}
	if form.Enabled != nil {
		cfg.Enabled = *form.Enabled
	}
	if form.EnableSSL != nil {
		cfg.EnableSSL = *form.EnableSSL
	}

	if err := r.db.WithContext(ctx).Create(cfg).Error; err != nil {
		return nil, err
	}
	return cfg, nil
}

// Update 更新邮件配置（部分更新，零值字段不修改）
func (r *emailConfigRepository) Update(ctx context.Context, form *EmailConfigForm) (*EmailConfig, error) {
	if _, err := r.GetByID(ctx, form.ID); err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	if form.Name != "" {
		updates["name"] = form.Name
	}
	if form.HostURL != "" {
		updates["host_url"] = form.HostURL
	}
	if form.SMTPServer != "" {
		updates["smtp_server"] = form.SMTPServer
	}
	if form.SMTPPort > 0 {
		updates["smtp_port"] = form.SMTPPort
	}
	if form.SMTPUser != "" {
		updates["smtp_user"] = form.SMTPUser
	}
	if form.SMTPPass != "" {
		updates["smtp_pass"] = form.SMTPPass
	}
	if form.EnableSSL != nil {
		updates["enable_ssl"] = *form.EnableSSL
	}
	if form.Enabled != nil {
		updates["enabled"] = *form.Enabled
	}
	if form.Description != "" {
		updates["description"] = form.Description
	}

	if len(updates) == 0 {
		return r.GetByID(ctx, form.ID)
	}

	updates["updated_at"] = time.Now()
	if err := r.db.WithContext(ctx).Model(&EmailConfig{}).Where("id = ?", form.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	return r.GetByID(ctx, form.ID)
}

// Delete 删除邮件配置（软删除）
func (r *emailConfigRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&EmailConfig{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("email config not found")
	}
	return nil
}

// GetByID 根据 ID 获取配置详情
func (r *emailConfigRepository) GetByID(ctx context.Context, id uuid.UUID) (*EmailConfig, error) {
	var cfg EmailConfig
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&cfg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("email config not found")
		}
		return nil, err
	}
	return &cfg, nil
}

// GetEnabled 获取已启用的配置（取最新的一条）
func (r *emailConfigRepository) GetEnabled(ctx context.Context) (*EmailConfig, error) {
	var cfg EmailConfig
	err := r.db.WithContext(ctx).
		Where("enabled = ?", true).
		Order("created_at DESC").
		Take(&cfg).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cfg, nil
}

// List 查询配置列表
func (r *emailConfigRepository) List(ctx context.Context, filter EmailConfigFilter) ([]*EmailConfig, int64, error) {
	query := r.db.WithContext(ctx).Model(&EmailConfig{})

	// ID 筛选
	if filter.ID != "" {
		id, err := uuid.Parse(filter.ID)
		if err == nil {
			query = query.Where("id = ?", id)
		}
	}

	// 名称模糊搜索
	if filter.Name != "" {
		query = query.Where("name LIKE ?", "%"+filter.Name+"%")
	}

	// 启用状态筛选
	if filter.Enabled != nil {
		query = query.Where("enabled = ?", *filter.Enabled)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页参数校验
	page := filter.Page
	pageSize := filter.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 分页查询
	var result []*EmailConfig
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&result).Error
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

// SetStatus 设置启用/禁用状态
func (r *emailConfigRepository) SetStatus(ctx context.Context, id uuid.UUID, enabled bool) error {
	result := r.db.WithContext(ctx).Model(&EmailConfig{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"enabled":    enabled,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("email config not found")
	}
	return nil
}

// ToggleStatus 切换启用/禁用状态，返回切换后的状态
func (r *emailConfigRepository) ToggleStatus(ctx context.Context, id uuid.UUID) (bool, error) {
	cfg, err := r.GetByID(ctx, id)
	if err != nil {
		return false, err
	}

	newStatus := !cfg.Enabled
	if err := r.SetStatus(ctx, id, newStatus); err != nil {
		return false, err
	}
	return newStatus, nil
}

// EmailSendStatus 发送状态
type EmailSendStatus string

const (
	EmailSendStatusPending EmailSendStatus = "pending" // 待发送
	EmailSendStatusSuccess EmailSendStatus = "success" // 发送成功
	EmailSendStatusFailed  EmailSendStatus = "failed"  // 发送失败
)

// EmailSendRecord 邮件发送记录表
type EmailSendRecord struct {
	db.CommonModel

	UserID       string          `gorm:"column:user_id;not null;index:idx_user_id;comment:用户ID"`
	Email        string          `gorm:"column:email;size:255;not null;comment:收件人邮箱"`
	TemplateType string          `gorm:"column:template_type;size:64;not null;comment:模板类型"`
	Subject      string          `gorm:"column:subject;size:255;comment:邮件主题"`
	MessageID    string          `gorm:"column:message_id;size:255;index:idx_message_id;comment:消息ID"`
	Status       EmailSendStatus `gorm:"column:status;default:pending;comment:发送状态"`
	ErrorMsg     string          `gorm:"column:error_msg;size:512;comment:失败原因"`
}

// TableName 指定表名
func (EmailSendRecord) TableName() string {
	return "email_send_record"
}

// EmailSendRecordRepository 邮件发送记录仓储接口
type EmailSendRecordRepository interface {
	// Create 创建发送记录
	Create(ctx context.Context, record *EmailSendRecord) error

	// GetByID 根据 ID 获取记录
	GetByID(ctx context.Context, id uuid.UUID) (*EmailSendRecord, error)

	// List 查询用户的发送记录
	List(ctx context.Context, userID string, page, pageSize int32) ([]*EmailSendRecord, int64, error)

	// Delete 删除记录（软删除）
	Delete(ctx context.Context, id uuid.UUID) error
}

// emailSendRecordRepository 邮件发送记录仓储实现
type emailSendRecordRepository struct {
	db *gorm.DB
}

// NewEmailSendRecordRepo 创建邮件发送记录仓储实例
func NewEmailSendRecordRepo(db *gorm.DB) EmailSendRecordRepository {
	return &emailSendRecordRepository{db: db}
}

// Create 创建发送记录
func (r *emailSendRecordRepository) Create(ctx context.Context, record *EmailSendRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID 根据 ID 获取记录
func (r *emailSendRecordRepository) GetByID(ctx context.Context, id uuid.UUID) (*EmailSendRecord, error) {
	var record EmailSendRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("email send record not found")
		}
		return nil, err
	}
	return &record, nil
}

// List 查询用户的发送记录
func (r *emailSendRecordRepository) List(ctx context.Context, userID string, page, pageSize int32) ([]*EmailSendRecord, int64, error) {
	query := r.db.WithContext(ctx).Model(&EmailSendRecord{})
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	var records []*EmailSendRecord
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// Delete 删除记录（软删除）
func (r *emailSendRecordRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&EmailSendRecord{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("email send record not found")
	}
	return nil
}
