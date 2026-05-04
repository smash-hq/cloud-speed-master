package model

import (
	"csm-common/db"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Bulletin 公告表
type Bulletin struct {
	db.CommonModel
	Title      string `gorm:"column:title;size:255;not null;index:idx_title;comment:公告标题"`
	Content    string `gorm:"column:content;type:text;not null;comment:公告内容（富文本 HTML）"`
	Summary    string `gorm:"column:summary;size:512;comment:公告摘要（用于列表展示）"`
	CoverImage string `gorm:"column:cover_image;size:512;comment:封面图片 URL"`

	// 状态控制
	IsPublished bool `gorm:"column:is_published;default:false;index:idx_pub_popup_target;comment:是否发布（true-已发布，false-草稿）"`
	IsPopup     bool `gorm:"column:is_popup;default:false;index:idx_pub_popup_target;comment:是否弹窗展示（true-弹窗，false-普通列表）"`

	// 排序和展示
	Priority  int32 `gorm:"column:priority;default:0;index:idx_priority;comment:优先级（数字越大越靠前）"`
	ViewCount int64 `gorm:"column:view_count;default:0;comment:浏览次数"`

	// 时间控制
	PublishedAt *time.Time `gorm:"column:published_at;index:idx_published_time;comment:发布时间"`
	StartAt     *time.Time `gorm:"column:start_at;index:idx_start_end;comment:开始展示时间"`
	EndAt       *time.Time `gorm:"column:end_at;index:idx_start_end;comment:结束展示时间"`

	// 其他
	Author     string `gorm:"column:author;size:64;comment:发布者"`
	TargetType string `gorm:"column:target_type;size:32;default:all;index:idx_pub_popup_target;comment:目标用户类型：all/new/vip/etc"`
	ExtraData  string `gorm:"column:extra_data;type:text;comment:扩展数据（JSON 格式）"`
}

// TableName 指定表名
func (Bulletin) TableName() string {
	return "bulletin"
}

// BulletinFilter 公告查询过滤条件
type BulletinFilter struct {
	ID          string     `json:"id,omitempty"`                      // 按 ID 筛选
	Title       string     `json:"title,omitempty"`                   // 按标题筛选
	IsPublished *bool      `json:"is_published,omitempty"`            // 按发布状态筛选
	IsPopup     *bool      `json:"is_popup,omitempty"`                // 按弹窗状态筛选
	TargetType  string     `json:"target_type,omitempty"`             // 按目标类型筛选
	StartAt     *time.Time `json:"start_at,omitempty"`                // 开始展示时间
	EndAt       *time.Time `json:"end_at,omitempty"`                  // 结束展示时间
	Page        int32      `json:"page" binding:"min=1"`              // 页码
	PageSize    int32      `json:"page_size" binding:"min=1,max=100"` // 每页数量
}

// BulletinCreate 创建公告请求参数
type BulletinCreate struct {
	Title       string     `json:"title" binding:"required"`   // 公告标题
	Content     string     `json:"content" binding:"required"` // 公告内容（富文本 HTML）
	Summary     string     `json:"summary"`                    // 公告摘要
	CoverImage  string     `json:"cover_image"`                // 封面图片 URL
	IsPublished bool       `json:"is_published"`               // 是否发布
	IsPopup     bool       `json:"is_popup"`                   // 是否弹窗展示
	Priority    int32      `json:"priority"`                   // 优先级
	StartAt     *time.Time `json:"start_at"`                   // 开始展示时间
	EndAt       *time.Time `json:"end_at"`                     // 结束展示时间
	Author      string     `json:"author"`                     // 发布者
	TargetType  string     `json:"target_type"`                // 目标用户类型
	ExtraData   string     `json:"extra_data"`                 // 扩展数据
}

// BulletinUpdate 更新公告请求参数
type BulletinUpdate struct {
	ID          string     `json:"id" binding:"required"` // 公告 ID
	Title       string     `json:"title"`                 // 公告标题
	Content     string     `json:"content"`               // 公告内容
	Summary     string     `json:"summary"`               // 公告摘要
	CoverImage  string     `json:"cover_image"`           // 封面图片 URL
	IsPublished *bool      `json:"is_published"`          // 是否发布
	IsPopup     *bool      `json:"is_popup"`              // 是否弹窗展示
	Priority    *int32     `json:"priority"`              // 优先级
	StartAt     *time.Time `json:"start_at"`              // 开始展示时间
	EndAt       *time.Time `json:"end_at"`                // 结束展示时间
	Author      string     `json:"author"`                // 发布者
	TargetType  string     `json:"target_type"`           // 目标用户类型
	ExtraData   string     `json:"extra_data"`            // 扩展数据
}

// BulletinRepository 公告仓储接口
type BulletinRepository interface {
	// Create 创建公告
	Create(data *BulletinCreate) (*Bulletin, error)

	// Update 更新公告
	Update(data *BulletinUpdate) (*Bulletin, error)

	// Delete 删除公告（软删除）
	Delete(id string) error

	// GetByID 根据 ID 获取公告详情
	GetByID(id string) (*Bulletin, error)

	// List 查询公告列表
	List(filter BulletinFilter) ([]*Bulletin, int64, error)

	// ListPublished 查询已发布的公告列表（前台使用）
	ListPublished(filter BulletinFilter) ([]*Bulletin, int64, error)

	// IncrementViewCount 增加浏览次数
	IncrementViewCount(id string) error

	// GetPopupBulletin 获取当前需要弹窗展示的公告
	GetPopupBulletin() (*Bulletin, error)
}

// bulletinRepository 公告仓储实现
type bulletinRepository struct {
	db *gorm.DB
}

// NewBulletinRepository 创建公告仓储实例
func NewBulletinRepository(db *gorm.DB) BulletinRepository {
	return &bulletinRepository{db: db}
}

// Create 创建公告
func (r *bulletinRepository) Create(data *BulletinCreate) (*Bulletin, error) {
	bulletin := &Bulletin{
		Title:       data.Title,
		Content:     data.Content,
		Summary:     data.Summary,
		CoverImage:  data.CoverImage,
		IsPublished: data.IsPublished,
		IsPopup:     data.IsPopup,
		Priority:    data.Priority,
		StartAt:     data.StartAt,
		EndAt:       data.EndAt,
		Author:      data.Author,
		TargetType:  data.TargetType,
		ExtraData:   data.ExtraData,
	}

	// 如果是发布状态，设置发布时间
	if data.IsPublished {
		now := time.Now()
		bulletin.PublishedAt = &now
	}

	err := r.db.Create(bulletin).Error
	if err != nil {
		return nil, err
	}

	return bulletin, nil
}

// Update 更新公告
func (r *bulletinRepository) Update(data *BulletinUpdate) (*Bulletin, error) {
	var bulletin Bulletin
	// 使用 Take 替代 First：主键查询结果唯一，无需额外排序
	err := r.db.Where("id = ?", data.ID).Take(&bulletin).Error
	if err != nil {
		return nil, err
	}

	// 更新字段
	if data.Title != "" {
		bulletin.Title = data.Title
	}
	if data.Content != "" {
		bulletin.Content = data.Content
	}
	if data.Summary != "" {
		bulletin.Summary = data.Summary
	}
	if data.CoverImage != "" {
		bulletin.CoverImage = data.CoverImage
	}
	if data.IsPublished != nil {
		// 如果从未发布变为发布，设置发布时间
		if !bulletin.IsPublished && *data.IsPublished {
			now := time.Now()
			bulletin.PublishedAt = &now
		}
		bulletin.IsPublished = *data.IsPublished
	}
	if data.IsPopup != nil {
		bulletin.IsPopup = *data.IsPopup
	}
	if data.Priority != nil {
		bulletin.Priority = *data.Priority
	}
	if data.StartAt != nil {
		bulletin.StartAt = data.StartAt
	}
	if data.EndAt != nil {
		bulletin.EndAt = data.EndAt
	}
	if data.Author != "" {
		bulletin.Author = data.Author
	}
	if data.TargetType != "" {
		bulletin.TargetType = data.TargetType
	}
	if data.ExtraData != "" {
		bulletin.ExtraData = data.ExtraData
	}

	err = r.db.Save(&bulletin).Error
	if err != nil {
		return nil, err
	}

	return &bulletin, nil
}

// Delete 删除公告（软删除）
func (r *bulletinRepository) Delete(id string) error {
	return r.db.Delete(&Bulletin{}, "id = ?", id).Error
}

// GetByID 根据 ID 获取公告详情
func (r *bulletinRepository) GetByID(id string) (*Bulletin, error) {
	var bulletin Bulletin
	err := r.db.Where("id = ?", id).Take(&bulletin).Error
	if err != nil {
		return nil, err
	}
	return &bulletin, nil
}

// List 查询公告列表（支持多种筛选条件）
func (r *bulletinRepository) List(filter BulletinFilter) ([]*Bulletin, int64, error) {
	var bulletins []*Bulletin
	var total int64

	query := r.db.Model(&Bulletin{})

	// 按 ID 筛选
	if filter.ID != "" {
		id, err := uuid.Parse(filter.ID)
		if err == nil {
			query = query.Where("id = ?", id)
		}
	}
	// 按标题模糊搜索
	if filter.Title != "" {
		query = query.Where("title LIKE ?", "%"+filter.Title+"%")
	}

	// 按发布状态过滤
	if filter.IsPublished != nil {
		query = query.Where("is_published = ?", *filter.IsPublished)
	}

	// 按弹窗状态过滤
	if filter.IsPopup != nil {
		query = query.Where("is_popup = ?", *filter.IsPopup)
	}

	// 按目标类型过滤
	if filter.TargetType != "" {
		query = query.Where("target_type = ? OR target_type = 'all'", filter.TargetType)
	}

	// 按开始展示时间过滤
	if filter.StartAt != nil {
		query = query.Where("(start_at IS NULL OR start_at <= ?)", *filter.StartAt)
	}

	// 按结束展示时间过滤
	if filter.EndAt != nil {
		query = query.Where("(end_at IS NULL OR end_at >= ?)", *filter.EndAt)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (filter.Page - 1) * filter.PageSize
	err := query.Order("priority DESC, updated_at DESC").
		Offset(int(offset)).
		Limit(int(filter.PageSize)).
		Find(&bulletins).Error

	if err != nil {
		return nil, 0, err
	}

	return bulletins, total, nil
}

// ListPublished 查询已发布的公告列表（前台使用，自动过滤有效期）
func (r *bulletinRepository) ListPublished(filter BulletinFilter) ([]*Bulletin, int64, error) {
	var bulletins []*Bulletin
	var total int64

	now := time.Now()
	query := r.db.Model(&Bulletin{}).
		Where("is_published = ?", true)

	// 按 ID 筛选
	if filter.ID != "" {
		id, err := uuid.Parse(filter.ID)
		if err == nil {
			query = query.Where("id = ?", id)
		}
	}
	if filter.IsPopup != nil {
		query = query.Where("is_popup = ?", *filter.IsPopup)
	}
	if filter.Title != "" {
		query = query.Where("title LIKE ?", "%"+filter.Title+"%")
	}

	// 只查询在有效期内的公告
	if filter.StartAt != nil {
		query = query.Where("(start_at IS NULL OR start_at <= ?)", *filter.StartAt)
	} else {
		query = query.Where("(start_at IS NULL OR start_at <= ?)", now)
	}

	if filter.EndAt != nil {
		query = query.Where("(end_at IS NULL OR end_at >= ?)", *filter.EndAt)
	} else {
		query = query.Where("(end_at IS NULL OR end_at >= ?)", now)
	}

	// 按目标类型过滤
	if filter.TargetType != "" {
		query = query.Where("(target_type = ? OR target_type = 'all')", filter.TargetType)
	}

	// 按弹窗状态过滤
	if filter.IsPopup != nil {
		query = query.Where("is_popup = ?", *filter.IsPopup)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (filter.Page - 1) * filter.PageSize
	err := query.Order("priority DESC, updated_at DESC").
		Offset(int(offset)).
		Limit(int(filter.PageSize)).
		Find(&bulletins).Error

	if err != nil {
		return nil, 0, err
	}

	return bulletins, total, nil
}

// IncrementViewCount 增加浏览次数
func (r *bulletinRepository) IncrementViewCount(id string) error {
	return r.db.Exec("UPDATE bulletin SET view_count = view_count + 1 WHERE id = ?", id).Error
}

// GetPopupBulletin 获取当前需要弹窗展示的最新公告
// 返回条件：已发布 + 是弹窗 + 在有效期内（start_at <= now <= end_at）
// 排序规则：优先级降序 -> 创建时间降序（获取优先级最高且最新的公告）
func (r *bulletinRepository) GetPopupBulletin() (*Bulletin, error) {
	var bulletin Bulletin
	now := time.Now()

	err := r.db.Where("is_published = ? AND is_popup = ?", true, true).
		Where("(start_at IS NULL OR start_at <= ?)", now).
		Where("(end_at IS NULL OR end_at >= ?)", now).
		Order("priority DESC, updated_at DESC").
		First(&bulletin).Error

	if err != nil {
		return nil, err
	}

	return &bulletin, nil
}
