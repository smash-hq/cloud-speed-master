package model

import (
	"context"
	"csm-common/enums"
	"errors"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 并发安全的随机数生成器
var (
	randMu  sync.Mutex
	randSrc = rand.NewSource(time.Now().UnixNano())
)

// getRandomIndex 返回一个安全的随机索引
func getRandomIndex(n int) int {
	randMu.Lock()
	defer randMu.Unlock()
	return rand.New(randSrc).Intn(n)
}

// CustomerServiceRepo 客服数据访问层
type CustomerServiceRepo struct {
	db *gorm.DB
}

// NewCustomerServiceRepo 创建客服数据访问实例
func NewCustomerServiceRepo(db *gorm.DB) *CustomerServiceRepo {
	return &CustomerServiceRepo{
		db: db,
	}
}

// Create 创建客服记录
func (r *CustomerServiceRepo) Create(ctx context.Context, cs *CustomerService) error {
	if cs.ID == uuid.Nil {
		cs.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(cs).Error
}

// GetByID 根据 ID 获取客服
func (r *CustomerServiceRepo) GetByID(ctx context.Context, id uuid.UUID) (*CustomerService, error) {
	var cs CustomerService
	// 使用 Take 替代 First：主键查询结果唯一，无需额外排序
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&cs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer service not found")
		}
		return nil, err
	}
	return &cs, nil
}

// Update 更新客服信息
func (r *CustomerServiceRepo) Update(ctx context.Context, cs *CustomerService) error {
	cs.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(cs).Error
}

// UpdateStatus 更新客服状态
func (r *CustomerServiceRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status enums.CustomerServiceStatus) error {
	return r.db.WithContext(ctx).Model(&CustomerService{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// Delete 删除客服记录
func (r *CustomerServiceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&CustomerService{}, "id = ?", id).Error
}

// List 查询客服列表（支持分页和筛选）
func (r *CustomerServiceRepo) List(ctx context.Context, csType enums.TelegramType, status enums.CustomerServiceStatus, name string, page, pageSize int32) ([]*CustomerService, int64, error) {
	query := r.db.WithContext(ctx).Model(&CustomerService{})

	// 类型筛选
	if csType != "" {
		query = query.Where("type = ?", csType)
	}

	// 状态筛选
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 名称模糊搜索
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	var result []*CustomerService
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&result).Error
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

// GetRandomAvailableCustomer 随机获取一个可用的客户机器人
func (r *CustomerServiceRepo) GetRandomAvailableCustomer(ctx context.Context) (*CustomerService, error) {
	// 查询所有可用的客户机器人
	var available []*CustomerService
	err := r.db.WithContext(ctx).
		Where("type = ? AND status = ?", enums.TelegramCustomerType, enums.CustomerServiceStatusAvailable).
		Find(&available).Error
	if err != nil {
		return nil, err
	}

	if len(available) == 0 {
		return nil, errors.New("no available customer service")
	}

	// 随机选择一个
	return available[getRandomIndex(len(available))], nil
}

// GetRandomAvailableSystemBot 随机获取一个可用的系统机器人
func (r *CustomerServiceRepo) GetRandomAvailableSystemBot(ctx context.Context) (*CustomerService, error) {
	// 查询所有可用的系统机器人
	var available []*CustomerService
	err := r.db.WithContext(ctx).
		Where("type = ? AND status = ?", enums.TelegramSystemType, enums.CustomerServiceStatusAvailable).
		Find(&available).Error
	if err != nil {
		return nil, err
	}

	if len(available) == 0 {
		return nil, errors.New("no available system bot")
	}

	// 随机选择一个
	return available[getRandomIndex(len(available))], nil
}

// GetSystemBot 获取系统机器人
func (r *CustomerServiceRepo) GetSystemBot(ctx context.Context, botId string) (*CustomerService, error) {
	var cs CustomerService
	err := r.db.WithContext(ctx).
		Where("type = ? AND id = ?", enums.TelegramSystemType, botId).
		Take(&cs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 不存在时返回 nil，不返回错误
		}
		return nil, err
	}
	return &cs, nil
}

// GetByTelegramURL 根据 Telegram URL 获取客服（用于检查重复）
func (r *CustomerServiceRepo) GetByTelegramURL(ctx context.Context, telegramURL string) (*CustomerService, error) {
	if telegramURL == "" {
		return nil, nil // 空 URL 不检查
	}
	var cs CustomerService
	// 使用 Take 替代 First：telegram_url 有唯一索引，查询结果唯一，无需额外排序
	err := r.db.WithContext(ctx).Where("telegram_url = ?", telegramURL).Take(&cs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cs, nil
}

// GetByTypeAndTelegramURL 根据类型和 Telegram URL 获取客服
func (r *CustomerServiceRepo) GetByTypeAndTelegramURL(ctx context.Context, csType enums.TelegramType, telegramURL string) (*CustomerService, error) {
	if telegramURL == "" {
		return nil, nil
	}
	var cs CustomerService
	err := r.db.WithContext(ctx).
		Where("type = ? AND telegram_url = ?", csType, telegramURL).
		Take(&cs).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cs, nil
}
