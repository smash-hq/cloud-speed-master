package model

import (
	"csm-common/enums"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PlanRepo 套餐数据访问层
type PlanRepo struct {
	db *gorm.DB
}

// NewPlanRepo 创建套餐 Repository
func NewPlanRepo(db *gorm.DB) *PlanRepo {
	return &PlanRepo{db: db}
}

// ListActivePlans 查询所有上架的套餐
func (r *PlanRepo) ListActivePlans() ([]*Plan, error) {
	var plans []*Plan
	err := r.db.Where("status = 1").Order("price ASC").Find(&plans).Error
	return plans, err
}

// ListAllPlans 查询所有套餐（含下架）
func (r *PlanRepo) ListAllPlans() ([]*Plan, error) {
	var plans []*Plan
	err := r.db.Order("price ASC").Find(&plans).Error
	return plans, err
}

// GetPlanByID 根据 ID 查询套餐
func (r *PlanRepo) GetPlanByID(id uuid.UUID) (*Plan, error) {
	var plan Plan
	err := r.db.Where("id = ?", id).First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// TotalPrice 计算套餐总价 = 单价 × 计费周期数
// 例如：年付套餐(billing_cycle=12)价格为950分，用户订购12个月 = 950 * (12/12) = 950分
//
//	月付套餐(billing_cycle=1)价格为100分，用户订购12个月 = 100 * (12/1) = 1200分
func (p *Plan) TotalPrice(months int32) int64 {
	if p.BillingCycle <= 0 {
		return p.Price * int64(months)
	}
	// 计算需要多少个计费周期
	cycles := int64(months) / int64(p.BillingCycle)
	// 如果不能整除，向上取整（不足一个周期的按一个周期计算）
	if int64(months)%int64(p.BillingCycle) > 0 {
		cycles++
	}
	return p.Price * cycles
}

// GetUserPlan 查询用户当前生效的套餐
func (r *PlanRepo) GetUserPlan(userID uuid.UUID) (*UserPlan, error) {
	var userPlan UserPlan
	today := TruncateToDate(time.Now())
	err := r.db.Where("user_id = ? AND status = 1 AND expire_at >= ?", userID, today).First(&userPlan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &userPlan, nil
}

// ListExpiringPlans 查询即将到期需要扣费的套餐（对日扣费）
// 返回 expire_at 在指定日期范围内的用户套餐
func (r *PlanRepo) ListExpiringPlans(start, end time.Time) ([]*UserPlan, error) {
	var plans []*UserPlan
	err := r.db.Where("status = 1 AND expire_at >= ? AND expire_at <= ?", TruncateToDate(start), TruncateToDate(end)).Find(&plans).Error
	return plans, err
}

// Subscribe 为用户开通套餐，根据月数自动计算到期日期
func (r *PlanRepo) Subscribe(userID, planID uuid.UUID, months int32) (*UserPlan, error) {
	now := TruncateToDate(time.Now())
	expireAt := now.AddDate(0, int(months), 0)

	userPlan := &UserPlan{
		UserID:     userID,
		PlanID:     planID,
		StartedAt:  now,
		ExpireAt:   expireAt,
		Status:     1,
		SourceType: int32(enums.PlanSourceTypePurchased),
	}
	err := r.db.Create(userPlan).Error
	if err != nil {
		return nil, err
	}
	return userPlan, nil
}

// RenewPlan 续费套餐（在现有到期时间基础上延长月数）
func (r *PlanRepo) RenewPlan(userID uuid.UUID, months int32) error {
	up, err := r.GetUserPlan(userID)
	if err != nil {
		return err
	}
	newExpireAt := up.ExpireAt.AddDate(0, int(months), 0)
	return r.db.Model(&UserPlan{}).
		Where("user_id = ? AND status = 1", userID).
		Update("expire_at", TruncateToDate(newExpireAt)).Error
}

// ExpirePlan 标记套餐过期
func (r *PlanRepo) ExpirePlan(userID uuid.UUID) error {
	return r.db.Model(&UserPlan{}).
		Where("user_id = ? AND status = 1", userID).
		Update("status", 0).Error
}

// CancelPlan 取消套餐（软删除）
func (r *PlanRepo) CancelPlan(userID uuid.UUID) error {
	return r.db.Where("user_id = ? AND status = 1", userID).Delete(&UserPlan{}).Error
}

// HasActivePlan 检查用户是否有生效中的套餐
func (r *PlanRepo) HasActivePlan(userID uuid.UUID) (bool, error) {
	var count int64
	today := TruncateToDate(time.Now())
	err := r.db.Model(&UserPlan{}).
		Where("user_id = ? AND status = 1 AND expire_at >= ?", userID, today).
		Count(&count).Error
	return count > 0, err
}

// HasActiveTrialPlan 检查用户是否有生效中的试用套餐
func (r *PlanRepo) HasActiveTrialPlan(userID uuid.UUID) (bool, error) {
	var count int64
	today := TruncateToDate(time.Now())
	err := r.db.Model(&UserPlan{}).
		Where("user_id = ? AND status = 1 AND expire_at >= ? AND source_type = ?", userID, today, int32(enums.PlanSourceTypeTrial)).
		Count(&count).Error
	return count > 0, err
}

// HasActivePurchasedPlan 检查用户是否有生效中的购买套餐
func (r *PlanRepo) HasActivePurchasedPlan(userID uuid.UUID) (bool, error) {
	var count int64
	today := TruncateToDate(time.Now())
	err := r.db.Model(&UserPlan{}).
		Where("user_id = ? AND status = 1 AND expire_at >= ? AND source_type = ?", userID, today, int32(enums.PlanSourceTypePurchased)).
		Count(&count).Error
	return count > 0, err
}

// TruncateToDate 截断到日期（去掉时分秒）
func TruncateToDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// CreatePlan 创建套餐
func (r *PlanRepo) CreatePlan(plan *Plan) error {
	return r.db.Create(plan).Error
}

// UpdatePlan 更新套餐（Name/Description/Details/Price）
func (r *PlanRepo) UpdatePlan(id uuid.UUID, updates map[string]interface{}) error {
	return r.db.Model(&Plan{}).Where("id = ?", id).Updates(updates).Error
}

// ToggleStatus 切换套餐上下架状态
func (r *PlanRepo) ToggleStatus(id uuid.UUID, status int32) error {
	return r.db.Model(&Plan{}).Where("id = ?", id).Update("status", status).Error
}

// ListAllUserPlans 查询所有用户开通的套餐（支持按用户ID列表过滤和分页）
func (r *PlanRepo) ListAllUserPlans(userIDs []uuid.UUID, page, pageSize int32) ([]*UserPlan, int64, error) {
	var plans []*UserPlan
	var total int64

	query := r.db.Model(&UserPlan{})
	if len(userIDs) > 0 {
		query = query.Where("user_id IN ?", userIDs)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	if pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(int(offset)).Limit(int(pageSize))
	}

	err := query.Order("created_at DESC").Find(&plans).Error
	return plans, total, err
}

// GetTotalPaidForPlans 查询用户在各套餐上的已付费用（按 plan_id 分组）
func (r *PlanRepo) GetTotalPaidForPlans(userID uuid.UUID, planIDs []uuid.UUID) (map[uuid.UUID]int64, error) {
	if len(planIDs) == 0 {
		return make(map[uuid.UUID]int64), nil
	}

	type result struct {
		PlanID string `gorm:"column:plan_id"`
		Total  int64  `gorm:"column:total"`
	}
	var results []result
	err := r.db.Raw(`
		SELECT up.plan_id, COALESCE(SUM(ABS(t.amount)), 0) as total
		FROM "transaction" t
		JOIN user_plan up ON up.user_id = t.user_id
			AND up.started_at <= t.created_at
			AND up.expire_at > t.created_at
		WHERE t.user_id = ?
			AND t.business_type IN ('plan_subscribe', 'plan_renew')
			AND t.status = 1
			AND up.plan_id IN ?
		GROUP BY up.plan_id
	`, userID, planIDs).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	totalMap := make(map[uuid.UUID]int64)
	for _, r := range results {
		if planID, err := uuid.Parse(r.PlanID); err == nil {
			totalMap[planID] = r.Total
		}
	}
	return totalMap, nil
}

// TrialSubscribe 管理员给用户开通试用套餐（不扣费）
func (r *PlanRepo) TrialSubscribe(userID, planID uuid.UUID, startedAt, expireAt time.Time) (*UserPlan, error) {
	userPlan := &UserPlan{
		UserID:     userID,
		PlanID:     planID,
		StartedAt:  TruncateToDate(startedAt),
		ExpireAt:   TruncateToDate(expireAt),
		Status:     1,
		SourceType: int32(enums.PlanSourceTypeTrial),
	}
	err := r.db.Create(userPlan).Error
	if err != nil {
		return nil, err
	}
	return userPlan, nil
}
