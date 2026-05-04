package service

import (
	"context"
	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"
	"fmt"
	"time"

	"github.com/cloud-speed/csm-service-billing/internal/dto"
	"github.com/cloud-speed/csm-service-billing/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type planServiceImpl struct {
	planRepo *model.PlanRepo
}

// NewPlanService 创建套餐服务实例
func NewPlanService() PlanService {
	return &planServiceImpl{
		planRepo: model.NewPlanRepo(global.CSMDB),
	}
}

// ListPlans 查询所有上架的套餐
func (s *planServiceImpl) ListPlans(ctx context.Context) ([]*dto.PlanInfo, error) {
	plans, err := s.planRepo.ListActivePlans()
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result := make([]*dto.PlanInfo, 0, len(plans))
	for _, p := range plans {
		result = append(result, &dto.PlanInfo{
			ID:           p.ID,
			Name:         p.Name,
			Description:  p.Description,
			Details:      p.Details,
			Price:        p.Price,
			BillingCycle: p.BillingCycle,
			Status:       p.Status,
		})
	}
	return result, nil
}

// GetPlan 根据 ID 获取套餐详情
func (s *planServiceImpl) GetPlan(ctx context.Context, planID uuid.UUID) (*dto.PlanInfo, error) {
	if planID == uuid.Nil {
		return nil, errorx.ErrInvalidParam
	}

	plan, err := s.planRepo.GetPlanByID(planID)
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	return &dto.PlanInfo{
		ID:           plan.ID,
		Name:         plan.Name,
		Description:  plan.Description,
		Details:      plan.Details,
		Price:        plan.Price,
		BillingCycle: plan.BillingCycle,
		Status:       plan.Status,
	}, nil
}

// SubscribePlan 用户开通套餐
// 首次开通必须用余额全额支付，余额不足则失败
func (s *planServiceImpl) SubscribePlan(ctx context.Context, req *dto.SubscribePlanRequest) (*model.UserPlan, *model.UserBalance, *model.UserOrder, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("user_id", userID.String()),
		zap.String("plan_id", req.PlanID.String()),
		zap.Int32("months", req.Months),
	)

	if req.PlanID == uuid.Nil {
		return nil, nil, nil, errorx.New(errorx.CodeInvalidParam, "plan_id is invalid")
	}

	// 检查用户是否已有生效中的购买套餐，如果有则不允许开通
	hasPurchasedPlan, err := s.planRepo.HasActivePurchasedPlan(userID)
	if err != nil {
		return nil, nil, nil, errorx.DatabaseError(err)
	}
	if hasPurchasedPlan {
		return nil, nil, nil, errorx.HavePlan()
	}

	// 查询套餐信息
	plan, err := s.planRepo.GetPlanByID(req.PlanID)
	if err != nil {
		return nil, nil, nil, errorx.NotFound("Plan", req.PlanID.String())
	}
	if plan.Status != 1 {
		return nil, nil, nil, errorx.InvalidParam("plan is not active")
	}
	if req.Months <= 0 {
		req.Months = plan.BillingCycle
	}

	// 验证月数必须是计费周期的整数倍
	if plan.BillingCycle > 0 && req.Months%plan.BillingCycle != 0 {
		return nil, nil, nil, errorx.InvalidParam(
			"months must be a multiple of billing cycle (%d months)", plan.BillingCycle)
	}

	totalPrice := plan.TotalPrice(req.Months)

	var userPlan *model.UserPlan
	var balance *model.UserBalance
	var order *model.UserOrder

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 如果用户有生效中的试用套餐，先取消（软删除）
		hasTrialPlan, err := s.planRepo.HasActiveTrialPlan(userID)
		if err != nil {
			return errorx.DatabaseError(err)
		}
		if hasTrialPlan {
			logger.Info("Canceling existing trial plan before subscribing")
			if err := s.planRepo.CancelPlan(userID); err != nil {
				return errorx.DatabaseError(err)
			}
		}

		// 查询用户余额
		balanceObj, err := getOrCreateBalance(tx, userID)
		if err != nil {
			return err
		}

		// 首次开通必须余额充足（不含信用额度）
		if balanceObj.Balance < totalPrice {
			return errorx.InsufficientBalance(totalPrice, balanceObj.Balance)
		}

		// 扣费：仅从余额扣除
		deductResult, err := deductFunds(tx, userID, totalPrice)
		if err != nil {
			return err
		}
		// 验证确实是从余额扣除的（信用额度没被动用）
		if deductResult.CreditDeducted > 0 {
			return errorx.InsufficientBalance(totalPrice, balanceObj.Balance)
		}
		balance = deductResult.Balance

		// 创建订单（状态直接为 paid）
		orderNo := uuid.New().String()
		nowUnix := time.Now().Unix()
		order = &model.UserOrder{
			UserID:      userID,
			OrderNo:     orderNo,
			Amount:      totalPrice,
			Status:      enums.OrderStatusPaid,
			Description: fmt.Sprintf("套餐订阅: %s (%d个月)", plan.Name, req.Months),
			OrderType:   enums.OrderTypeSubscription,
			ProductType: "plan",
			ProductID:   plan.ID.String(),
			PaidAt:      &nowUnix,
		}
		if err := tx.Create(order).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 开通套餐
		userPlan, err = s.planRepo.Subscribe(userID, req.PlanID, req.Months)
		if err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水，关联订单号
		transaction := &model.Transaction{
			UserID:        userID,
			Amount:        -totalPrice,
			Type:          enums.TransactionTypeDeduction,
			BusinessType:  enums.TransactionBusinessTypePlanSubscribe,
			Description:   plan.Name,
			BalanceBefore: balanceObj.Balance,
			BalanceAfter:  balance.Balance,
			OrderNo:       orderNo,
			Status:        1,
		}
		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Subscribe plan failed", zap.Error(err))
		return nil, nil, nil, err
	}

	logger.Info("Plan subscribed successfully",
		zap.String("plan_id", req.PlanID.String()),
		zap.Int64("price", totalPrice))

	return userPlan, balance, order, nil
}

// RenewPlan 用户续费套餐
// 续费可以使用信用额度（余额不足时扣信用）
func (s *planServiceImpl) RenewPlan(ctx context.Context, req *dto.RenewPlanRequest) (*model.UserPlan, *model.UserBalance, *model.UserOrder, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("user_id", userID.String()),
		zap.Int32("months", req.Months),
	)

	if req.Months <= 0 {
		return nil, nil, nil, errorx.New(errorx.CodeInvalidParam, "续订月数必须大于0")
	}

	// 查询用户当前套餐
	userPlan, err := s.planRepo.GetUserPlan(userID)
	if err != nil {
		return nil, nil, nil, errorx.InvalidParam("no active plan to renew")
	}

	// 查询套餐价格
	plan, err := s.planRepo.GetPlanByID(userPlan.PlanID)
	if err != nil {
		return nil, nil, nil, errorx.DatabaseError(err)
	}

	// 验证月数必须是计费周期的整数倍
	if plan.BillingCycle > 0 && req.Months%plan.BillingCycle != 0 {
		return nil, nil, nil, errorx.InvalidParam(
			"months must be a multiple of billing cycle (%d months)", plan.BillingCycle)
	}

	totalPrice := plan.TotalPrice(req.Months)

	var balance *model.UserBalance
	var order *model.UserOrder

	err = global.CSMDB.Transaction(func(tx *gorm.DB) error {
		// 查询用户余额
		balanceObj, err := getOrCreateBalance(tx, userID)
		if err != nil {
			return err
		}

		// 续费允许使用信用额度
		deductResult, err := deductFunds(tx, userID, totalPrice)
		if err != nil {
			return err
		}
		balance = deductResult.Balance

		// 创建订单（状态直接为 paid）
		orderNo := uuid.New().String()
		nowUnix := time.Now().Unix()
		order = &model.UserOrder{
			UserID:      userID,
			OrderNo:     orderNo,
			Amount:      totalPrice,
			Status:      enums.OrderStatusPaid,
			Description: fmt.Sprintf("套餐续费: %s (%d个月)", plan.Name, req.Months),
			OrderType:   enums.OrderTypeSubscription,
			ProductType: "plan",
			ProductID:   plan.ID.String(),
			PaidAt:      &nowUnix,
		}
		if err := tx.Create(order).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		// 续费延长到期时间
		if err := s.planRepo.RenewPlan(userID, req.Months); err != nil {
			return errorx.DatabaseError(err)
		}

		// 创建交易流水，关联订单号
		transaction := &model.Transaction{
			UserID:        userID,
			Amount:        -totalPrice,
			Type:          enums.TransactionTypeDeduction,
			BusinessType:  enums.TransactionBusinessTypePlanRenew,
			Description:   plan.Name,
			BalanceBefore: balanceObj.Balance,
			BalanceAfter:  balance.Balance,
			OrderNo:       orderNo,
			Status:        1,
		}
		if err := tx.Create(transaction).Error; err != nil {
			return errorx.DatabaseError(err)
		}

		return nil
	})

	if err != nil {
		logger.Error("Renew plan failed", zap.Error(err))
		return nil, nil, nil, err
	}

	logger.Info("Plan renewed successfully",
		zap.Int64("price", totalPrice))

	// 重新查询更新后的套餐信息
	userPlan, _ = s.planRepo.GetUserPlan(userID)
	return userPlan, balance, order, nil
}

// GetUserPlan 查询用户当前生效的套餐
func (s *planServiceImpl) GetUserPlan(ctx context.Context) (*dto.UserPlanInfo, error) {
	userID, err := getUserIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	userPlan, err := s.planRepo.GetUserPlan(userID)
	if err != nil {
		return nil, errorx.NoPlan()
	}
	if userPlan == nil {
		log.GetLogger().Warn("User has no active plan")
		return &dto.UserPlanInfo{}, nil
	}

	plan, err := s.planRepo.GetPlanByID(userPlan.PlanID)
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	return &dto.UserPlanInfo{
		ID:         userPlan.ID.String(),
		PlanID:     userPlan.PlanID.String(),
		PlanName:   plan.Name,
		StartedAt:  userPlan.StartedAt,
		ExpireAt:   userPlan.ExpireAt,
		Status:     userPlan.Status,
		SourceType: userPlan.SourceType,
	}, nil
}

// ========== 管理员操作 ==========

// AdminListPlans 管理员查询所有套餐（含下架）
func (s *planServiceImpl) AdminListPlans(ctx context.Context) ([]*dto.PlanInfo, error) {
	plans, err := s.planRepo.ListAllPlans()
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}

	result := make([]*dto.PlanInfo, 0, len(plans))
	for _, p := range plans {
		result = append(result, &dto.PlanInfo{
			ID:           p.ID,
			Name:         p.Name,
			Description:  p.Description,
			Details:      p.Details,
			Price:        p.Price,
			BillingCycle: p.BillingCycle,
			Status:       p.Status,
		})
	}
	return result, nil
}

// AdminCreatePlan 管理员创建套餐
func (s *planServiceImpl) AdminCreatePlan(ctx context.Context, req *dto.CreatePlanRequest) (*dto.PlanInfo, error) {
	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("name", req.Name),
		zap.Int64("price", req.Price),
	)

	if req.Name == "" || req.Price <= 0 || req.BillingCycle <= 0 {
		return nil, errorx.ErrInvalidParam
	}
	if req.Status != 0 && req.Status != 1 {
		req.Status = 1
	}

	plan := &model.Plan{
		Name:         req.Name,
		Description:  req.Description,
		Details:      req.Details,
		Price:        req.Price,
		BillingCycle: req.BillingCycle,
		Status:       req.Status,
	}

	if err := s.planRepo.CreatePlan(plan); err != nil {
		logger.Error("Create plan failed", zap.Error(err))
		return nil, errorx.DatabaseError(err)
	}

	logger.Info("Plan created", zap.String("plan_id", plan.ID.String()))

	return &dto.PlanInfo{
		ID:           plan.ID,
		Name:         plan.Name,
		Description:  plan.Description,
		Details:      plan.Details,
		Price:        plan.Price,
		BillingCycle: plan.BillingCycle,
		Status:       plan.Status,
	}, nil
}

// AdminUpdatePlan 管理员更新套餐
func (s *planServiceImpl) AdminUpdatePlan(ctx context.Context, req *dto.UpdatePlanRequest) (*dto.PlanInfo, error) {
	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("plan_id", req.ID.String()),
	)

	if req.ID == uuid.Nil {
		return nil, errorx.ErrInvalidParam
	}

	_, err := s.planRepo.GetPlanByID(req.ID)
	if err != nil {
		return nil, errorx.NotFound("Plan", req.ID.String())
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	// Details 允许传空字符串覆盖
	updates["details"] = req.Details
	if req.Price > 0 {
		updates["price"] = req.Price
	}
	if req.BillingCycle > 0 {
		updates["billing_cycle"] = req.BillingCycle
	}

	if len(updates) == 0 {
		return nil, errorx.InvalidParam("no fields to update")
	}

	if err := s.planRepo.UpdatePlan(req.ID, updates); err != nil {
		logger.Error("Update plan failed", zap.Error(err))
		return nil, errorx.DatabaseError(err)
	}

	updated, _ := s.planRepo.GetPlanByID(req.ID)
	logger.Info("Plan updated")

	return &dto.PlanInfo{
		ID:           updated.ID,
		Name:         updated.Name,
		Description:  updated.Description,
		Details:      updated.Details,
		Price:        updated.Price,
		BillingCycle: updated.BillingCycle,
		Status:       updated.Status,
	}, nil
}

// AdminTogglePlanStatus 管理员切换套餐上架/下架
func (s *planServiceImpl) AdminTogglePlanStatus(ctx context.Context, req *dto.TogglePlanStatusRequest) error {
	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("plan_id", req.ID.String()),
		zap.Int32("status", req.Status),
	)

	if req.ID == uuid.Nil || (req.Status != 0 && req.Status != 1) {
		return errorx.ErrInvalidParam
	}

	_, err := s.planRepo.GetPlanByID(req.ID)
	if err != nil {
		return errorx.NotFound("Plan", req.ID.String())
	}

	if err := s.planRepo.ToggleStatus(req.ID, req.Status); err != nil {
		logger.Error("Toggle plan status failed", zap.Error(err))
		return errorx.DatabaseError(err)
	}

	logger.Info("Plan status toggled")
	return nil
}

// AdminListUserPlans 管理员查询所有用户开通的套餐（支持分页和用户ID列表过滤）
func (s *planServiceImpl) AdminListUserPlans(ctx context.Context, userIDs []uuid.UUID, page, pageSize int32) ([]*dto.AdminUserPlanInfo, int64, error) {
	userPlans, total, err := s.planRepo.ListAllUserPlans(userIDs, page, pageSize)
	if err != nil {
		return nil, 0, errorx.DatabaseError(err)
	}

	if len(userPlans) == 0 {
		return []*dto.AdminUserPlanInfo{}, total, nil
	}

	// 批量获取 Plan 价格
	planMap := make(map[uuid.UUID]*model.Plan)
	planIDs := make([]uuid.UUID, 0, len(userPlans))
	for _, up := range userPlans {
		if _, exists := planMap[up.PlanID]; !exists {
			planIDs = append(planIDs, up.PlanID)
		}
	}
	for _, planID := range planIDs {
		plan, err := s.planRepo.GetPlanByID(planID)
		if err == nil {
			planMap[planID] = plan
		}
	}

	// 批量查询用户已付费用
	totalPaidMap := make(map[string]map[uuid.UUID]int64) // map[userID]map[planID]totalPaid
	// 为每个用户查询已付费用
	for _, up := range userPlans {
		if _, exists := totalPaidMap[up.UserID.String()]; exists {
			continue // 已经查询过该用户
		}
		paidMap, err := s.planRepo.GetTotalPaidForPlans(up.UserID, planIDs)
		if err == nil {
			totalPaidMap[up.UserID.String()] = paidMap
		}
	}

	result := make([]*dto.AdminUserPlanInfo, 0, len(userPlans))
	for _, up := range userPlans {
		plan := planMap[up.PlanID]
		planName := ""
		price := int64(0)
		if plan != nil {
			planName = plan.Name
			price = plan.Price
		}

		userPaidMap := totalPaidMap[up.UserID.String()]
		result = append(result, &dto.AdminUserPlanInfo{
			ID:         up.ID,
			UserID:     up.UserID,
			PlanID:     up.PlanID,
			PlanName:   planName,
			StartedAt:  up.StartedAt,
			ExpireAt:   up.ExpireAt,
			Status:     up.Status,
			CreatedAt:  up.CreatedAt,
			Price:      price,
			TotalPaid:  userPaidMap[up.PlanID],
			SourceType: up.SourceType,
		})
	}
	return result, total, nil
}

// AdminTrialPlan 管理员给用户开通试用套餐（不扣费）
func (s *planServiceImpl) AdminTrialPlan(ctx context.Context, req *dto.TrialPlanRequest) (*model.UserPlan, error) {
	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("user_id", req.UserID.String()),
		zap.String("plan_id", req.PlanID.String()),
	)

	if req.UserID == uuid.Nil || req.PlanID == uuid.Nil {
		logger.Error("Invalid param")
		return nil, errorx.ErrInvalidParam
	}

	// 检查用户是否已有生效中的套餐
	hasPlan, err := s.planRepo.HasActivePlan(req.UserID)
	if err != nil {
		return nil, errorx.DatabaseError(err)
	}
	if hasPlan {
		return nil, errorx.InvalidParam("user already has an active plan")
	}

	// 验证套餐存在且上架
	plan, err := s.planRepo.GetPlanByID(req.PlanID)
	if err != nil {
		return nil, errorx.NotFound("Plan", req.PlanID.String())
	}
	if plan.Status != 1 {
		return nil, errorx.InvalidParam("plan is not active")
	}

	// 计算试用时间：未传则默认当前时间开通套餐计费周期月数
	now := model.TruncateToDate(time.Now())
	startedAt := now
	expireAt := now.AddDate(0, int(plan.BillingCycle), 0)

	if req.StartedAt != nil {
		startedAt = model.TruncateToDate(*req.StartedAt)
	}
	if req.ExpireAt != nil {
		expireAt = model.TruncateToDate(*req.ExpireAt)
	}

	if expireAt.Before(startedAt) {
		return nil, errorx.InvalidParam("expire_at must be after started_at")
	}

	userPlan, err := s.planRepo.TrialSubscribe(req.UserID, req.PlanID, startedAt, expireAt)
	if err != nil {
		logger.Error("Trial subscribe failed", zap.Error(err))
		return nil, errorx.DatabaseError(err)
	}

	logger.Info("Trial plan created",
		zap.String("user_id", req.UserID.String()),
		zap.Time("started_at", userPlan.StartedAt),
		zap.Time("expire_at", userPlan.ExpireAt))

	return userPlan, nil
}

// AdminCancelPlan 管理员取消用户套餐（关闭试用或停用套餐）
func (s *planServiceImpl) AdminCancelPlan(ctx context.Context, userID uuid.UUID) error {
	logger := log.GetLogger().With(
		zap.String("request_id", csm_ctx.GetRequestID(ctx)),
		zap.String("user_id", userID.String()),
	)

	if userID == uuid.Nil {
		logger.Error("Invalid param")
		return errorx.ErrInvalidParamUserID
	}

	// 检查用户是否有生效中的套餐
	hasPlan, err := s.planRepo.HasActivePlan(userID)
	if err != nil {
		return errorx.DatabaseError(err)
	}
	if !hasPlan {
		return errorx.NotFound("active plan for user", userID.String())
	}

	// 取消套餐（软删除）
	if err := s.planRepo.CancelPlan(userID); err != nil {
		logger.Error("Cancel plan failed", zap.Error(err))
		return errorx.DatabaseError(err)
	}

	logger.Info("User plan cancelled", zap.String("user_id", userID.String()))
	return nil
}
