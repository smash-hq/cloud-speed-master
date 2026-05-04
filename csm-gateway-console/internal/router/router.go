package router

import (
	"github.com/cloud-speed/csm-gateway-console/internal/handler"
	"github.com/cloud-speed/csm-gateway-console/internal/middleware"
	"github.com/gin-gonic/gin"
)

const adminRouteGroup = "/admin"

// Router 路由注册器
type Router struct {
	ossHandler               *handler.OSSHandler
	userHandler              *handler.UserHandler
	roleHandler              *handler.RoleHandler
	userRoleHandler          *handler.UserRoleHandler
	userGroupHandler         *handler.UserGroupHandler
	userGroupRelationHandler *handler.UserGroupRelationHandler
	userPolicyHandler        *handler.PolicyHandler
	rolePolicyHandler        *handler.RolePolicyHandler
	logHandler               *handler.LogHandler
	notifyHandler            *handler.NotifyHandler
	billingHandler           *handler.BillingHandler
	resourceHandler          *handler.ResourceHandler
	accountHandler           *handler.AccountHandler
	userResourceHandler      *handler.UserResourceHandler
	userSysSettingHandler    *handler.UserSysSettingHandler
	wsHandler                *handler.WSHandler
}

// NewRouter 创建路由注册器
func NewRouter() *Router {
	return &Router{
		ossHandler:               handler.NewMinioHandler(),
		userHandler:              handler.NewUserHandler(),
		roleHandler:              handler.NewRoleHandler(),
		userRoleHandler:          handler.NewUserRoleHandler(),
		userGroupHandler:         handler.NewUserGroupHandler(),
		userGroupRelationHandler: handler.NewUserGroupRelationHandler(),
		userPolicyHandler:        handler.NewPolicyHandler(),
		rolePolicyHandler:        handler.NewRolePolicyHandler(),
		logHandler:               handler.NewLogHandler(),
		notifyHandler:            handler.NewNotifyHandler(),
		billingHandler:           handler.NewBillingHandler(),
		resourceHandler:          handler.NewResourceHandler(),
		accountHandler:           handler.NewAccountHandler(),
		userResourceHandler:      handler.NewUserResourceHandler(),
		userSysSettingHandler:    handler.NewUserSysSettingHandler(),
		wsHandler:                handler.NewWSHandler(),
	}
}

// Register 注册所有路由
func (r *Router) Register(engine *gin.Engine, path string) {
	r.registerAPIRoutes(engine, path)
	r.registerAdminRoutes(engine, path)
	r.registerWSRoutes(engine, path)
}

// ==================== 用户端路由 ====================

func (r *Router) registerAPIRoutes(engine *gin.Engine, path string) {
	api := engine.Group(path)
	api.Use(middleware.Auth(), middleware.Maintenance())

	r.registerOSSRoutes(api.Group("/oss"))
	r.registerUserRoutes(api.Group("/user"))
	r.registerNotifyRoutes(api.Group("/notify"))
	r.registerBillingRoutes(api.Group("/billing"))
	r.registerResourceRoutes(api.Group("/resource"))
	r.registerUserResourceRoutes(api.Group("/user-resources"))
}

func (r *Router) registerOSSRoutes(group *gin.RouterGroup) {
	group.POST("/bucket", r.ossHandler.CreateBucket)
	group.POST("/upload", r.ossHandler.Upload)
	group.GET("/download", r.ossHandler.Download)
	group.DELETE("/delete", r.ossHandler.DeleteFile)
}

func (r *Router) registerUserRoutes(group *gin.RouterGroup) {
	group.POST("/logout", r.userHandler.Logout)
	group.GET("/info", r.userHandler.GetUserInfo)
	group.PUT("/change-password", r.userHandler.ChangePassword)
	group.GET("/logins", r.logHandler.ListCurrentUserLoginLogs)
	group.GET("/operations", r.logHandler.ListCurrentUserOperationLogs)
}

func (r *Router) registerNotifyRoutes(group *gin.RouterGroup) {
	group.GET("/bulletin/published", r.notifyHandler.ListPublishedBulletins)
	group.GET("/bulletin/popup", r.notifyHandler.GetPopupBulletin)
	group.GET("/bulletin", r.notifyHandler.GetBulletin)
	group.GET("/customer-service/random", r.notifyHandler.GetRandomAvailableCustomerService)

	internal := group.Group("/internal")
	internal.GET("/my/list", r.notifyHandler.ListInternalMessages)
	internal.GET("/my/detail", r.notifyHandler.GetInternalMessageByUserMessage)
	internal.POST("/my/mark-read", r.notifyHandler.UserMarkAsRead)
	internal.GET("/my/stats", r.notifyHandler.GetUserMessageStats)
}

func (r *Router) registerBillingRoutes(group *gin.RouterGroup) {
	group.GET("/balance", r.billingHandler.GetBalance)
	group.GET("/balance/detail", r.billingHandler.GetBalanceDetail)

	group.POST("/order", r.billingHandler.CreateOrder)
	group.GET("/order", r.billingHandler.GetOrder)
	group.GET("/orders", r.billingHandler.ListOrders)
	group.POST("/order/pay", r.billingHandler.PayOrder)
	group.POST("/order/cancel", r.billingHandler.CancelOrder)
	group.POST("/order/refund", r.billingHandler.RefundOrder)

	group.POST("/deduction", r.billingHandler.CreateDeduction)
	group.GET("/deductions", r.billingHandler.ListDeductions)
	group.GET("/transactions", r.billingHandler.ListTransactions)

	// 提现路由
	group.POST("/withdrawal", r.billingHandler.CreateWithdrawal)
	group.GET("/withdrawals", r.billingHandler.ListWithdrawals)

	// 套餐管理路由
	group.GET("/plans", r.billingHandler.ListPlans)
	group.GET("/user-plan", r.billingHandler.GetUserPlan)
	group.POST("/plan/subscribe", r.billingHandler.SubscribePlan)
	group.POST("/plan/renew", r.billingHandler.RenewPlan)
}

func (r *Router) registerResourceRoutes(group *gin.RouterGroup) {
	group.GET("/categories/list", r.resourceHandler.ListResourceCategories)

	vendor := group.Group("/account/vendors")
	vendor.POST("", r.accountHandler.CreateCloudVendorAccount)
	vendor.GET("", r.accountHandler.ListCloudVendorAccounts)
	vendor.GET("/:id", r.accountHandler.GetCloudVendorAccount)
	vendor.PUT("/:id", r.accountHandler.UpdateCloudVendorAccount)
	vendor.POST("/:id/verify", r.accountHandler.VerifyCloudVendorAccount)
	vendor.DELETE("/:id", r.accountHandler.DeleteCloudVendorAccount)

	apply := group.Group("/account/applies")
	apply.POST("", r.accountHandler.ApplyCloudVendorAccount)
	apply.GET("", r.accountHandler.ListCloudVendorApplies)
	group.POST("/operation", r.resourceHandler.Operation)
}

func (r *Router) registerUserResourceRoutes(group *gin.RouterGroup) {
	group.GET("", r.userResourceHandler.ListUserResources)
	group.POST("/activate", r.userResourceHandler.ActivateUserResource)
	group.POST("/deactivate", r.userResourceHandler.DeactivateUserResource)
	group.POST("/batch-activate", r.userResourceHandler.BatchActivateUserResources)
	group.GET("/stats", r.userResourceHandler.GetUserResourceStats)
	group.GET("/status", r.userResourceHandler.CheckUserResourceStatus)
}

// ==================== 管理员路由 ====================

func (r *Router) registerAdminRoutes(engine *gin.Engine, path string) {
	admin := engine.Group(path + adminRouteGroup)
	admin.Use(middleware.Auth(), middleware.AdminRequired())

	admin.GET("/logins", r.logHandler.AdminListLoginLogs)
	admin.GET("/operations", r.logHandler.AdminListOperationLogs)
	r.registerAdminNotifyRoutes(admin.Group("/notify"))
	r.registerAdminBillingRoutes(admin.Group("/billing"))
	r.registerAdminResourceRoutes(admin.Group("/resource"))
	r.registerAdminUserRoutes(admin.Group("/user"))
}

func (r *Router) registerAdminSysSettingRoutes(group *gin.RouterGroup) {
	group.POST("", r.userSysSettingHandler.UpdateSysSetting)
}

func (r *Router) registerAdminNotifyRoutes(group *gin.RouterGroup) {
	group.POST("/internal/send", r.notifyHandler.BatchSendInternalMessage)
	group.GET("/internal/list", r.notifyHandler.ListAllInternalMessages)
	group.GET("/internal/:messageId", r.notifyHandler.GetInternalMessage)
	group.GET("/internal/receivers", r.notifyHandler.GetMessageReceivers)

	group.POST("/customer-bot", r.notifyHandler.CreateCustomerService)
	group.PUT("/customer-bot", r.notifyHandler.UpdateCustomerService)
	group.GET("/customer-bot/list", r.notifyHandler.ListCustomerServices)
	group.POST("/customer-bot/system-message", r.notifyHandler.SendBotMessage)
	group.PUT("/customer-bot/status", r.notifyHandler.UpdateCustomerServiceStatus)
	group.DELETE("/customer-bot", r.notifyHandler.DeleteCustomerService)

	group.POST("/customer-service", r.notifyHandler.CreateCustomerService)
	group.PUT("/customer-service", r.notifyHandler.UpdateCustomerService)
	group.DELETE("/customer-service", r.notifyHandler.DeleteCustomerService)
	group.GET("/customer-service", r.notifyHandler.GetCustomerService)
	group.GET("/customer-service/list", r.notifyHandler.ListCustomerServices)
	group.PUT("/customer-service/status", r.notifyHandler.UpdateCustomerServiceStatus)
	group.GET("/customer-service/random", r.notifyHandler.GetRandomAvailableCustomerService)
	group.POST("/customer-service/system-message", r.notifyHandler.SendServiceMessage)

	group.POST("/bulletin", r.notifyHandler.CreateBulletin)
	group.PUT("/bulletin", r.notifyHandler.UpdateBulletin)
	group.DELETE("/bulletin", r.notifyHandler.DeleteBulletin)
	group.GET("/bulletin", r.notifyHandler.GetBulletin)
	group.GET("/bulletin/list", r.notifyHandler.ListBulletins)

	group.POST("/sms", r.notifyHandler.SendSms)

	group.POST("/email-send", r.notifyHandler.SendEmail)

	group.POST("/email-config", r.notifyHandler.CreateEmailConfig)
	group.PUT("/email-config", r.notifyHandler.UpdateEmailConfig)
	group.DELETE("/email-config", r.notifyHandler.DeleteEmailConfig)
	group.GET("/email-config", r.notifyHandler.GetEmailConfig)
	group.GET("/email-config/list", r.notifyHandler.ListEmailConfigs)
	group.PUT("/email-config/status", r.notifyHandler.UpdateEmailConfigStatus)

	group.GET("/email-record", r.notifyHandler.GetEmailSendRecord)
	group.GET("/email-record/list", r.notifyHandler.ListEmailSendRecords)

	group.POST("/template", r.notifyHandler.CreateTemplate)
	group.PUT("/template", r.notifyHandler.UpdateTemplate)
	group.DELETE("/template", r.notifyHandler.DeleteTemplate)
	group.GET("/template", r.notifyHandler.GetTemplate)
	group.GET("/template/list", r.notifyHandler.ListTemplates)
	group.PUT("/template/status", r.notifyHandler.SetTemplateStatus)
	group.PUT("/template/toggle", r.notifyHandler.ToggleTemplateStatus)
	group.GET("/template/by-type-channel", r.notifyHandler.GetTemplateByTypeAndChannel)
	group.POST("/template/render", r.notifyHandler.RenderTemplate)
}

func (r *Router) registerAdminBillingRoutes(group *gin.RouterGroup) {
	group.GET("/users/:userId/balance", r.billingHandler.AdminGetUserBalance)
	group.GET("/balances", r.billingHandler.AdminListBalance)
	group.POST("/balance/add", r.billingHandler.AdminAddBalance)
	group.POST("/balance/deduct", r.billingHandler.AdminDeductBalance)
	group.POST("/credit-config", r.billingHandler.AdminUpdateCreditConfig)
	group.GET("/transactions", r.billingHandler.AdminListTransactions)
	group.GET("/revenue/year-over-year", r.billingHandler.GetPlatformRevenueYearOverYear)
	group.GET("/revenue/period-over-period", r.billingHandler.GetPlatformRevenuePeriodOverPeriod)
	group.GET("/revenue/trend", r.billingHandler.GetPlatformRevenueTrend)

	// 退款管理路由
	group.POST("/order/refund/confirm", r.billingHandler.ConfirmRefund)
	group.POST("/order/refund/reject", r.billingHandler.RejectRefund)
	group.GET("/refund/records", r.billingHandler.ListRefundRecords)

	// 信用额度预警路由
	group.POST("/credit-warning/check-and-notify", r.billingHandler.ManualCheckCreditWarning)

	// 提现管理路由
	group.GET("/withdrawals", r.billingHandler.AdminListWithdrawals)
	group.POST("/withdrawal/process", r.billingHandler.AdminProcessWithdrawal)

	// 套餐管理路由
	group.GET("/plans", r.billingHandler.AdminListPlans)
	group.POST("/plan", r.billingHandler.AdminCreatePlan)
	group.PUT("/plan", r.billingHandler.AdminUpdatePlan)
	group.PUT("/plan/status", r.billingHandler.AdminTogglePlanStatus)
	group.GET("/user-plans", r.billingHandler.AdminListUserPlans)
	group.POST("/plan/trial", r.billingHandler.AdminTrialPlan)
	group.POST("/plan/cancel", r.billingHandler.AdminCancelPlan)
}

func (r *Router) registerAdminResourceRoutes(group *gin.RouterGroup) {
	r.registerAdminAccountRoutes(group.Group("/account"))
	r.registerAdminCategoryRoutes(group.Group("/categories"))
	r.registerAdminDefinitionRoutes(group.Group("/definitions"))
}

func (r *Router) registerAdminAccountRoutes(account *gin.RouterGroup) {
	vendor := account.Group("/vendors")
	vendor.GET("", r.accountHandler.ListCloudVendorAccounts)
	vendor.GET("/:id", r.accountHandler.GetCloudVendorAccount)
	vendor.POST("", r.accountHandler.CreateCloudVendorAccount)
	vendor.PUT("/:id", r.accountHandler.UpdateCloudVendorAccount)
	vendor.DELETE("/:id", r.accountHandler.DeleteCloudVendorAccount)
	vendor.POST("/:id/verify", r.accountHandler.VerifyCloudVendorAccount)

	apply := account.Group("/applies")
	apply.GET("", r.accountHandler.ListCloudVendorApplies)
	apply.POST("/:id/audit", r.accountHandler.AuditCloudVendorApply)

	account.POST("/credentials", r.accountHandler.InputCloudVendorCredentials)
	account.GET("/vendors/statistics", r.accountHandler.GetAccountStatistics)
	account.GET("/vendor-account/stats", r.accountHandler.GetVendorAccountStats)
}

func (r *Router) registerAdminCategoryRoutes(group *gin.RouterGroup) {
	group.GET("/list", r.resourceHandler.ListResourceCategories)
	group.POST("", r.resourceHandler.CreateResourceCategory)
	group.PUT("", r.resourceHandler.UpdateResourceCategory)
	group.DELETE("", r.resourceHandler.DeleteResourceCategory)
}

func (r *Router) registerAdminDefinitionRoutes(group *gin.RouterGroup) {
	group.POST("", r.resourceHandler.CreateResourceDefinition)
	group.PUT("", r.resourceHandler.UpdateResourceDefinition)
	group.DELETE("", r.resourceHandler.DeleteResourceDefinition)
}

func (r *Router) registerAdminUserRoutes(group *gin.RouterGroup) {
	group.POST("", r.userHandler.AdminCreateUser)
	group.GET("/list", r.userHandler.ListUsers)
	group.GET("/:id", r.userHandler.GetUserById)
	group.PUT("/:id", r.userHandler.UpdateUser)
	group.DELETE("/:id", r.userHandler.DeleteUser)
	group.POST("/admin-change-password", r.userHandler.AdminChangePassword)
	group.POST("/admin-generate-ticket", r.userHandler.AdminGenerateTicket)
	group.GET("/account/stats", r.userHandler.GetUserStats)

	r.registerAdminRoleRoutes(group.Group("/role"))
	r.registerAdminUserRoleRoutes(group.Group("/user-role"))
	r.registerAdminUserGroupRoutes(group.Group("/group"))
	r.registerAdminUserGroupRelationRoutes(group.Group("/group-relation"))
	r.registerAdminPolicyRoutes(group.Group("/policy"))
	r.registerAdminRolePolicyRoutes(group.Group("/role-policy"))
	r.registerAdminSysSettingRoutes(group.Group("/sys-setting"))
}

func (r *Router) registerAdminRoleRoutes(role *gin.RouterGroup) {
	role.POST("", r.roleHandler.CreateRole)
	role.GET("", r.roleHandler.ListRoles)
	role.GET("/:id", r.roleHandler.GetRole)
	role.PUT("/:id", r.roleHandler.UpdateRole)
	role.DELETE("/:id", r.roleHandler.DeleteRole)
}

func (r *Router) registerAdminUserRoleRoutes(ur *gin.RouterGroup) {
	ur.POST("", r.userRoleHandler.AddUserRole)
	ur.GET("", r.userRoleHandler.GetUserRoles)
	ur.PUT("", r.userRoleHandler.UpdateUserRole)
	ur.DELETE("/:id", r.userRoleHandler.RemoveUserRole)
}

func (r *Router) registerAdminUserGroupRoutes(ug *gin.RouterGroup) {
	ug.POST("", r.userGroupHandler.CreateUserGroup)
	ug.GET("", r.userGroupHandler.ListUserGroups)
	ug.GET("/:id", r.userGroupHandler.GetUserGroup)
	ug.DELETE("/:id", r.userGroupHandler.DeleteUserGroup)
}

func (r *Router) registerAdminUserGroupRelationRoutes(ugr *gin.RouterGroup) {
	ugr.POST("", r.userGroupRelationHandler.AddUserGroupRelation)
	ugr.DELETE("/:userId", r.userGroupRelationHandler.RemoveUserGroupRelation)
}

func (r *Router) registerAdminPolicyRoutes(policy *gin.RouterGroup) {
	policy.POST("", r.userPolicyHandler.CreatePolicy)
	policy.GET("", r.userPolicyHandler.ListPolicies)
	policy.GET("/:id", r.userPolicyHandler.GetPolicy)
	policy.PUT("/:id", r.userPolicyHandler.UpdatePolicy)
	policy.DELETE("/:id", r.userPolicyHandler.DeletePolicy)
}

func (r *Router) registerAdminRolePolicyRoutes(rp *gin.RouterGroup) {
	rp.POST("", r.rolePolicyHandler.AddRolePolicy)
	rp.GET("", r.rolePolicyHandler.GetRolePolicyListByRoleId)
	rp.PUT("/:id", r.rolePolicyHandler.UpdateRolePolicy)
	rp.DELETE("/:id", r.rolePolicyHandler.RemoveRolePolicy)
}

// ==================== WebSocket 路由 ====================

func (r *Router) registerWSRoutes(engine *gin.Engine, path string) {
	ws := engine.Group(path + "/ws")
	ws.Use(middleware.AuthQuery())
	ws.GET("/connect", r.wsHandler.Connect)
}
