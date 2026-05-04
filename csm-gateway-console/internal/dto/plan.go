package dto

// ========== 套餐相关 DTO ==========

type PlanInfo struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Details      string `json:"details"`
	Price        string `json:"price"`
	BillingCycle int32  `json:"billingCycle"`
	Status       int32  `json:"status"`
}

type UserPlanInfo struct {
	ID         string `json:"id"`
	PlanID     string `json:"planId"`
	PlanName   string `json:"planName"`
	StartedAt  string `json:"startedAt"`
	ExpireAt   string `json:"expireAt"`
	Status     int32  `json:"status"`
	SourceType int32  `json:"sourceType"`
}

type SubscribePlanRequest struct {
	PlanID string `json:"planId"`
	Months int32  `json:"months"`
}

type RenewPlanRequest struct {
	Months int32 `json:"months"`
}

type CreatePlanRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Details      string `json:"details"`
	Price        string `json:"price"`
	BillingCycle int32  `json:"billingCycle"`
	Status       int32  `json:"status"`
}

type UpdatePlanRequest struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Details      string `json:"details"`
	Price        string `json:"price"`
	BillingCycle int64  `json:"billingCycle"`
}

type TogglePlanStatusRequest struct {
	ID     string `json:"id"`
	Status int32  `json:"status"`
}

type AdminUserPlanInfo struct {
	ID         string `json:"id"`
	UserID     string `json:"userId"`
	UserName   string `json:"userName"`
	PlanID     string `json:"planId"`
	PlanName   string `json:"planName"`
	StartedAt  string `json:"startedAt"`
	ExpireAt   string `json:"expireAt"`
	Status     int32  `json:"status"`
	CreatedAt  string `json:"createdAt"`
	Price      string `json:"price"`
	TotalPaid  string `json:"totalPaid"`
	SourceType int32  `json:"sourceType"`
}

type TrialPlanRequest struct {
	UserID    string `json:"userId"`
	PlanID    string `json:"planId"`
	StartedAt string `json:"startedAt"`
	ExpireAt  string `json:"expireAt"`
}

type CancelPlanRequest struct {
	UserID string `json:"userId" binding:"required"`
}

type AdminListUserPlansRequest struct {
	UserId   string `form:"userId"`
	Username string `form:"username"` // 用户名模糊匹配
	Page     int32  `form:"page"`
	PageSize int32  `form:"pageSize"`
}
