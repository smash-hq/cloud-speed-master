package model

import (
	"context"
	"csm-common/db"
	"csm-common/enums"
	"csm-common/errorx"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Template 通知模板管理表
// 索引说明：
//   - idx_type: 按模板类型筛选
//   - idx_channel: 按通知渠道筛选
//   - idx_status: 按启用状态筛选
type Template struct {
	db.CommonModel

	// 模板基本信息
	Name    string             `gorm:"column:name;size:128;not null;comment:模板名称"`
	Type    enums.TemplateType `gorm:"column:type;size:32;not null;index:idx_type;comment:模板类型"`
	Channel enums.NotifyType   `gorm:"column:channel;size:32;not null;index:idx_channel;comment:通知渠道：email/sms/telegram/internal_message"`
	Title   string             `gorm:"column:title;size:255;comment:模板标题"`
	Content string             `gorm:"column:content;type:text;not null;comment:模板内容（支持变量占位符）"`

	// 状态控制
	Enabled bool `gorm:"column:enabled;default:true;index:idx_status;comment:是否启用"`

	// 多语言支持
	Lang    string `gorm:"column:lang;size:16;default:zh-CN;comment:语言：zh-CN/en-US/ja-JP"`
	Version int32  `gorm:"column:version;default:1;comment:模板版本号"`

	// 其他
	Description string `gorm:"column:description;size:512;comment:模板描述"`
	ExtraData   string `gorm:"column:extra_data;type:text;comment:扩展数据（JSON 格式）"`
}

// TableName 指定表名
func (Template) TableName() string {
	return "template"
}

// TemplateFilter 模板查询过滤条件
type TemplateFilter struct {
	ID       string             `json:"id,omitempty"`      // 按 ID 筛选
	Type     enums.TemplateType `json:"type,omitempty"`    // 按模板类型筛选
	Channel  enums.NotifyType   `json:"channel,omitempty"` // 按通知渠道筛选
	Enabled  *bool              `json:"enabled,omitempty"` // 按启用状态筛选
	Lang     string             `json:"lang,omitempty"`    // 按语言筛选
	Name     string             `json:"name,omitempty"`    // 按名称模糊搜索
	Page     int32              `json:"page"`              // 页码
	PageSize int32              `json:"page_size"`         // 每页数量
}

// TemplateForm 创建/更新模板表单
// 创建时 ID 为空，更新时 ID 必填；其余字段为空表示不修改
type TemplateForm struct {
	ID          uuid.UUID          `json:"id"`                      // 更新时必填
	Name        string             `json:"name" binding:"required"` // 模板名称（必填）
	Type        enums.TemplateType `json:"type" binding:"required"` // 模板类型（必填）
	Channel     enums.NotifyType   `json:"channel"`                 // 通知渠道
	Title       string             `json:"title"`                   // 模板标题
	Content     string             `json:"content"`                 // 模板内容
	Enabled     *bool              `json:"enabled"`                 // 是否启用（nil=不修改）
	Lang        string             `json:"lang"`                    // 语言
	Description string             `json:"description"`             // 模板描述
	ExtraData   string             `json:"extra_data"`              // 扩展数据
}

// TemplateRepository 模板仓储接口
type TemplateRepository interface {
	// Create 创建模板
	Create(ctx context.Context, form *TemplateForm) (*Template, error)

	// ExistsByTypeAndChannel 检查指定渠道下类型的模板是否已存在
	ExistsByTypeAndChannel(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType) (bool, error)

	// Update 更新模板
	Update(ctx context.Context, form *TemplateForm) (*Template, error)

	// Delete 删除模板（软删除）
	Delete(ctx context.Context, id uuid.UUID) error

	// GetByID 根据 ID 获取模板详情
	GetByID(ctx context.Context, id uuid.UUID) (*Template, error)

	// GetByTypeAndChannel 根据类型和渠道获取模板
	GetByTypeAndChannel(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType) (*Template, error)

	// GetByTypeChannelLang 根据类型、渠道和语言获取模板
	GetByTypeChannelLang(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType, lang string) (*Template, error)

	// List 查询模板列表
	List(ctx context.Context, filter TemplateFilter) ([]*Template, int64, error)

	// UpdateVersion 更新模板版本号
	UpdateVersion(ctx context.Context, id uuid.UUID) error

	// SetStatus 设置模板启用/禁用状态
	SetStatus(ctx context.Context, id uuid.UUID, enabled bool) error

	// ToggleStatus 切换模板启用/禁用状态，返回切换后的状态值
	ToggleStatus(ctx context.Context, id uuid.UUID) (bool, error)
}

// templateRepository 模板仓储实现
type templateRepository struct {
	db *gorm.DB
}

// NewTemplateRepo 创建模板仓储实例
func NewTemplateRepo(db *gorm.DB) TemplateRepository {
	return &templateRepository{db: db}
}

// Create 创建模板
func (r *templateRepository) Create(ctx context.Context, form *TemplateForm) (*Template, error) {
	// 检查 channel 下同类型的模板是否已存在
	exists, err := r.ExistsByTypeAndChannel(ctx, form.Type, form.Channel)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New(fmt.Sprintf("template of type %s already exists, only one template per type is allowed", form.Type))
	}

	tpl := &Template{
		Name:        form.Name,
		Type:        form.Type,
		Channel:     form.Channel,
		Title:       form.Title,
		Content:     form.Content,
		Enabled:     true,
		Lang:        form.Lang,
		Version:     1,
		Description: form.Description,
		ExtraData:   form.ExtraData,
	}
	if tpl.Lang == "" {
		tpl.Lang = "zh-CN"
	}
	if form.Enabled != nil {
		tpl.Enabled = *form.Enabled
	}

	if err := r.db.WithContext(ctx).Create(tpl).Error; err != nil {
		return nil, err
	}
	return tpl, nil
}

// ExistsByTypeAndChannel 检查指定类型的模板是否已存在
func (r *templateRepository) ExistsByTypeAndChannel(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Template{}).Where("type = ? AND channel = ?", templateType.String(), channel.String()).Count(&count).Error
	if err != nil {
		return false, errorx.AlreadyExists(channel.String()+" template", "type", templateType.String())
	}
	return count > 0, nil
}

// Update 更新模板（部分更新，零值字段不修改）
func (r *templateRepository) Update(ctx context.Context, form *TemplateForm) (*Template, error) {
	origin, err := r.GetByID(ctx, form.ID)
	if err != nil {
		return nil, err
	}
	if origin.Type == enums.TemplateSystemTestType {
		return nil, errorx.ErrForbidden
	}
	version := origin.Version

	updates := make(map[string]interface{})
	if form.Name != "" {
		updates["name"] = form.Name
	}
	if form.Type != "" {
		updates["type"] = form.Type
	}
	if form.Channel != "" {
		updates["channel"] = form.Channel
	}
	if form.Title != "" {
		updates["title"] = form.Title
	}
	if form.Content != "" {
		updates["content"] = form.Content
	}
	if form.Enabled != nil {
		updates["enabled"] = *form.Enabled
	}
	if form.Lang != "" {
		updates["lang"] = form.Lang
	}
	if form.Description != "" {
		updates["description"] = form.Description
	}
	if form.ExtraData != "" {
		updates["extra_data"] = form.ExtraData
	}
	updates["version"] = version + 1

	if len(updates) == 0 {
		return r.GetByID(ctx, form.ID)
	}

	updates["updated_at"] = time.Now()
	if err := r.db.WithContext(ctx).Model(&Template{}).Where("id = ?", form.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	return r.GetByID(ctx, form.ID)
}

// Delete 删除模板（软删除）
func (r *templateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	byID, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if byID.Type == enums.TemplateSystemTestType {
		return errorx.ErrForbidden
	}
	result := r.db.WithContext(ctx).Delete(&Template{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("template not found")
	}
	return nil
}

// GetByID 根据 ID 获取模板详情
func (r *templateRepository) GetByID(ctx context.Context, id uuid.UUID) (*Template, error) {
	var tpl Template
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&tpl).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("template not found")
		}
		return nil, err
	}
	return &tpl, nil
}

// GetByTypeAndChannel 根据类型和渠道获取模板（默认取第一条启用的）
func (r *templateRepository) GetByTypeAndChannel(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType) (*Template, error) {
	var tpl Template
	err := r.db.WithContext(ctx).
		Where("type = ? AND channel = ? AND enabled = ?", templateType, channel, true).
		Order("version DESC").
		Take(&tpl).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tpl, nil
}

// GetByTypeChannelLang 根据类型、渠道和语言获取模板
func (r *templateRepository) GetByTypeChannelLang(ctx context.Context, templateType enums.TemplateType, channel enums.NotifyType, lang string) (*Template, error) {
	var tpl Template
	err := r.db.WithContext(ctx).
		Where("type = ? AND channel = ? AND lang = ? AND enabled = ?", templateType, channel, lang, true).
		Order("version DESC").
		Take(&tpl).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tpl, nil
}

// List 查询模板列表
func (r *templateRepository) List(ctx context.Context, filter TemplateFilter) ([]*Template, int64, error) {
	query := r.db.WithContext(ctx).Model(&Template{})

	// ID 筛选
	if filter.ID != "" {
		id, err := uuid.Parse(filter.ID)
		if err == nil {
			query = query.Where("id = ?", id)
		}
	}

	// 模板类型筛选
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	// 通知渠道筛选
	if filter.Channel != "" {
		query = query.Where("channel = ?", filter.Channel)
	}

	// 启用状态筛选
	if filter.Enabled != nil {
		query = query.Where("enabled = ?", *filter.Enabled)
	}

	// 语言筛选
	if filter.Lang != "" {
		query = query.Where("lang = ?", filter.Lang)
	}

	// 名称模糊搜索
	if filter.Name != "" {
		query = query.Where("name LIKE ?", "%"+filter.Name+"%")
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
	var result []*Template
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&result).Error
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

// UpdateVersion 更新模板版本号（每次内容更新后自动递增）
func (r *templateRepository) UpdateVersion(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&Template{}).
		Where("id = ?", id).
		UpdateColumn("version", gorm.Expr("version + ?", 1)).Error
}

// SetStatus 设置模板启用/禁用状态
func (r *templateRepository) SetStatus(ctx context.Context, id uuid.UUID, enabled bool) error {
	byID, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if byID.Type == enums.TemplateSystemTestType {
		return errorx.ErrForbidden
	}
	result := r.db.WithContext(ctx).Model(&Template{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"enabled":    enabled,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("template not found")
	}
	return nil
}

// ToggleStatus 切换模板启用/禁用状态，返回切换后的状态值
func (r *templateRepository) ToggleStatus(ctx context.Context, id uuid.UUID) (bool, error) {
	tpl, err := r.GetByID(ctx, id)
	if err != nil {
		return false, err
	}
	if tpl.Type == enums.TemplateSystemTestType {
		return false, errorx.ErrForbidden
	}

	newStatus := !tpl.Enabled
	if err := r.SetStatus(ctx, id, newStatus); err != nil {
		return false, err
	}
	return newStatus, nil
}
