package handler

import (
	"csm-common/csm_ctx"
	"csm-common/errorx"
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// BillingHandler 计费相关 HTTP 处理器
type BillingHandler struct {
	*BaseHandler
	billingService *service.BillingService
}

// NewBillingHandler 创建计费处理器
func NewBillingHandler() *BillingHandler {
	return &BillingHandler{
		BaseHandler:    NewBaseHandler(),
		billingService: service.NewBillingService(),
	}
}

// requireUserID 从 context 获取用户 ID，未登录则返回错误并终止请求
func (h *BillingHandler) requireUserID(c *gin.Context) string {
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return ""
	}
	return userID
}

// GetBalance 查询余额
// @Summary 查询用户账户余额
// @Description 获取当前登录用户的账户余额信息，包括可用余额、冻结金额等
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "成功返回余额信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/balance [get]
func (h *BillingHandler) GetBalance(c *gin.Context) {
	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	balance, err := h.billingService.GetBalance(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, balance)
}

// GetBalanceDetail 查询余额详情
// @Summary 查询用户账户余额详情
// @Description 获取当前登录用户的账户余额详细信息，包括收支明细汇总
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "成功返回余额详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/balance/detail [get]
func (h *BillingHandler) GetBalanceDetail(c *gin.Context) {
	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	balanceDetailDTO, err := h.billingService.GetBalanceDetail(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, balanceDetailDTO)
}

// CreateOrder 创建订单
// @Summary 创建支付订单
// @Description 为指定产品和金额创建新的支付订单
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateOrderRequest true "创建订单请求"
// @Success 200 {object} response.Response "成功返回订单信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/order [post]
func (h *BillingHandler) CreateOrder(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	orderDTO, err := h.billingService.CreateOrder(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, orderDTO)
}

// GetOrder 查询订单
// @Summary 查询单个订单详情
// @Description 根据订单 ID 或订单号查询订单的详细信息
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderNo query string false "订单号"
// @Param order_id query string false "订单 ID (UUID)"
// @Success 200 {object} response.Response "成功返回订单详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/order [get]
func (h *BillingHandler) GetOrder(c *gin.Context) {
	orderNo := c.Query("orderNo")
	orderID := c.Query("orderId")

	if orderNo == "" && orderID == "" {
		response.FailWithError(c, errorx.InvalidParam("orderNo or orderId is required"))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	orderDTO, err := h.billingService.GetOrder(c.Request.Context(), userID, orderNo, orderID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, orderDTO)
}

// ListOrders 列出订单
// @Summary 查询订单列表
// @Description 分页查询当前用户的订单列表，支持按状态和时间范围筛选
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int32 false "页码 (默认 1)"
// @Param page_size query int32 false "每页数量 (默认 10)"
// @Param status query string false "订单状态 (pending/paid/cancelled/refunded)"
// @Param order_type query string false "订单类型 (recharge/product/refund)"
// @Param start_time query int64 false "开始时间戳 (秒)"
// @Param end_time query int64 false "结束时间戳 (秒)"
// @Success 200 {object} response.Response "成功返回订单列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/orders [get]
func (h *BillingHandler) ListOrders(c *gin.Context) {
	var req dto.ListOrdersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	orderDTOs, pagination, err := h.billingService.ListOrders(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, orderDTOs, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// PayOrder 支付订单
// @Summary 支付订单
// @Description 对创建的订单进行支付操作，支持余额支付和第三方支付
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.PayOrderRequest true "支付订单请求"
// @Success 200 {object} response.Response{data=dto.PayOrderResponse} "成功返回支付后的订单和余额"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/order/pay [post]
func (h *BillingHandler) PayOrder(c *gin.Context) {
	var req dto.PayOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	payOrderDTO, err := h.billingService.PayOrder(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "支付成功", payOrderDTO)
}

// CancelOrder 取消订单
// @Summary 取消订单
// @Description 取消待支付状态的订单
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderNo path string true "订单号"
// @Success 200 {object} response.Response "成功返回取消后的订单"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/order/cancel [post]
func (h *BillingHandler) CancelOrder(c *gin.Context) {
	var req dto.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	orderDTO, err := h.billingService.CancelOrder(c.Request.Context(), userID, req.OrderNo)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "订单已取消", orderDTO)
}

// RefundOrder 退款订单
// @Summary 订单退款
// @Description 对已支付订单进行退款操作，支持全额和部分退款
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.RefundOrderRequest true "退款订单请求"
// @Success 200 {object} response.Response{data=dto.RefundOrderResponse} "成功返回退款后的订单、退款记录和余额"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/order/refund [post]
func (h *BillingHandler) RefundOrder(c *gin.Context) {
	var req dto.RefundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	refundOrderDTO, err := h.billingService.RefundOrder(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "退款申请已提交", refundOrderDTO)
}

// ConfirmRefund 管理员确认退款
// @Summary 管理员确认退款
// @Description 管理员确认退款申请，执行真正的退款操作
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ConfirmRefundRequest true "确认退款请求"
// @Success 200 {object} response.Response{data=dto.RefundOrderResponse} "成功返回退款后的订单、退款记录和余额"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/order/refund/confirm [post]
func (h *BillingHandler) ConfirmRefund(c *gin.Context) {
	var req dto.ConfirmRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	refundOrderDTO, err := h.billingService.ConfirmRefund(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "退款成功", refundOrderDTO)
}

// RejectRefund 管理员拒绝退款
// @Summary 管理员拒绝退款
// @Description 管理员拒绝退款申请
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.RejectRefundRequest true "拒绝退款请求"
// @Success 200 {object} response.Response{data=dto.RefundRecord} "成功返回拒绝后的退款记录"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/order/refund/reject [post]
func (h *BillingHandler) RejectRefund(c *gin.Context) {
	var req dto.RejectRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	refundRecord, err := h.billingService.RejectRefund(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "退款申请已拒绝", refundRecord)
}

// ListRefundRecords 管理员查询退款记录列表
// @Summary 管理员查询退款记录列表
// @Description 查询退款记录列表，支持按用户、状态和时间筛选
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId query string false "用户 ID（可选）"
// @Param status query int32 false "退款状态（0-待处理，1-已处理，2-已拒绝）"
// @Param startTime query string false "开始时间 (yyyy-MM-dd)"
// @Param endTime query string false "结束时间 (yyyy-MM-dd)"
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Success 200 {object} response.Response{data=object}
// @Router /api/billing/admin/refund/records [get]
func (h *BillingHandler) ListRefundRecords(c *gin.Context) {
	var req dto.ListRefundRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	records, pagination, err := h.billingService.ListRefundRecords(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, records, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// CreateDeduction 创建扣款记录
// @Summary 创建扣款记录
// @Description 实时扣费，从用户账户余额中扣除指定金额
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateDeductionRequest true "创建扣款请求"
// @Success 200 {object} response.Response{data=dto.CreateDeductionResponse} "成功返回扣款记录和余额"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/deduction [post]
func (h *BillingHandler) CreateDeduction(c *gin.Context) {
	var req dto.CreateDeductionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	createDeductionDTO, err := h.billingService.CreateDeduction(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "扣款成功", createDeductionDTO)
}

// ListDeductions 查询扣款记录
// @Summary 查询扣款记录列表
// @Description 分页查询用户的扣款记录，支持按业务类型和状态筛选
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int32 false "页码 (默认 1)"
// @Param page_size query int32 false "每页数量 (默认 10)"
// @Param business_type query string false "业务类型 (compute/storage/network)"
// @Param status query int32 false "扣款状态 (0:处理中 1:成功 2:失败)"
// @Param start_time query int64 false "开始时间戳 (秒)"
// @Param end_time query int64 false "结束时间戳 (秒)"
// @Success 200 {object} response.Response "成功返回扣款记录列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/deductions [get]
func (h *BillingHandler) ListDeductions(c *gin.Context) {
	var req dto.ListDeductionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	deductionDTOs, pagination, err := h.billingService.ListDeductions(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, deductionDTOs, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// ListTransactions 查询交易流水
// @Summary 查询交易流水列表
// @Description 分页查询用户的交易流水记录，支持按类型和时间范围筛选
// @Tags 计费管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int32 false "页码 (默认 1)"
// @Param page_size query int32 false "每页数量 (默认 10)"
// @Param type query string false "交易类型 (recharge/deduction/refund/transfer)"
// @Param status query int32 false "交易状态 (0:处理中 1:成功 2:失败)"
// @Param start_time query int64 false "开始时间戳 (秒)"
// @Param end_time query int64 false "结束时间戳 (秒)"
// @Success 200 {object} response.Response "成功返回交易流水列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/transactions [get]
func (h *BillingHandler) ListTransactions(c *gin.Context) {
	var req dto.ListTransactionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid query: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	transactionDTOs, pagination, err := h.billingService.ListTransactions(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, transactionDTOs, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// ========== 管理员接口 ==========

// AdminGetUserBalance 管理员查看用户余额
// @Summary 管理员查看用户余额
// @Description 管理员查看指定用户的账户余额
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId path string true "用户 ID"
// @Success 200 {object} response.Response{data=dto.BalanceResponse}
// @Router /api/billing/admin/users/{userId}/balance [get]
func (h *BillingHandler) AdminGetUserBalance(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		response.FailWithError(c, errorx.InvalidParam("userId is required"))
		return
	}

	req := &dto.AdminGetUserBalanceRequest{
		UserID: userID,
	}

	balance, err := h.billingService.AdminGetUserBalance(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, balance)
}

// AdminListBalance 管理员查看所有用户余额列表
// @Summary 管理员查看所有用户余额列表
// @Description 分页查询所有用户的余额信息，支持批量查询多个用户
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userIds query []string false "用户ID列表（可选，支持批量查询）" collectionFormat(multi)
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Param insufficientBalance query bool false "筛选余额不足的用户（余额 <= 0）" default(false)
// @Success 200 {object} response.Response{data=dto.AdminListBalanceResponse}
// @Router /api/billing/admin/balances [get]
func (h *BillingHandler) AdminListBalance(c *gin.Context) {
	var req dto.AdminListBalanceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	balances, pagination, err := h.billingService.AdminListBalance(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	resp := &dto.AdminListBalanceResponse{
		Balances:   balances,
		Pagination: pagination,
	}
	response.Success(c, resp)
}

// AdminAddBalance 管理员加余额（系统充值）
// @Summary 管理员加余额（系统充值）
// @Description 为指定用户增加余额（系统充值）
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AdminAddBalanceRequest true "加余额请求"
// @Success 200 {object} response.Response{data=object}
// @Router /api/billing/admin/balance/add [post]
func (h *BillingHandler) AdminAddBalance(c *gin.Context) {
	var req dto.AdminAddBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	order, balance, err := h.billingService.AdminAddBalance(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, gin.H{
		"order":   order,
		"balance": balance,
	})
}

// AdminDeductBalance 管理员扣款（系统扣费）
// @Summary 管理员扣款（系统扣费）
// @Description 从指定用户扣减余额（系统扣费）
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AdminDeductBalanceRequest true "扣款请求"
// @Success 200 {object} response.Response{data=object}
// @Router /api/billing/admin/balance/deduct [post]
func (h *BillingHandler) AdminDeductBalance(c *gin.Context) {
	var req dto.AdminDeductBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	order, balance, err := h.billingService.AdminDeductBalance(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, gin.H{
		"order":   order,
		"balance": balance,
	})
}

// AdminUpdateCreditConfig 管理员调整用户信用额度和告警阈值
// @Summary 管理员调整用户信用额度和告警阈值
// @Description 为指定用户设置信用额度和警戒线阈值
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AdminUpdateCreditConfigRequest true "调整信用额度请求"
// @Success 200 {object} response.Response{data=dto.BalanceResponse}
// @Router /api/billing/admin/credit-config [post]
func (h *BillingHandler) AdminUpdateCreditConfig(c *gin.Context) {
	var req dto.AdminUpdateCreditConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	balance, err := h.billingService.AdminUpdateCreditConfig(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, balance)
}

// AdminListTransactions 管理员查看交易流水
// @Summary 管理员查看交易流水
// @Description 查询交易流水记录（支持按用户筛选）
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId query string false "用户 ID（可选，指定则只查询该用户）"
// @Param type query string false "交易类型"
// @Param status query int32 false "状态"
// @Param startTime query string false "开始时间 (yyyy-MM-dd)"
// @Param endTime query string false "结束时间 (yyyy-MM-dd)"
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Success 200 {object} response.Response{data=object}
// @Router /api/billing/admin/transactions [get]
func (h *BillingHandler) AdminListTransactions(c *gin.Context) {
	var req dto.AdminListTransactionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	transactions, pagination, err := h.billingService.AdminListTransactions(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, transactions, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// GetPlatformRevenueYearOverYear 获取平台收入同比
// @Summary 管理员获取平台收入同比
// @Description 基于充值记录统计平台收入同比，支持 week/month 周期切换
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "统计周期 (week/month)" default(month)
// @Success 200 {object} response.Response{data=dto.PlatformRevenueYearOverYearResponse}
// @Router /api/admin/billing/revenue/year-over-year [get]
func (h *BillingHandler) GetPlatformRevenueYearOverYear(c *gin.Context) {
	var req dto.GetPlatformRevenueYearOverYearRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Period == "" {
		req.Period = "month"
	}

	statistics, err := h.billingService.GetPlatformRevenueYearOverYear(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, statistics)
}

// GetPlatformRevenuePeriodOverPeriod 获取平台收入环比
// @Summary 管理员获取平台收入环比
// @Description 基于充值记录统计平台收入环比，支持 week/month 周期切换
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "统计周期 (week/month)" default(month)
// @Success 200 {object} response.Response{data=dto.PlatformRevenuePeriodOverPeriodResponse}
// @Router /api/admin/billing/revenue/period-over-period [get]
func (h *BillingHandler) GetPlatformRevenuePeriodOverPeriod(c *gin.Context) {
	var req dto.GetPlatformRevenuePeriodOverPeriodRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Period == "" {
		req.Period = "month"
	}

	statistics, err := h.billingService.GetPlatformRevenuePeriodOverPeriod(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, statistics)
}

// GetPlatformRevenueTrend 获取平台收入趋势
// @Summary 管理员获取平台收入折线图
// @Description 基于充值记录统计平台收入趋势，支持近一周或近一月折线图
// @Tags 计费管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param period query string false "统计周期 (week/month)" default(month)
// @Success 200 {object} response.Response{data=dto.PlatformRevenueTrendResponse}
// @Router /api/admin/billing/revenue/trend [get]
func (h *BillingHandler) GetPlatformRevenueTrend(c *gin.Context) {
	var req dto.GetPlatformRevenueTrendRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Period == "" {
		req.Period = "month"
	}

	statistics, err := h.billingService.GetPlatformRevenueTrend(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, statistics)
}

// CreateWithdrawal 用户发起提现申请
// @Summary 用户发起提现申请
// @Description 用户申请提现，扣除余额并等待管理员处理
// @Tags 计费管理 - 提现
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateWithdrawalRequest true "提现申请请求"
// @Success 200 {object} response.Response{data=dto.CreateWithdrawalResponse} "成功返回提现记录和余额"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/withdrawal [post]
func (h *BillingHandler) CreateWithdrawal(c *gin.Context) {
	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	var req dto.CreateWithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	result, err := h.billingService.CreateWithdrawal(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, result)
}

// ListWithdrawals 用户查询提现记录
// @Summary 用户查询提现记录
// @Description 查询当前用户的提现记录列表
// @Tags 计费管理 - 提现
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query int32 false "状态筛选"
// @Param startTime query string false "开始时间 (yyyy-MM-dd)"
// @Param endTime query string false "结束时间 (yyyy-MM-dd)"
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Success 200 {object} response.Response{data=object}
// @Router /api/billing/withdrawals [get]
func (h *BillingHandler) ListWithdrawals(c *gin.Context) {
	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	var req dto.ListWithdrawalsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	withdrawals, pagination, err := h.billingService.ListWithdrawals(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, withdrawals, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// AdminListWithdrawals 管理员查询提现记录
// @Summary 管理员查询提现记录
// @Description 查询所有用户的提现记录列表
// @Tags 计费管理 - 管理员 - 提现
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId query string false "用户 ID（可选）"
// @Param status query int32 false "状态筛选"
// @Param startTime query string false "开始时间 (yyyy-MM-dd)"
// @Param endTime query string false "结束时间 (yyyy-MM-dd)"
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Success 200 {object} response.Response{data=object}
// @Router /api/admin/billing/withdrawals [get]
func (h *BillingHandler) AdminListWithdrawals(c *gin.Context) {
	var req dto.AdminListWithdrawalsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	withdrawals, pagination, err := h.billingService.AdminListWithdrawals(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, withdrawals, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// AdminProcessWithdrawal 管理员处理提现申请
// @Summary 管理员处理提现申请
// @Description 管理员批准或拒绝用户的提现申请
// @Tags 计费管理 - 管理员 - 提现
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AdminProcessWithdrawalRequest true "处理提现请求"
// @Success 200 {object} response.Response{data=dto.AdminProcessWithdrawalResponse} "成功返回处理结果"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/billing/withdrawal/process [post]
func (h *BillingHandler) AdminProcessWithdrawal(c *gin.Context) {
	var req dto.AdminProcessWithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	result, err := h.billingService.AdminProcessWithdrawal(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, result)
}

// ========== 套餐管理接口 ==========

// ListPlans 查询套餐列表
// @Summary 查询可用套餐列表
// @Description 获取所有上架的套餐信息
// @Tags 套餐管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]dto.PlanInfo} "成功返回套餐列表"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/plans [get]
func (h *BillingHandler) ListPlans(c *gin.Context) {
	plans, err := h.billingService.ListPlans(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, plans)
}

// GetUserPlan 查询用户当前套餐
// @Summary 查询用户当前套餐
// @Description 获取当前用户正在生效的套餐信息
// @Tags 套餐管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=dto.UserPlanInfo} "成功返回用户套餐"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/user-plan [get]
func (h *BillingHandler) GetUserPlan(c *gin.Context) {
	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	plan, err := h.billingService.GetUserPlan(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, plan)
}

// SubscribePlan 订阅套餐
// @Summary 订阅套餐
// @Description 用户订阅指定套餐，首次订阅需保证余额充足
// @Tags 套餐管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.SubscribePlanRequest true "订阅套餐请求"
// @Success 200 {object} response.Response{data=dto.UserPlanInfo} "成功返回用户套餐"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/plan/subscribe [post]
func (h *BillingHandler) SubscribePlan(c *gin.Context) {
	var req dto.SubscribePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	plan, balance, order, err := h.billingService.SubscribePlan(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "订阅成功", gin.H{
		"plan":    plan,
		"balance": balance,
		"order":   order,
	})
}

// RenewPlan 续费套餐
// @Summary 续费套餐
// @Description 用户对当前套餐进行续费，可使用信用额度
// @Tags 套餐管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.RenewPlanRequest true "续费套餐请求"
// @Success 200 {object} response.Response{data=dto.UserPlanInfo} "成功返回用户套餐"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/plan/renew [post]
func (h *BillingHandler) RenewPlan(c *gin.Context) {
	var req dto.RenewPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	userID := h.requireUserID(c)
	if userID == "" {
		return
	}

	plan, balance, order, err := h.billingService.RenewPlan(c.Request.Context(), userID, &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "续费成功", gin.H{
		"plan":    plan,
		"balance": balance,
		"order":   order,
	})
}

// ========== 套餐管理 - 管理员接口 ==========

// AdminListPlans 管理员查询所有套餐
// @Summary 管理员查询所有套餐
// @Description 查询所有套餐（包括上架和下架）
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]dto.PlanInfo} "成功返回套餐列表"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plans [get]
func (h *BillingHandler) AdminListPlans(c *gin.Context) {
	plans, err := h.billingService.AdminListPlans(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, plans)
}

// AdminCreatePlan 管理员创建套餐
// @Summary 管理员创建套餐
// @Description 创建新的套餐
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePlanRequest true "创建套餐请求"
// @Success 200 {object} response.Response{data=dto.PlanInfo} "成功返回套餐信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plan [post]
func (h *BillingHandler) AdminCreatePlan(c *gin.Context) {
	var req dto.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	plan, err := h.billingService.AdminCreatePlan(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "创建成功", plan)
}

// AdminUpdatePlan 管理员更新套餐
// @Summary 管理员更新套餐
// @Description 更新套餐信息（名称、描述、详情、价格）
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdatePlanRequest true "更新套餐请求"
// @Success 200 {object} response.Response{data=dto.PlanInfo} "成功返回套餐信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plan [put]
func (h *BillingHandler) AdminUpdatePlan(c *gin.Context) {
	var req dto.UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	plan, err := h.billingService.AdminUpdatePlan(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新成功", plan)
}

// AdminTogglePlanStatus 管理员切换套餐状态
// @Summary 管理员切换套餐状态
// @Description 切换套餐上架/下架状态
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.TogglePlanStatusRequest true "切换状态请求"
// @Success 200 {object} response.Response{data=dto.PlanInfo} "成功返回套餐信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plan/status [put]
func (h *BillingHandler) AdminTogglePlanStatus(c *gin.Context) {
	var req dto.TogglePlanStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	err := h.billingService.AdminTogglePlanStatus(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "状态更新成功", nil)
}

// AdminListUserPlans 管理员查询所有用户套餐
// @Summary 管理员查询所有用户套餐
// @Description 查询所有用户的套餐开通情况，支持按用户ID筛选、用户名模糊匹配和分页
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId query string false "用户ID（可选，精确筛选）"
// @Param userName query string false "用户名（支持模糊匹配）"
// @Param page query int32 false "页码" default(1)
// @Param pageSize query int32 false "每页数量" default(10)
// @Success 200 {object} response.Response{data=[]dto.AdminUserPlanInfo} "成功返回用户套餐列表"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/user-plans [get]
func (h *BillingHandler) AdminListUserPlans(c *gin.Context) {
	var req dto.AdminListUserPlansRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	plans, pagination, err := h.billingService.AdminListUserPlans(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessPage(c, plans, pagination.Total, int64(req.Page), int64(req.PageSize))
}

// AdminTrialPlan 管理员开通试用
// @Summary 管理员开通试用套餐
// @Description 给指定用户开通试用套餐（不扣费），如未传时间则默认开通一个月
// @Tags 套餐管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.TrialPlanRequest true "开通试用请求"
// @Success 200 {object} response.Response{data=dto.AdminUserPlanInfo} "成功返回用户套餐"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plan/trial [post]
func (h *BillingHandler) AdminTrialPlan(c *gin.Context) {
	var req dto.TrialPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	plan, err := h.billingService.AdminTrialPlan(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "试用开通成功", plan)
}

// AdminCancelPlan 管理员取消用户套餐
// @Summary 取消用户套餐
// @Description 管理员取消指定用户的套餐（关闭试用或停用套餐）
// @Tags 计费管理-管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CancelPlanRequest true "取消套餐请求"
// @Success 200 {object} response.Response "成功取消套餐"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/billing/admin/plan/cancel [post]
func (h *BillingHandler) AdminCancelPlan(c *gin.Context) {
	var req dto.CancelPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, errorx.InvalidParam("invalid request: %v", err))
		return
	}

	if err := h.billingService.AdminCancelPlan(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "套餐已取消", nil)
}

// ManualCheckCreditWarning 一键检查并发送信用额度不足站内信（分页发送）
// @Summary 一键检查并发送站内信
// @Description 管理员手动触发，检查所有信用额度不足的用户并分页批量发送站内信
// @Tags 计费管理-管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=dto.ManualCreditWarningResponse} "成功返回检查和通知结果"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/admin/billing/credit-warning/check-and-notify [post]
func (h *BillingHandler) ManualCheckCreditWarning(c *gin.Context) {
	result, err := h.billingService.ManualCheckAndNotifyCreditWarning(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.Success(c, result)
}
