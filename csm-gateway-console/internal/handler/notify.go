package handler

import (
	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/response"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	"github.com/gin-gonic/gin"
)

// NotifyHandler 通知相关 HTTP 处理器
type NotifyHandler struct {
	*BaseHandler
	notifyService *service.NotifyService
}

// NewNotifyHandler 创建通知处理器
func NewNotifyHandler() *NotifyHandler {
	return &NotifyHandler{
		BaseHandler:   NewBaseHandler(),
		notifyService: service.NewNotifyService(),
	}
}

// SendSms 发送短信
// @Summary 发送短信通知
// @Description 向指定手机号发送短信，支持验证码、通知等类型
// @Tags 通知管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id body int64 true "用户 ID"
// @Param phone body string true "手机号码"
// @Param type body string true "短信类型 (VERIFY_CODE/NOTICE)"
// @Param code body string false "验证码内容"
// @Param content body string false "短信内容"
// @Success 200 {object} response.Response "成功返回消息 ID"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/sms [post]
func (h *NotifyHandler) SendSms(c *gin.Context) {
	var req dto.SendSmsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	messageID, err := h.notifyService.SendSms(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "短信发送成功", gin.H{
		"messageId": messageID,
	})
}

// SendEmail 发送邮件
// @Summary 发送邮件通知
// @Description 基于模板发送邮件，支持变量替换
// @Tags 通知管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId body int64 true "用户 ID"
// @Param email body string true "邮箱地址"
// @Param templateType body string true "模板类型 (如 register_code, package_expire 等)"
// @Param lang body string false "语言 (默认 zh-CN)"
// @Param variables body object true "模板变量 (键值对，用于替换占位符)"
// @Success 200 {object} response.Response "成功返回消息 ID"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/email [post]
func (h *NotifyHandler) SendEmail(c *gin.Context) {
	var req dto.SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	messageID, err := h.notifyService.SendEmail(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "邮件发送中, 请稍后...", gin.H{
		"messageId": messageID,
	})
}

// BatchSendInternalMessage 批量发送站内信（只有 system 角色）
// @Summary 批量发送站内消息
// @Description 批量向指定用户群体发送站内信，支持按用户列表、分组、云厂商、云账号等方式筛选接收者
// @Tags 站内信管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param target_type body string true "目标类型 (user/group/vendor/cloud_account/all/user_role)"
// @Param user_ids body []string false "指定用户 ID 列表（target_type=user 时使用）"
// @Param group_id body string false "分组 ID（target_type=group 时使用）"
// @Param vendor_id body string false "云厂商 ID（target_type=vendor 时使用）"
// @Param cloud_account_id body string false "云账号 ID（target_type=cloud_account 时使用）"
// @Param title body string true "消息标题"
// @Param content body string true "消息内容"
// @Param notify_type body string true "通知类型 (traffic_alert/package_alert/system_notify/promotion/billing/security_alert/order_notify)"
// @Param sender_id body string false "发送者 ID（可选）"
// @Param sender_role body string true "发送者角色（system）"
// @Param extra_data body object false "扩展数据（可选）"
// @Param user_role body string false "用户角色（target_type=user_role 时使用）"
// @Success 200 {object} response.Response "成功返回发送结果"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/internal/send [post]
func (h *NotifyHandler) BatchSendInternalMessage(c *gin.Context) {
	var req dto.BatchSendInternalMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	senderID := csm_ctx.GetUserID(c.Request.Context())
	if req.NotifyType == "" {
		response.FailWithBadRequest(c, "请求参数错误：缺少通知类型")
		return
	}
	if req.ReceiveType == "" {
		response.FailWithBadRequest(c, "请求参数错误：缺少目标类型")
		return
	}
	req.SenderID = senderID
	resp, err := h.notifyService.BatchSendInternalMessage(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	response.SuccessWithMessage(c, "批量站内信发送成功", gin.H{
		"totalSent": resp.TotalSent,
		"messageId": resp.MessageId,
	})
}

// ListInternalMessages 列出站内信（用户接口）
// @Summary 查询我的站内消息列表
// @Description 分页查询当前登录用户的站内消息，支持按类型筛选和只查看未读
// @Tags 站内信管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id query string true "用户 ID（从 token 获取）"
// @Param type query string false "消息类型"
// @Param only_unread query boolean false "是否只看未读消息 (默认 false)"
// @Param page query int32 false "页码 (默认 1)"
// @Param page_size query int32 false "每页数量 (默认 10)"
// @Success 200 {object} response.Response "成功返回消息列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/internal/my/list [get]
func (h *NotifyHandler) ListInternalMessages(c *gin.Context) {
	var req dto.ListInternalMessagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}
	req.UserID = userID
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	messages, total, err := h.notifyService.ListInternalMessages(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	// 转换为 DTO 格式
	messageList := dto.ToInternalMessageList(messages)
	response.SuccessPage(c, messageList, total, int64(req.Page), int64(req.PageSize))
}

// GetInternalMessage 获取单个通知详情（管理员接口）
// @Summary 获取站内消息统计详情（管理员）
// @Description 根据消息 ID 获取站内信的详细信息，包括发送统计、已读数量、未读数量等
// @Tags 站内信管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param messageId path string true "消息模板 ID（internal_messages 表的 id）"
// @Success 200 {object} response.Response "成功返回消息详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/internal/{messageId} [get]
func (h *NotifyHandler) GetInternalMessage(c *gin.Context) {
	var req dto.GetInternalMessageRequest
	if err := c.ShouldBindUri(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	resp, err := h.notifyService.GetInternalMessage(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	detail := dto.ToInternalMessageAdminDetail(resp.Detail)
	response.SuccessWithMessage(c, "获取消息详情成功", gin.H{
		"detail": detail,
	})
}

// UserMarkAsRead 批量标记站内信为已读
// @Summary 批量标记站内消息为已读
// @Description 根据消息 ID 列表批量标记用户的站内信为已读，支持单个标记
// @Tags 站内信管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id body string true "用户 ID（从 token 获取）"
// @Param message_ids body []string true "消息 ID 列表（user_message_id 列表，单个时只传一个 ID）"
// @Success 200 {object} response.Response "成功返回标记数量"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/internal/my/mark-read [post]
func (h *NotifyHandler) UserMarkAsRead(c *gin.Context) {
	var req dto.UserMarkAsReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}
	req.UserID = userID
	markedCount, err := h.notifyService.UserMarkAsRead(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "消息标记成功", gin.H{
		"markedCount": markedCount,
	})
}

// GetInternalMessageByUserMessage 根据 user_id 和 user_message_id 获取站内信详情（用户接口）
// @Summary 获取我的站内信详情
// @Description 根据 user_id 和 user_message_id 获取站内信的详细信息，包括阅读状态
// @Tags 站内信管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id query string true "用户 ID（从 token 获取）"
// @Param user_message_id query string true "用户消息关联 ID（user_messages 表的 id）"
// @Success 200 {object} response.Response "成功返回消息详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/internal/my/detail [get]
func (h *NotifyHandler) GetInternalMessageByUserMessage(c *gin.Context) {
	var req dto.GetInternalMessageByUserMessageRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}
	req.UserID = userID
	detail, err := h.notifyService.GetInternalMessageByUserMessage(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	convertedDetail := dto.ToInternalMessageDetail(detail)
	response.SuccessWithMessage(c, "获取消息详情成功", gin.H{
		"detail": convertedDetail,
	})
}

// GetMessageReceivers 根据消息 ID 获取接收用户列表
// @Summary 获取站内信接收者列表
// @Description 根据消息 ID 查询该消息的所有接收用户，支持分页
// @Tags 站内信管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param messageId path string true "消息模板 ID（internal_messages 表的 id）"
// @Param page query int32 false "页码（默认 1）"
// @Param page_size query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回接收者列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/internal/receivers [get]
func (h *NotifyHandler) GetMessageReceivers(c *gin.Context) {
	var req dto.GetMessageReceiversRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	resp, err := h.notifyService.GetMessageReceivers(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	receivers := dto.ToReceiverInfoList(resp.Receivers)
	response.SuccessPage(c, receivers, resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}

// ListAllInternalMessages 查询全部站内信（管理员接口）
// @Summary 查询全部站内信（管理员）
// @Description 分页查询所有站内信，包含统计信息（发送总数、已读数量、未读数量）
// @Tags 站内信管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param notify_type query string false "通知类型"
// @Param receive_type query string false "接收对象类型"
// @Param sender_role query string false "发送者角色"
// @Param start_time query int64 false "开始时间（时间戳）"
// @Param end_time query int64 false "结束时间（时间戳）"
// @Param page query int32 false "页码（默认 1）"
// @Param page_size query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回消息列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/internal/list [get]
func (h *NotifyHandler) ListAllInternalMessages(c *gin.Context) {
	var req dto.ListAllInternalMessagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	resp, err := h.notifyService.ListAllInternalMessages(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	messages := dto.ToInternalMessageSummaryList(resp.Messages)
	response.SuccessPage(c, messages, resp.Pagination.Total, int64(req.Page), int64(req.PageSize))
}

// GetUserMessageStats 获取用户的站内信统计信息
// @Summary 获取我的站内信统计信息
// @Description 获取当前用户的站内信数量统计，包含总数量、已读数量、未读数量
// @Tags 站内信管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id query string false "用户ID（从 token 自动获取）"
// @Success 200 {object} response.Response "成功返回统计信息"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/internal/my/stats [get]
func (h *NotifyHandler) GetUserMessageStats(c *gin.Context) {
	var req dto.GetUserMessageStatsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	// 从 token 中获取用户ID
	userID := csm_ctx.GetUserID(c.Request.Context())
	if userID == "" {
		response.FailWithError(c, errorx.ErrUnauthorized)
		return
	}
	req.UserID = userID

	resp, err := h.notifyService.GetUserMessageStats(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	stats := dto.ToUserMessageStats(resp)
	response.SuccessWithMessage(c, "获取消息统计成功", gin.H{
		"stats": stats,
	})
}

// CreateCustomerService 创建客服地址
// @Summary 创建客服地址
// @Description 创建新的客服 Telegram 连接地址
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name body string true "客服名称"
// @Param telegram_url body string true "Telegram 连接地址"
// @Param description body string false "客服描述"
// @Param status body string false "初始状态（available/busy/offline/disabled）"
// @Success 200 {object} response.Response "成功返回客服信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service [post]
func (h *NotifyHandler) CreateCustomerService(c *gin.Context) {
	var req dto.CreateCustomerServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbCustomerService, err := h.notifyService.CreateCustomerService(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerService := dto.ToCustomerService(pbCustomerService)
	response.SuccessWithMessage(c, "创建成功", gin.H{
		"customerService": customerService,
	})
}

// UpdateCustomerService 更新客服地址
// @Summary 更新客服地址
// @Description 更新客服 Telegram 连接地址信息
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "客服 ID"
// @Param name body string false "客服名称"
// @Param telegram_url body string false "Telegram 连接地址"
// @Param description body string false "客服描述"
// @Success 200 {object} response.Response "成功返回客服信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service [put]
func (h *NotifyHandler) UpdateCustomerService(c *gin.Context) {
	var req dto.UpdateCustomerServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbCustomerService, err := h.notifyService.UpdateCustomerService(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerService := dto.ToCustomerService(pbCustomerService)
	response.SuccessWithMessage(c, "更新成功", gin.H{
		"customerService": customerService,
	})
}

// DeleteCustomerService 删除客服地址
// @Summary 删除客服地址
// @Description 根据客服 ID 删除客服地址
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "客服 ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service [delete]
func (h *NotifyHandler) DeleteCustomerService(c *gin.Context) {
	var req dto.DeleteCustomerServiceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.notifyService.DeleteCustomerService(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除客服地址成功", nil)
}

// GetCustomerService 获取客服地址
// @Summary 获取客服地址详情
// @Description 根据客服 ID 获取客服地址详细信息
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string true "客服 ID"
// @Success 200 {object} response.Response "成功返回客服信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service [get]
func (h *NotifyHandler) GetCustomerService(c *gin.Context) {
	var req dto.GetCustomerServiceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbCustomerService, err := h.notifyService.GetCustomerService(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerService := dto.ToCustomerService(pbCustomerService)
	response.SuccessWithMessage(c, "获取客服地址成功", gin.H{
		"customerService": customerService,
	})
}

// ListCustomerServices 列出客服地址
// @Summary 查询客服地址列表
// @Description 分页查询客服地址列表，支持按状态和名称筛选
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "客服状态（available/busy/offline/disabled）"
// @Param name query string false "客服名称（模糊搜索）"
// @Param page query int32 false "页码（默认 1）"
// @Param page_size query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回客服列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service/list [get]
func (h *NotifyHandler) ListCustomerServices(c *gin.Context) {
	var req dto.ListCustomerServicesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	pbCustomerServices, total, err := h.notifyService.ListCustomerServices(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerServices := dto.ToCustomerServiceList(pbCustomerServices)
	response.SuccessPage(c, customerServices, total, int64(req.Page), int64(req.PageSize))
}

// UpdateCustomerServiceStatus 更新客服状态
// @Summary 更新客服状态
// @Description 更新客服地址的在线状态
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "客服 ID"
// @Param status body string true "新的状态（available/busy/offline/disabled）"
// @Success 200 {object} response.Response "成功返回客服信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service/status [put]
func (h *NotifyHandler) UpdateCustomerServiceStatus(c *gin.Context) {
	var req dto.UpdateCustomerServiceStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbCustomerService, err := h.notifyService.UpdateCustomerServiceStatus(
		c.Request.Context(),
		req,
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerService := dto.ToCustomerService(pbCustomerService)
	response.SuccessWithMessage(c, "更新客服状态成功", gin.H{
		"customerService": customerService,
	})
}

// GetRandomAvailableCustomerService 随机获取可用客服地址
// @Summary 随机获取可用客服
// @Description 随机获取一个可用的客服地址
// @Tags 客服管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "成功返回客服信息"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/customer-service/random [get]
func (h *NotifyHandler) GetRandomAvailableCustomerService(c *gin.Context) {
	pbCustomerService, err := h.notifyService.GetRandomAvailableCustomerService(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	customerService := dto.ToCustomerService(pbCustomerService)
	response.SuccessWithMessage(c, "获取可用客服成功", gin.H{
		"customerService": customerService,
	})
}

// SendBotMessage 发送系统机器人消息
// @Summary 发送系统机器人消息
// @Description 通过系统机器人发送系统告警消息，支持直接发送或使用模板渲染
// @Tags 客服管理-Bot
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param message body string false "要发送的系统消息内容（直接发送时使用）"
// @Param templateType body string false "模板类型（使用模板发送时使用）"
// @Param variables body object false "模板变量（用于替换占位符）"
// @Success 200 {object} response.Response "发送成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/customer-bot/system-message [post]
func (h *NotifyHandler) SendBotMessage(c *gin.Context) {
	var req dto.SendSystemMsgRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	req.Type = enums.TelegramSystemType.String()

	id, err := h.notifyService.SendSystemMsg(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "系统机器人消息发送中, 请稍后...", id)
}

// SendServiceMessage 发送客服机器人消息
// @Summary 发送客服机器人消息
// @Description 通过客服机器人发送消息，支持直接发送或使用模板渲染
// @Tags 客服管理-客服
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param message body string false "要发送的消息内容（直接发送时使用）"
// @Param templateType body string false "模板类型（使用模板发送时使用）"
// @Param variables body object false "模板变量（用于替换占位符）"
// @Success 200 {object} response.Response "发送成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/customer-service/system-message [post]
func (h *NotifyHandler) SendServiceMessage(c *gin.Context) {
	var req dto.SendSystemMsgRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	req.Type = enums.TelegramCustomerType.String()

	id, err := h.notifyService.SendSystemMsg(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "客服机器人消息发送中, 请稍后...", id)
}

// ========== 公告管理相关接口 ==========

// CreateBulletin 创建公告
// @Summary 创建公告
// @Description 创建新的公告，支持富文本内容、弹窗控制、优先级排序等
// @Tags 公告管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param title body string true "公告标题"
// @Param content body string true "公告内容（富文本 HTML）"
// @Param summary body string false "公告摘要（用于列表展示）"
// @Param coverImage body string false "封面图片 URL"
// @Param isPublished body boolean false "是否发布（默认 false）"
// @Param isPopup body boolean false "是否弹窗展示（默认 false）"
// @Param priority body int32 false "优先级（数字越大越靠前，默认 0）"
// @Param startAt body int64 false "开始展示时间（时间戳，可选）"
// @Param endAt body int64 false "结束展示时间（时间戳，可选）"
// @Param author body string false "作者"
// @Param targetType body string false "目标用户类型（all/new/vip 等，默认 all）"
// @Param extraData body object false "扩展数据（JSON 格式，可选）"
// @Success 200 {object} response.Response "成功返回公告详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin [post]
func (h *NotifyHandler) CreateBulletin(c *gin.Context) {
	var req dto.CreateBulletinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	bulletin, err := h.notifyService.CreateBulletin(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinDetail := dto.ToBulletinDetail(bulletin)
	dto.EnrichBulletinDetailCoverURL(bulletinDetail)
	response.SuccessWithMessage(c, "创建公告成功", gin.H{
		"bulletin": bulletinDetail,
	})
}

// UpdateBulletin 更新公告
// @Summary 更新公告
// @Description 更新公告信息，支持部分字段更新
// @Tags 公告管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "公告 ID"
// @Param title body string false "公告标题"
// @Param content body string false "公告内容"
// @Param summary body string false "公告摘要"
// @Param coverImage body string false "封面图片 URL"
// @Param isPublished body boolean false "是否发布（可选）"
// @Param isPopup body boolean false "是否弹窗展示（可选）"
// @Param priority body int32 false "优先级（可选）"
// @Param startAt body int64 false "开始展示时间（可选）"
// @Param endAt body int64 false "结束展示时间（可选）"
// @Param author body string false "作者"
// @Param targetType body string false "目标用户类型"
// @Param extraData body object false "扩展数据"
// @Success 200 {object} response.Response "成功返回更新后的公告详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin [put]
func (h *NotifyHandler) UpdateBulletin(c *gin.Context) {
	var req dto.UpdateBulletinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	bulletin, err := h.notifyService.UpdateBulletin(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinDetail := dto.ToBulletinDetail(bulletin)
	dto.EnrichBulletinDetailCoverURL(bulletinDetail)
	response.SuccessWithMessage(c, "更新公告成功", gin.H{
		"bulletin": bulletinDetail,
	})
}

// DeleteBulletin 删除公告
// @Summary 删除公告
// @Description 根据公告 ID 删除公告（软删除）
// @Tags 公告管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "公告 ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin [delete]
func (h *NotifyHandler) DeleteBulletin(c *gin.Context) {
	var req dto.DeleteBulletinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	err := h.notifyService.DeleteBulletin(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除公告成功", nil)
}

// GetBulletin 获取公告详情
// @Summary 获取公告详情
// @Description 根据公告 ID 获取公告详细信息
// @Tags 公告管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string true "公告 ID"
// @Success 200 {object} response.Response "成功返回公告详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin [get]
func (h *NotifyHandler) GetBulletin(c *gin.Context) {
	var req dto.GetBulletinRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	bulletin, err := h.notifyService.GetBulletin(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinDetail := dto.ToBulletinDetail(bulletin)
	dto.EnrichBulletinDetailCoverURL(bulletinDetail)
	response.SuccessWithMessage(c, "获取公告详情成功", gin.H{
		"bulletin": bulletinDetail,
	})
}

// ListBulletins 查询公告列表（管理员接口）
// @Summary 查询公告列表（管理员）
// @Description 分页查询所有公告，支持多种筛选条件（发布状态、弹窗状态、时间范围等）
// @Tags 公告管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string false "按 ID 筛选"
// @Param isPublished query boolean false "按发布状态筛选"
// @Param isPopup query boolean false "按弹窗状态筛选"
// @Param targetType query string false "按目标类型筛选"
// @Param startTime query int64 false "开始展示时间（时间戳）"
// @Param endTime query int64 false "结束展示时间（时间戳）"
// @Param page query int32 false "页码（默认 1）"
// @Param pageSize query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回公告列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin/list [get]
func (h *NotifyHandler) ListBulletins(c *gin.Context) {
	var req dto.ListBulletinsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	bulletins, total, err := h.notifyService.ListBulletins(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinList := dto.ToBulletinList(bulletins)
	dto.EnrichBulletinListCoverURL(bulletinList)
	response.SuccessPage(c, bulletinList, total, int64(req.Page), int64(req.PageSize))
}

// ListPublishedBulletins 查询已发布的公告列表（用户端接口）
// @Summary 查询已发布的公告列表（用户端）
// @Description 分页查询已发布且在有效期内的公告，支持按目标类型、时间范围、弹窗状态筛选
// @Tags 公告管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param targetType query string false "按目标类型筛选"
// @Param startTime query int64 false "开始展示时间（时间戳）"
// @Param endTime query int64 false "结束展示时间（时间戳）"
// @Param isPopup query boolean false "按弹窗状态筛选"
// @Param page query int32 false "页码（默认 1）"
// @Param pageSize query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回公告列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin/published [get]
func (h *NotifyHandler) ListPublishedBulletins(c *gin.Context) {
	var req dto.ListPublishedBulletinsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	bulletins, total, err := h.notifyService.ListPublishedBulletins(
		c.Request.Context(),
		req, // 复用结构体，直接传递
	)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinList := dto.ToPublishedBulletinList(bulletins)
	dto.EnrichPublishedBulletinListCoverURL(bulletinList)
	response.SuccessPage(c, bulletinList, total, int64(req.Page), int64(req.PageSize))
}

// GetPopupBulletin 获取弹窗公告
// @Summary 获取弹窗公告
// @Description 获取当前需要弹窗展示的最新公告（已发布 + 是弹窗 + 在有效期内，按优先级和创建时间排序）
// @Tags 公告管理 - 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response "成功返回弹窗公告详情"
// @Failure 404 {object} response.Response "暂无弹窗公告"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/notify/bulletin/popup [get]
func (h *NotifyHandler) GetPopupBulletin(c *gin.Context) {
	bulletin, err := h.notifyService.GetPopupBulletin(c.Request.Context())
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	bulletinDetail := dto.ToBulletinDetail(bulletin)
	dto.EnrichBulletinDetailCoverURL(bulletinDetail)
	response.SuccessWithMessage(c, "获取弹窗公告成功", gin.H{
		"bulletin": bulletinDetail,
	})
}

// ========== 邮件配置管理相关接口 ==========

// CreateEmailConfig 创建邮件配置
// @Summary 创建邮件配置
// @Description 创建新的 SMTP 邮件发送配置
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name body string true "配置名称"
// @Param hostUrl body string false "Host 地址"
// @Param smtpServer body string true "SMTP 服务器"
// @Param smtpPort body int true "SMTP 端口"
// @Param smtpUser body string true "SMTP 用户名"
// @Param smtpPass body string true "SMTP 密码"
// @Param enableSsl body boolean false "是否启用 SSL"
// @Param enabled body boolean false "是否启用"
// @Param description body string false "配置描述"
// @Success 200 {object} response.Response "成功返回配置信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config [post]
func (h *NotifyHandler) CreateEmailConfig(c *gin.Context) {
	var req dto.CreateEmailConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbConfig, err := h.notifyService.CreateEmailConfig(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	config := dto.ToEmailConfig(pbConfig)
	response.SuccessWithMessage(c, "创建邮件配置成功", gin.H{
		"emailConfig": config,
	})
}

// UpdateEmailConfig 更新邮件配置
// @Summary 更新邮件配置
// @Description 更新 SMTP 邮件发送配置
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "配置 ID"
// @Param name body string false "配置名称"
// @Param hostUrl body string false "Host 地址"
// @Param smtpServer body string false "SMTP 服务器"
// @Param smtpPort body int false "SMTP 端口"
// @Param smtpUser body string false "SMTP 用户名"
// @Param smtpPass body string false "SMTP 密码"
// @Param enableSsl body boolean false "是否启用 SSL"
// @Param enabled body boolean false "是否启用"
// @Param description body string false "配置描述"
// @Success 200 {object} response.Response "成功返回配置信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config [put]
func (h *NotifyHandler) UpdateEmailConfig(c *gin.Context) {
	var req dto.UpdateEmailConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbConfig, err := h.notifyService.UpdateEmailConfig(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	config := dto.ToEmailConfig(pbConfig)
	response.SuccessWithMessage(c, "更新邮件配置成功", gin.H{
		"emailConfig": config,
	})
}

// DeleteEmailConfig 删除邮件配置
// @Summary 删除邮件配置
// @Description 根据配置 ID 删除邮件配置
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "配置 ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config [delete]
func (h *NotifyHandler) DeleteEmailConfig(c *gin.Context) {
	var req dto.DeleteEmailConfigRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.notifyService.DeleteEmailConfig(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除邮件配置成功", nil)
}

// GetEmailConfig 获取邮件配置详情
// @Summary 获取邮件配置详情
// @Description 根据配置 ID 获取邮件配置详细信息
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string true "配置 ID"
// @Success 200 {object} response.Response "成功返回配置信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config [get]
func (h *NotifyHandler) GetEmailConfig(c *gin.Context) {
	var req dto.GetEmailConfigRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbConfig, err := h.notifyService.GetEmailConfig(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	config := dto.ToEmailConfig(pbConfig)
	response.SuccessWithMessage(c, "获取邮件配置成功", gin.H{
		"emailConfig": config,
	})
}

// ListEmailConfigs 查询邮件配置列表
// @Summary 查询邮件配置列表
// @Description 分页查询邮件配置列表
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string false "按 ID 筛选"
// @Param name query string false "按名称筛选"
// @Param enabled query boolean false "按启用状态筛选"
// @Param page query int32 false "页码（默认 1）"
// @Param pageSize query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回配置列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config/list [get]
func (h *NotifyHandler) ListEmailConfigs(c *gin.Context) {
	var req dto.ListEmailConfigsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	pbConfigs, total, err := h.notifyService.ListEmailConfigs(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	configs := dto.ToEmailConfigList(pbConfigs)
	response.SuccessPage(c, configs, total, int64(req.Page), int64(req.PageSize))
}

// UpdateEmailConfigStatus 更新邮件配置状态
// @Summary 更新邮件配置状态
// @Description 更新邮件配置的启用/禁用状态
// @Tags 邮件配置管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "配置 ID"
// @Param enabled body boolean true "是否启用"
// @Success 200 {object} response.Response "成功返回状态"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-config/status [put]
func (h *NotifyHandler) UpdateEmailConfigStatus(c *gin.Context) {
	var req dto.UpdateEmailConfigStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	enabled, err := h.notifyService.UpdateEmailConfigStatus(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "更新邮件配置状态成功", gin.H{
		"enabled": enabled,
	})
}

// ========== 邮件发送记录相关接口 ==========

// GetEmailSendRecord 获取发送记录详情
// @Summary 获取邮件发送记录详情
// @Description 根据记录 ID 获取邮件发送记录详细信息
// @Tags 邮件发送记录 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string true "记录 ID"
// @Success 200 {object} response.Response "成功返回记录信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-record [get]
func (h *NotifyHandler) GetEmailSendRecord(c *gin.Context) {
	var req dto.GetEmailSendRecordRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbRecord, err := h.notifyService.GetEmailSendRecord(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	record := dto.ToEmailSendRecord(pbRecord)
	response.SuccessWithMessage(c, "获取发送记录成功", gin.H{
		"record": record,
	})
}

// ListEmailSendRecords 查询发送记录列表
// @Summary 查询邮件发送记录列表
// @Description 分页查询邮件发送记录列表
// @Tags 邮件发送记录
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param userId query int64 true "用户 ID"
// @Param page query int32 false "页码（默认 1）"
// @Param pageSize query int32 false "每页数量（默认 10）"
// @Success 200 {object} response.Response "成功返回记录列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/email-record/list [get]
func (h *NotifyHandler) ListEmailSendRecords(c *gin.Context) {
	var req dto.ListEmailSendRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	pbRecords, total, err := h.notifyService.ListEmailSendRecords(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	records := dto.ToEmailSendRecordList(pbRecords)
	response.SuccessPage(c, records, total, int64(req.Page), int64(req.PageSize))
}

// ========== 模板管理相关接口 ==========

// CreateTemplate 创建通知模板
// @Summary 创建通知模板
// @Description 创建新的通知模板，支持变量占位符
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name body string true "模板名称"
// @Param type body string true "模板类型"
// @Param channel body string true "通知渠道 (email/sms/internal)"
// @Param title body string false "模板标题"
// @Param content body string true "模板内容"
// @Param enabled body boolean false "是否启用"
// @Param lang body string false "语言 (默认 zh-CN)"
// @Param description body string false "模板描述"
// @Param extraData body object false "扩展数据"
// @Success 200 {object} response.Response "成功返回模板信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template [post]
func (h *NotifyHandler) CreateTemplate(c *gin.Context) {
	var req dto.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbTpl, err := h.notifyService.CreateTemplate(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	tpl := dto.ToTemplateDetail(pbTpl)
	response.SuccessWithMessage(c, "创建模板成功", gin.H{
		"template": tpl,
	})
}

// UpdateTemplate 更新通知模板
// @Summary 更新通知模板
// @Description 更新通知模板内容或配置
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "模板 ID"
// @Param name body string false "模板名称"
// @Param title body string false "模板标题"
// @Param content body string false "模板内容"
// @Param enabled body boolean false "是否启用"
// @Param lang body string false "语言"
// @Param description body string false "模板描述"
// @Param extraData body object false "扩展数据"
// @Success 200 {object} response.Response "成功返回模板信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template [put]
func (h *NotifyHandler) UpdateTemplate(c *gin.Context) {
	var req dto.UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbTpl, err := h.notifyService.UpdateTemplate(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	tpl := dto.ToTemplateDetail(pbTpl)
	response.SuccessWithMessage(c, "更新模板成功", gin.H{
		"template": tpl,
	})
}

// DeleteTemplate 删除通知模板
// @Summary 删除通知模板
// @Description 根据模板 ID 删除通知模板
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "模板 ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template [delete]
func (h *NotifyHandler) DeleteTemplate(c *gin.Context) {
	var req dto.DeleteTemplateRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	err := h.notifyService.DeleteTemplate(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除模板成功", nil)
}

// GetTemplate 获取通知模板详情
// @Summary 获取通知模板详情
// @Description 根据模板 ID 获取模板详细信息
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string true "模板 ID"
// @Success 200 {object} response.Response "成功返回模板信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template [get]
func (h *NotifyHandler) GetTemplate(c *gin.Context) {
	var req dto.GetTemplateRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbTpl, err := h.notifyService.GetTemplate(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	tpl := dto.ToTemplateDetail(pbTpl)
	response.SuccessWithMessage(c, "获取模板成功", gin.H{
		"template": tpl,
	})
}

// ListTemplates 查询通知模板列表
// @Summary 查询通知模板列表
// @Description 分页查询通知模板列表，支持多种筛选条件
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id query string false "按 ID 筛选"
// @Param type query string false "按模板类型筛选"
// @Param channel query string false "按通知渠道筛选"
// @Param enabled query boolean false "按启用状态筛选"
// @Param lang query string false "按语言筛选"
// @Param name query string false "按名称模糊搜索"
// @Param page query int32 false "页码 (默认 1)"
// @Param pageSize query int32 false "每页数量 (默认 10)"
// @Success 200 {object} response.Response "成功返回模板列表"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template/list [get]
func (h *NotifyHandler) ListTemplates(c *gin.Context) {
	var req dto.ListTemplatesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	pbTpls, total, err := h.notifyService.ListTemplates(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	tpls := dto.ToTemplateList(pbTpls)
	response.SuccessPage(c, tpls, total, int64(req.Page), int64(req.PageSize))
}

// SetTemplateStatus 设置通知模板状态
// @Summary 设置通知模板状态
// @Description 设置模板的启用/禁用状态
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "模板 ID"
// @Param enabled body boolean true "是否启用"
// @Success 200 {object} response.Response "成功返回状态"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template/status [put]
func (h *NotifyHandler) SetTemplateStatus(c *gin.Context) {
	var req dto.SetTemplateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	enabled, err := h.notifyService.SetTemplateStatus(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "设置模板状态成功", gin.H{
		"enabled": enabled,
	})
}

// ToggleTemplateStatus 切换通知模板状态
// @Summary 切换通知模板状态
// @Description 切换模板的启用/禁用状态
// @Tags 模板管理 - 管理员
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string true "模板 ID"
// @Success 200 {object} response.Response "成功返回状态"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template/toggle [put]
func (h *NotifyHandler) ToggleTemplateStatus(c *gin.Context) {
	var req dto.ToggleTemplateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	enabled, err := h.notifyService.ToggleTemplateStatus(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "切换模板状态成功", gin.H{
		"enabled": enabled,
	})
}

// GetTemplateByTypeAndChannel 根据类型和渠道获取模板
// @Summary 根据类型和渠道获取模板
// @Description 根据模板类型和通知渠道获取匹配的模板
// @Tags 模板管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param type query string true "模板类型"
// @Param channel query string true "通知渠道"
// @Param lang query string false "语言"
// @Success 200 {object} response.Response "成功返回模板信息"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template/by-type-channel [get]
func (h *NotifyHandler) GetTemplateByTypeAndChannel(c *gin.Context) {
	var req dto.GetTemplateByTypeAndChannelRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	pbTpl, err := h.notifyService.GetTemplateByTypeAndChannel(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	tpl := dto.ToTemplateDetail(pbTpl)
	response.SuccessWithMessage(c, "获取模板成功", gin.H{
		"template": tpl,
	})
}

// RenderTemplate 渲染模板
// @Summary 渲染模板
// @Description 根据模板 ID 或类型+渠道渲染模板，替换占位符
// @Tags 模板管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id body string false "模板 ID"
// @Param type body string false "模板类型"
// @Param channel body string false "通知渠道"
// @Param lang body string false "语言"
// @Param variables body object true "模板变量 (键值对)"
// @Success 200 {object} response.Response "成功返回渲染后的内容"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/admin/notify/template/render [post]
func (h *NotifyHandler) RenderTemplate(c *gin.Context) {
	var req dto.RenderTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithBadRequest(c, "请求参数错误："+err.Error())
		return
	}

	content, title, err := h.notifyService.RenderTemplate(c.Request.Context(), req)
	if err != nil {
		response.FailWithError(c, err)
		return
	}

	response.SuccessWithMessage(c, "渲染模板成功", gin.H{
		"title":   title,
		"content": content,
	})
}
