package dto

import (
	"context"
	"csm-common/enums"
	"csm-common/oss_minio"
	"csm-common/utils"
	"time"

	"csm-protocol/pb"
)

// ============ 短信相关 ============

// SendSmsRequest 发送短信请求
type SendSmsRequest struct {
	UserID  int64  `json:"userId" binding:"required"` // 用户 ID
	Phone   string `json:"phone" binding:"required"`  // 手机号码
	Type    string `json:"type" binding:"required"`   // 短信类型（VERIFY_CODE/NOTICE）
	Code    string `json:"code"`                      // 验证码内容
	Content string `json:"content"`                   // 短信内容
}

// ============ 邮件相关 ============

// SendEmailRequest 发送邮件请求
type SendEmailRequest struct {
	UserID       string             `json:"userId"`                          // 用户 ID
	Email        string             `json:"email" binding:"required,email"`  // 邮箱地址
	TemplateType enums.TemplateType `json:"templateType" binding:"required"` // 模板类型
	Lang         string             `json:"lang"`                            // 语言（可选）
	Variables    map[string]string  `json:"variables"`                       // 模板变量
}

// CreateEmailConfigRequest 创建邮件配置请求
type CreateEmailConfigRequest struct {
	Name        string `json:"name" binding:"required"`       // 配置名称
	HostURL     string `json:"hostUrl"`                       // Host 地址
	SMTPServer  string `json:"smtpServer" binding:"required"` // SMTP 服务器
	SMTPPort    int32  `json:"smtpPort" binding:"required"`   // SMTP 端口
	SMTPUser    string `json:"smtpUser" binding:"required"`   // SMTP 用户名
	SMTPPass    string `json:"smtpPass" binding:"required"`   // SMTP 密码
	EnableSSL   bool   `json:"enableSsl"`                     // 是否启用 SSL
	Enabled     bool   `json:"enabled"`                       // 是否启用
	Description string `json:"description"`                   // 配置描述
}

// UpdateEmailConfigRequest 更新邮件配置请求
type UpdateEmailConfigRequest struct {
	ID          string `json:"id" binding:"required"` // 配置 ID
	Name        string `json:"name"`                  // 配置名称
	HostURL     string `json:"hostUrl"`               // Host 地址
	SMTPServer  string `json:"smtpServer"`            // SMTP 服务器
	SMTPPort    int32  `json:"smtpPort"`              // SMTP 端口
	SMTPUser    string `json:"smtpUser"`              // SMTP 用户名
	SMTPPass    string `json:"smtpPass"`              // SMTP 密码
	EnableSSL   *bool  `json:"enableSsl"`             // 是否启用 SSL
	Enabled     *bool  `json:"enabled"`               // 是否启用
	Description string `json:"description"`           // 配置描述
}

// DeleteEmailConfigRequest 删除邮件配置请求
type DeleteEmailConfigRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 配置 ID
}

// GetEmailConfigRequest 获取邮件配置请求
type GetEmailConfigRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 配置 ID
}

// ListEmailConfigsRequest 查询邮件配置列表请求
type ListEmailConfigsRequest struct {
	ID       string `json:"id" form:"id"`           // 按 ID 筛选
	Name     string `json:"name" form:"name"`       // 按名称筛选
	Enabled  *bool  `json:"enabled" form:"enabled"` // 按启用状态筛选
	Page     int32  `json:"page" form:"page"`
	PageSize int32  `json:"pageSize" form:"pageSize"`
}

// UpdateEmailConfigStatusRequest 更新邮件配置状态请求
type UpdateEmailConfigStatusRequest struct {
	ID      string `json:"id" binding:"required"` // 配置 ID
	Enabled bool   `json:"enabled"`               // 是否启用
}

// GetEmailSendRecordRequest 获取发送记录请求
type GetEmailSendRecordRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 记录 ID
}

// ListEmailSendRecordsRequest 查询发送记录列表请求
type ListEmailSendRecordsRequest struct {
	UserID   string `json:"userId" form:"userId"` // 用户 ID
	Page     int32  `json:"page" form:"page"`
	PageSize int32  `json:"pageSize" form:"pageSize"`
}

// ============ 模板管理相关 ============

// CreateTemplateRequest 创建通知模板请求
type CreateTemplateRequest struct {
	Name        string             `json:"name" binding:"required"`    // 模板名称
	Type        enums.TemplateType `json:"type" binding:"required"`    // 模板类型
	Channel     enums.NotifyType   `json:"channel" binding:"required"` // 通知渠道
	Title       string             `json:"title"`                      // 模板标题
	Content     string             `json:"content" binding:"required"` // 模板内容
	Enabled     bool               `json:"enabled"`                    // 是否启用
	Lang        string             `json:"lang"`                       // 语言
	Description string             `json:"description"`                // 模板描述
	ExtraData   map[string]string  `json:"extraData"`                  // 扩展数据
}

// UpdateTemplateRequest 更新通知模板请求
type UpdateTemplateRequest struct {
	ID          string            `json:"id" binding:"required"` // 模板 ID
	Name        string            `json:"name"`                  // 模板名称
	Type        string            `json:"type"`                  // 模板类型
	Channel     string            `json:"channel"`               // 通知渠道
	Title       string            `json:"title"`                 // 模板标题
	Content     string            `json:"content"`               // 模板内容
	Enabled     *bool             `json:"enabled"`               // 是否启用
	Lang        string            `json:"lang"`                  // 语言
	Description string            `json:"description"`           // 模板描述
	ExtraData   map[string]string `json:"extraData"`             // 扩展数据
}

// DeleteTemplateRequest 删除通知模板请求
type DeleteTemplateRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 模板 ID
}

// GetTemplateRequest 获取通知模板详情请求
type GetTemplateRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 模板 ID
}

// ListTemplatesRequest 查询通知模板列表请求
type ListTemplatesRequest struct {
	ID       string             `json:"id" form:"id"`           // 按 ID 筛选
	Type     enums.TemplateType `json:"type" form:"type"`       // 按模板类型筛选
	Channel  enums.NotifyType   `json:"channel" form:"channel"` // 按通知渠道筛选
	Enabled  *bool              `json:"enabled" form:"enabled"` // 按启用状态筛选
	Lang     string             `json:"lang" form:"lang"`       // 按语言筛选
	Name     string             `json:"name" form:"name"`       // 按名称模糊搜索
	Page     int32              `json:"page" form:"page"`
	PageSize int32              `json:"pageSize" form:"pageSize"`
}

// SetTemplateStatusRequest 设置通知模板状态请求
type SetTemplateStatusRequest struct {
	ID      string `json:"id" binding:"required"` // 模板 ID
	Enabled bool   `json:"enabled"`               // 是否启用
}

// ToggleTemplateStatusRequest 切换通知模板状态请求
type ToggleTemplateStatusRequest struct {
	ID string `json:"id" binding:"required"` // 模板 ID
}

// GetTemplateByTypeAndChannelRequest 根据类型和渠道获取模板请求
type GetTemplateByTypeAndChannelRequest struct {
	Type    enums.TemplateType `json:"type" form:"type" binding:"required"`       // 模板类型
	Channel enums.NotifyType   `json:"channel" form:"channel" binding:"required"` // 通知渠道
	Lang    string             `json:"lang" form:"lang"`                          // 语言
}

// RenderTemplateRequest 渲染模板请求
type RenderTemplateRequest struct {
	ID        string            `json:"id" binding:"required"` // 模板 ID
	Variables map[string]string `json:"variables"`             // 变量映射
}

// EmailConfig 邮件配置信息（用于响应）
type EmailConfig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	HostURL     string `json:"hostUrl"`
	SMTPServer  string `json:"smtpServer"`
	SMTPPort    int32  `json:"smtpPort"`
	SMTPUser    string `json:"smtpUser"`
	EnableSSL   bool   `json:"enableSsl"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// EmailSendRecord 邮件发送记录（用于响应）
type EmailSendRecord struct {
	ID           string `json:"id"`
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	TemplateType string `json:"templateType"`
	Subject      string `json:"subject"`
	MessageID    string `json:"messageId"`
	Status       string `json:"status"`
	ErrorMsg     string `json:"errorMsg"`
	CreatedAt    string `json:"createdAt"`
}

// TemplateDetail 通知模板详情（用于响应）
type TemplateDetail struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Channel     string            `json:"channel"`
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	Enabled     bool              `json:"enabled"`
	Lang        string            `json:"lang"`
	Version     int32             `json:"version"`
	Description string            `json:"description"`
	ExtraData   map[string]string `json:"extraData"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt"`
}

// Template 通知模板简略信息（用于列表响应）
type Template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Channel     string `json:"channel"`
	Title       string `json:"title"`
	Enabled     bool   `json:"enabled"`
	Lang        string `json:"lang"`
	Version     int32  `json:"version"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// ToEmailConfig 将 pb.EmailConfig 转换为 EmailConfig
func ToEmailConfig(pbCfg *pb.EmailConfig) *EmailConfig {
	if pbCfg == nil {
		return nil
	}
	return &EmailConfig{
		ID:          pbCfg.Id,
		Name:        pbCfg.Name,
		HostURL:     pbCfg.HostUrl,
		SMTPServer:  pbCfg.SmtpServer,
		SMTPPort:    pbCfg.SmtpPort,
		SMTPUser:    pbCfg.SmtpUser,
		EnableSSL:   pbCfg.EnableSsl,
		Enabled:     pbCfg.Enabled,
		Description: pbCfg.Description,
		CreatedAt:   utils.UnixToStr(pbCfg.CreatedAt),
		UpdatedAt:   utils.UnixToStr(pbCfg.UpdatedAt),
	}
}

// ToEmailConfigList 将 pb.EmailConfig 列表转换为 EmailConfig 列表
func ToEmailConfigList(pbCfgs []*pb.EmailConfig) []*EmailConfig {
	if len(pbCfgs) == 0 {
		return nil
	}
	result := make([]*EmailConfig, 0, len(pbCfgs))
	for _, cfg := range pbCfgs {
		result = append(result, ToEmailConfig(cfg))
	}
	return result
}

// ToEmailSendRecord 将 pb.EmailSendRecord 转换为 EmailSendRecord
func ToEmailSendRecord(pbRecord *pb.EmailSendRecord) *EmailSendRecord {
	if pbRecord == nil {
		return nil
	}
	return &EmailSendRecord{
		ID:           pbRecord.Id,
		UserID:       pbRecord.UserId,
		Email:        pbRecord.Email,
		TemplateType: pbRecord.TemplateType,
		Subject:      pbRecord.Subject,
		MessageID:    pbRecord.MessageId,
		Status:       pbRecord.Status,
		ErrorMsg:     pbRecord.ErrorMsg,
		CreatedAt:    utils.UnixToStr(pbRecord.CreatedAt),
	}
}

// ToEmailSendRecordList 将 pb.EmailSendRecord 列表转换为 EmailSendRecord 列表
func ToEmailSendRecordList(pbRecords []*pb.EmailSendRecord) []*EmailSendRecord {
	if len(pbRecords) == 0 {
		return nil
	}
	result := make([]*EmailSendRecord, 0, len(pbRecords))
	for _, record := range pbRecords {
		result = append(result, ToEmailSendRecord(record))
	}
	return result
}

// ToTemplateDetail 将 pb.TemplateDetail 转换为 TemplateDetail
func ToTemplateDetail(pbTpl *pb.TemplateDetail) *TemplateDetail {
	if pbTpl == nil {
		return nil
	}
	return &TemplateDetail{
		ID:          pbTpl.Id,
		Name:        pbTpl.Name,
		Type:        pbTpl.Type,
		Channel:     pbTpl.Channel,
		Title:       pbTpl.Title,
		Content:     pbTpl.Content,
		Enabled:     pbTpl.Enabled,
		Lang:        pbTpl.Lang,
		Version:     pbTpl.Version,
		Description: pbTpl.Description,
		ExtraData:   pbTpl.ExtraData,
		CreatedAt:   utils.UnixToStr(pbTpl.CreatedAt),
		UpdatedAt:   utils.UnixToStr(pbTpl.UpdatedAt),
	}
}

// ToTemplate 将 pb.Template 转换为 Template
func ToTemplate(pbTpl *pb.Template) *Template {
	if pbTpl == nil {
		return nil
	}
	return &Template{
		ID:          pbTpl.Id,
		Name:        pbTpl.Name,
		Type:        pbTpl.Type,
		Channel:     pbTpl.Channel,
		Title:       pbTpl.Title,
		Enabled:     pbTpl.Enabled,
		Lang:        pbTpl.Lang,
		Version:     pbTpl.Version,
		Description: pbTpl.Description,
		CreatedAt:   utils.UnixToStr(pbTpl.CreatedAt),
		UpdatedAt:   utils.UnixToStr(pbTpl.UpdatedAt),
	}
}

// ToTemplateList 将 pb.Template 列表转换为 Template 列表
func ToTemplateList(pbTpls []*pb.Template) []*Template {
	if len(pbTpls) == 0 {
		return nil
	}
	result := make([]*Template, 0, len(pbTpls))
	for _, tpl := range pbTpls {
		result = append(result, ToTemplate(tpl))
	}
	return result
}

// ============ 站内信相关 ============

// ListInternalMessagesRequest 列出站内信请求
type ListInternalMessagesRequest struct {
	UserID     string `json:"userId" form:"userId"` // 用户 ID
	Type       string `json:"type" form:"type"`     // 消息类型
	Title      string `json:"title" form:"title"`
	OnlyUnread bool   `json:"onlyUnread" form:"onlyUnread"`     // 是否只看未读
	StartTime  string `json:"startTime" form:"startTime"`       // 开始展示时间
	EndTime    string `json:"endTime" form:"endTime"`           // 结束展示时间
	Page       int32  `json:"page" form:"page" binding:"min=1"` // 页码
	PageSize   int32  `json:"pageSize" form:"pageSize"`         // 每页数量
}

// BatchSendInternalMessageRequest 批量发送站内信请求
type BatchSendInternalMessageRequest struct {
	BatchSendParams
	UserRole   string                          `json:"userRole"`                      // 用户角色，按照角色类型通知
	Title      string                          `json:"title" binding:"required"`      // 消息标题
	Content    string                          `json:"content" binding:"required"`    // 消息内容
	NotifyType enums.InternalMessageNotifyType `json:"notifyType" binding:"required"` // 通知类型：traffic_alert/package_alert/system_notify/promotion/billing/security_alert/order_notify
	SenderID   string                          `json:"senderId"`                      // 发送者 ID（可选）
	ExtraData  map[string]string               `json:"extraData"`                     // 扩展数据（可选）
}

// BatchSendEmailRequest 批量发送短信
type BatchSendEmailRequest struct {
	BatchSendParams
	TemplateType string `json:"templateType"` // 邮件模板类型
}

// BatchSendParams 批量发送邮件服务参数
type BatchSendParams struct {
	ReceiveType    enums.InternalMessageReceiveType `json:"receiveType" binding:"required"` // 目标类型：user/group/vendor/cloud_account/all/user_role
	UserIDs        []string                         `json:"userIds"`                        // 指定用户 ID 列表（target_type=user 时使用）
	GroupID        string                           `json:"groupId"`                        // 分组 ID（target_type=group 时使用）
	VendorID       string                           `json:"vendorId"`                       // 云厂商 ID（target_type=cloud_account 时使用）
	VendorType     enums.CloudVendorType            `json:"vendorType"`                     // 云厂商 Type（target_type=vendor 时使用）
	CloudAccountID string                           `json:"cloudAccountId"`                 // 云账号 ID（target_type=cloud_account 时使用）
}

// BatchSendInternalMessageParams 批量发送站内信服务参数
type BatchSendInternalMessageParams struct {
	ReceiveType    enums.InternalMessageReceiveType `json:"receiveType"`
	UserIDs        []string                         `json:"userIds"`
	GroupID        string                           `json:"groupId"`
	VendorType     enums.CloudVendorType            `json:"vendorType"`
	CloudAccountID string                           `json:"cloudAccountId"`
	UserRole       string                           `json:"userRole"`
	Title          string                           `json:"title"`
	Content        string                           `json:"content"`
	NotifyType     enums.InternalMessageNotifyType  `json:"notifyType"`
	SenderID       string                           `json:"senderId"`
	SenderRole     string                           `json:"senderRole"`
	ExtraData      map[string]string                `json:"extraData"`
}

// GetInternalMessageRequest 获取单个通知详情请求
type GetInternalMessageRequest struct {
	MessageID string `json:"messageId" form:"messageId" uri:"messageId" binding:"required"` // 消息 ID
}

// UserMarkAsReadRequest 批量标记站内信为已读请求
type UserMarkAsReadRequest struct {
	UserID     string   `json:"userId"`                        // 用户 ID
	MessageIds []string `json:"messageIds" binding:"required"` // 消息 ID 列表
}

// UserMarkAsReadParams 标记站内信已读服务参数（复用 Request 结构体）
type UserMarkAsReadParams = UserMarkAsReadRequest

// GetInternalMessageByUserMessageRequest 根据 user_id 和 user_message_id 获取站内信详情请求
type GetInternalMessageByUserMessageRequest struct {
	UserID        string `json:"userId" form:"userId"`                                  // 用户 ID
	UserMessageID string `json:"userMessageId" form:"userMessageId" binding:"required"` // 用户消息 ID
}

// GetInternalMessageByUserMessageParams 根据 user_id 和 user_message_id 获取站内信服务参数（复用 Request 结构体）
type GetInternalMessageByUserMessageParams = GetInternalMessageByUserMessageRequest

// GetMessageReceiversRequest 获取站内信接收者列表请求
type GetMessageReceiversRequest struct {
	MessageID string `json:"messageId" form:"messageId" binding:"required"` // 消息 ID（路径参数）
	Page      int32  `json:"page" form:"page"`                              // 页码
	PageSize  int32  `json:"pageSize" form:"pageSize"`                      // 每页数量
}

// ListAllInternalMessagesRequest 查询全部站内信（管理员）请求
type ListAllInternalMessagesRequest struct {
	NotifyType  string `json:"notifyType" form:"notifyType"` // 通知类型
	Title       string `json:"title" form:"title"`
	ReceiveType string `json:"receiveType" form:"receiveType"` // 接收对象类型
	SenderRole  string `json:"senderRole" form:"senderRole"`   // 发送者角色
	StartTime   string `json:"startTime" form:"startTime"`     // 开始时间
	EndTime     string `json:"endTime" form:"endTime"`         // 结束时间
	Page        int32  `json:"page" form:"page"`               // 页码
	PageSize    int32  `json:"pageSize" form:"pageSize"`       // 每页数量
}

// GetUserMessageStatsRequest 获取用户站内信统计信息请求
type GetUserMessageStatsRequest struct {
	UserID string `json:"userId" form:"userId"` // 用户ID
}

// UserMessageStats 用户站内信统计信息（用于响应）
type UserMessageStats struct {
	Total  int64 `json:"total"`  // 总消息数
	Read   int64 `json:"read"`   // 已读消息数
	Unread int64 `json:"unread"` // 未读消息数
}

// ToUserMessageStats 将 pb.GetUserMessageStatsResponse 转换为 UserMessageStats
func ToUserMessageStats(resp *pb.GetUserMessageStatsResponse) *UserMessageStats {
	if resp == nil {
		return nil
	}
	return &UserMessageStats{
		Total:  resp.Total,
		Read:   resp.Read,
		Unread: resp.Unread,
	}
}

// InternalMessageDetail 站内信详情
type InternalMessageDetail struct {
	ID          string            `json:"id"`          // 消息 ID
	UserID      string            `json:"userId"`      // 接收用户 ID
	Title       string            `json:"title"`       // 消息标题
	Content     string            `json:"content"`     // 消息内容
	NotifyType  string            `json:"notifyType"`  // 通知类型
	IsRead      bool              `json:"isRead"`      // 是否已读
	CreatedAt   string            `json:"createdAt"`   // 创建时间 (yyyy-MM-dd HH:mm:ss)
	ReadAt      string            `json:"readAt"`      // 阅读时间 (yyyy-MM-dd HH:mm:ss)
	ReceiveType string            `json:"receiveType"` // 目标类型
	SenderID    string            `json:"senderId"`    // 发送者 ID
	ExtraData   map[string]string `json:"extraData"`   // 扩展数据
}

// ============ 客服管理相关 ============

// CreateCustomerServiceRequest 创建客服地址请求
type CreateCustomerServiceRequest struct {
	Name        string            `json:"name" binding:"required"` // 客服名称
	Type        string            `json:"type"`                    // 客服类型
	TelegramURL string            `json:"telegramUrl"`             // Telegram 连接地址
	Description string            `json:"description"`             // 客服描述（可选）
	Status      string            `json:"status"`                  // 初始状态（默认 available）
	MetaData    map[string]string `json:"metaData"`                // 扩展元数据（可选）
}

// UpdateCustomerServiceRequest 更新客服地址请求
type UpdateCustomerServiceRequest struct {
	ID          string            `json:"id" binding:"required"`               // 客服 ID
	Name        string            `json:"name"`                                // 客服名称（可选）
	TelegramURL string            `json:"telegramUrl" binding:"omitempty,url"` // Telegram 连接地址（可选）
	Description string            `json:"description"`                         // 客服描述（可选）
	MetaData    map[string]string `json:"metaData"`                            // 扩展元数据（可选）
}

// DeleteCustomerServiceRequest 删除客服地址请求
type DeleteCustomerServiceRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 客服 ID
}

// GetCustomerServiceRequest 获取客服地址请求
type GetCustomerServiceRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 客服 ID
}

// ListCustomerServicesRequest 列出客服地址请求
type ListCustomerServicesRequest struct {
	Status   string             `json:"status" form:"status"` // 按状态筛选（可选）
	Name     string             `json:"name" form:"name"`     // 按名称模糊搜索（可选）
	Type     enums.TelegramType `json:"type" form:"type"`
	Page     int32              `json:"page" form:"page"`
	PageSize int32              `json:"pageSize" form:"pageSize"`
}

// UpdateCustomerServiceStatusRequest 更新客服状态请求
type UpdateCustomerServiceStatusRequest struct {
	ID     string                      `json:"id" binding:"required"`     // 客服 ID
	Status enums.CustomerServiceStatus `json:"status" binding:"required"` // available/busy/offline/disabled
}

// SendSystemMsgRequest 发送系统消息请求
type SendSystemMsgRequest struct {
	Message      string             `json:"message"`      // 要发送的系统消息内容（直接发送时使用）
	TemplateType enums.TemplateType `json:"templateType"` // 模板类型（使用模板发送时使用）
	Variables    map[string]string  `json:"variables"`    // 模板变量（用于替换占位符）
	Type         string             `json:"type"`         // 消息类型：system(系统机器人)/customer(客服机器人)
	BotId        string             `json:"botId"`        // 机器人 ID
}

// CustomerService 客服地址信息（用于响应）
type CustomerService struct {
	ID          string            `json:"id"`          // 客服 ID
	Name        string            `json:"name"`        // 客服名称
	Type        string            `json:"type"`        // 客服类型
	TelegramURL string            `json:"telegramUrl"` // Telegram 连接地址
	Description string            `json:"description"` // 客服描述
	Status      string            `json:"status"`      // 客服状态
	CreatedAt   string            `json:"createdAt"`   // 创建时间 (yyyy-MM-dd HH:mm:ss)
	UpdatedAt   string            `json:"updatedAt"`   // 更新时间 (yyyy-MM-dd HH:mm:ss)
	MetaData    map[string]string `json:"metaData"`    // 扩展元数据
}

// ToInternalMessageDetail 将 pb.InternalMessageDetail 转换为 InternalMessageDetail
func ToInternalMessageDetail(pbDetail *pb.InternalMessageDetail) *InternalMessageDetail {
	if pbDetail == nil {
		return nil
	}
	return &InternalMessageDetail{
		ID:          pbDetail.Id,
		UserID:      pbDetail.UserId,
		Title:       pbDetail.Title,
		Content:     pbDetail.Content,
		NotifyType:  pbDetail.NotifyType,
		ReceiveType: pbDetail.ReceiveType,
		IsRead:      pbDetail.IsRead,
		CreatedAt:   utils.UnixToStr(pbDetail.CreatedAt),
		ReadAt:      utils.UnixToStr(pbDetail.ReadAt),
		SenderID:    pbDetail.SenderId,
		ExtraData:   pbDetail.ExtraData,
	}
}

// InternalMessage 站内信列表项
type InternalMessage struct {
	ID          string `json:"id"`          // 消息 ID
	UserID      string `json:"userId"`      // 接收用户ID
	Title       string `json:"title"`       // 消息标题
	Content     string `json:"content"`     // 消息内容
	NotifyType  string `json:"notifyType"`  // 通知类型
	ReceiveType string `json:"receiveType"` // 目标类型
	SenderID    string `json:"senderId"`    // 发送者 ID
	IsRead      bool   `json:"isRead"`      // 是否已读
	CreatedAt   string `json:"createdAt"`   // 创建时间 (yyyy-MM-dd HH:mm:ss)
}

// ToInternalMessage 将 pb.InternalMessage 转换为 InternalMessage
func ToInternalMessage(pbMsg *pb.InternalMessage) *InternalMessage {
	if pbMsg == nil {
		return nil
	}
	return &InternalMessage{
		ID:          pbMsg.Id,
		UserID:      pbMsg.UserId,
		Title:       pbMsg.Title,
		Content:     pbMsg.Content,
		NotifyType:  pbMsg.NotifyType,
		ReceiveType: pbMsg.ReceiveType,
		SenderID:    pbMsg.SenderId,
		IsRead:      pbMsg.IsRead,
		CreatedAt:   utils.UnixToStr(pbMsg.CreatedAt),
	}
}

// ToInternalMessageList 将 pb.InternalMessage 列表转换为 InternalMessage 列表
func ToInternalMessageList(pbMsgs []*pb.InternalMessage) []*InternalMessage {
	if len(pbMsgs) == 0 {
		return nil
	}
	result := make([]*InternalMessage, 0, len(pbMsgs))
	for _, msg := range pbMsgs {
		result = append(result, ToInternalMessage(msg))
	}
	return result
}

// ReceiverInfo 接收者信息
type ReceiverInfo struct {
	UserID     string `json:"userId"`     // 用户 ID
	IsRead     bool   `json:"isRead"`     // 是否已读
	ReadTime   string `json:"readTime"`   // 阅读时间
	ReceivedAt string `json:"receivedAt"` // 接收时间
}

// ToReceiverInfo 将 pb.MessageReceiver 转换为 ReceiverInfo
func ToReceiverInfo(pbReceiver *pb.MessageReceiver) *ReceiverInfo {
	if pbReceiver == nil {
		return nil
	}
	return &ReceiverInfo{
		UserID:     pbReceiver.UserId,
		IsRead:     pbReceiver.IsRead,
		ReadTime:   utils.UnixToStr(pbReceiver.ReadAt),
		ReceivedAt: utils.UnixToStr(pbReceiver.ReceivedAt),
	}
}

// ToReceiverInfoList 将 pb.MessageReceiver 列表转换为 ReceiverInfo 列表
func ToReceiverInfoList(pbReceivers []*pb.MessageReceiver) []*ReceiverInfo {
	if len(pbReceivers) == 0 {
		return nil
	}
	result := make([]*ReceiverInfo, 0, len(pbReceivers))
	for _, receiver := range pbReceivers {
		result = append(result, ToReceiverInfo(receiver))
	}
	return result
}

// InternalMessageAdminDetail 管理员视角的站内信详情（包含统计信息）
type InternalMessageAdminDetail struct {
	ID              string            `json:"id"`              // 消息 ID（UUID 字符串）
	Title           string            `json:"title"`           // 消息标题
	Content         string            `json:"content"`         // 消息内容
	NotifyType      string            `json:"notifyType"`      // 通知类型
	ReceiveType     string            `json:"receiveType"`     // 接收对象类型
	SenderID        string            `json:"senderId"`        // 发送者 ID
	SenderRole      string            `json:"senderRole"`      // 发送者角色
	TotalSent       int64             `json:"totalSent"`       // 发送总数
	TotalRead       int64             `json:"totalRead"`       // 已读数量
	TotalUnread     int64             `json:"totalUnread"`     // 未读数量
	ReceiverUserIds []string          `json:"receiverUserIds"` // 接收用户 ID 列表（采样）
	CreatedAt       string            `json:"createdAt"`       // 创建时间
	ExtraData       map[string]string `json:"extraData"`       // 扩展数据
}

// ToInternalMessageAdminDetail 将 pb.InternalMessageAdminDetail 转换为 InternalMessageAdminDetail
func ToInternalMessageAdminDetail(pbDetail *pb.InternalMessageAdminDetail) *InternalMessageAdminDetail {
	if pbDetail == nil {
		return nil
	}
	return &InternalMessageAdminDetail{
		ID:              pbDetail.Id,
		Title:           pbDetail.Title,
		Content:         pbDetail.Content,
		NotifyType:      pbDetail.NotifyType,
		ReceiveType:     pbDetail.ReceiveType,
		SenderID:        pbDetail.SenderId,
		SenderRole:      pbDetail.SenderRole,
		TotalSent:       pbDetail.TotalSent,
		TotalRead:       pbDetail.TotalRead,
		TotalUnread:     pbDetail.TotalUnread,
		ReceiverUserIds: pbDetail.ReceiverUserIds,
		CreatedAt:       utils.UnixToStr(pbDetail.CreatedAt),
		ExtraData:       pbDetail.ExtraData,
	}
}

// InternalMessageSummary 管理员视角的站内信摘要（用于列表）
type InternalMessageSummary struct {
	ID          string `json:"id"`          // 消息 ID（UUID 字符串）
	Title       string `json:"title"`       // 消息标题
	Content     string `json:"content"`     // 消息内容
	NotifyType  string `json:"notifyType"`  // 通知类型
	ReceiveType string `json:"receiveType"` // 接收对象类型
	SenderID    string `json:"senderId"`    // 发送者 ID
	SenderRole  string `json:"senderRole"`  // 发送者角色
	TotalSent   int64  `json:"totalSent"`   // 发送总数
	TotalRead   int64  `json:"totalRead"`   // 已读数量
	TotalUnread int64  `json:"totalUnread"` // 未读数量
	CreatedAt   string `json:"createdAt"`   // 创建时间
}

// ToInternalMessageSummary 将 pb.InternalMessageSummary 转换为 InternalMessageSummary
func ToInternalMessageSummary(pbMsg *pb.InternalMessageSummary) *InternalMessageSummary {
	if pbMsg == nil {
		return nil
	}
	return &InternalMessageSummary{
		ID:          pbMsg.Id,
		Title:       pbMsg.Title,
		Content:     pbMsg.Content,
		NotifyType:  pbMsg.NotifyType,
		ReceiveType: pbMsg.ReceiveType,
		SenderID:    pbMsg.SenderId,
		SenderRole:  pbMsg.SenderRole,
		TotalSent:   pbMsg.TotalSent,
		TotalRead:   pbMsg.TotalRead,
		TotalUnread: pbMsg.TotalUnread,
		CreatedAt:   utils.UnixToStr(pbMsg.CreatedAt),
	}
}

// ToInternalMessageSummaryList 将 pb.InternalMessageSummary 列表转换为 InternalMessageSummary 列表
func ToInternalMessageSummaryList(pbMsgs []*pb.InternalMessageSummary) []*InternalMessageSummary {
	if len(pbMsgs) == 0 {
		return nil
	}
	result := make([]*InternalMessageSummary, 0, len(pbMsgs))
	for _, msg := range pbMsgs {
		result = append(result, ToInternalMessageSummary(msg))
	}
	return result
}

// ToCustomerService 将 pb.CustomerService 转换为 CustomerService
func ToCustomerService(pbCS *pb.CustomerService) *CustomerService {
	if pbCS == nil {
		return nil
	}
	return &CustomerService{
		ID:          pbCS.Id,
		Name:        pbCS.Name,
		Type:        pbCS.Type,
		TelegramURL: pbCS.TelegramUrl,
		Description: pbCS.Description,
		Status:      pbCS.Status,
		CreatedAt:   utils.UnixToStr(pbCS.CreatedAt),
		UpdatedAt:   utils.UnixToStr(pbCS.UpdatedAt),
		MetaData:    pbCS.MetaData,
	}
}

// ToCustomerServiceList 将 pb.CustomerService 列表转换为 CustomerService 列表
func ToCustomerServiceList(pbCSList []*pb.CustomerService) []*CustomerService {
	if len(pbCSList) == 0 {
		return nil
	}
	result := make([]*CustomerService, 0, len(pbCSList))
	for _, cs := range pbCSList {
		result = append(result, ToCustomerService(cs))
	}
	return result
}

// ============ 公告管理相关 ============

// PublishedBulletin 已发布公告（用户端列表项）
// 仅包含用户需要展示的字段，隐藏管理员专用字段
type PublishedBulletin struct {
	ID            string `json:"id"`            // 公告 ID
	Title         string `json:"title"`         // 公告标题
	Summary       string `json:"summary"`       // 公告摘要
	CoverImage    string `json:"-"`             // 封面图片对象 key（原始值，不返回给前端）
	CoverImageURL string `json:"coverImageUrl"` // 封面图片签名 URL（1 小时有效）
	IsPopup       bool   `json:"isPopup"`       // 是否弹窗展示
	StartAt       string `json:"startAt"`       // 开始展示时间
	EndAt         string `json:"endAt"`         // 结束展示时间
	PublishedAt   string `json:"publishedAt"`   // 发布时间
}

// Bulletin 公告信息（列表项 - 管理员用）
type Bulletin struct {
	ID            string `json:"id"`            // 公告 ID
	Title         string `json:"title"`         // 公告标题
	Summary       string `json:"summary"`       // 公告摘要
	CoverImage    string `json:"coverImage"`    // 封面图片对象 key（原始值）
	CoverImageURL string `json:"coverImageUrl"` // 封面图片签名 URL（1 小时有效）
	IsPublished   bool   `json:"isPublished"`   // 是否发布
	IsPopup       bool   `json:"isPopup"`       // 是否弹窗展示
	Priority      int32  `json:"priority"`      // 优先级
	ViewCount     int64  `json:"viewCount"`     // 浏览次数
	PublishedAt   string `json:"publishedAt"`   // 发布时间
	StartAt       string `json:"startAt"`       // 开始展示时间
	EndAt         string `json:"endAt"`         // 结束展示时间
	Author        string `json:"author"`        // 作者
	TargetType    string `json:"targetType"`    // 目标用户类型
	CreatedAt     string `json:"createdAt"`     // 创建时间
	UpdatedAt     string `json:"updatedAt"`     // 更新时间
}

// BulletinDetail 公告详情（包含完整内容）
type BulletinDetail struct {
	ID            string            `json:"id"`            // 公告 ID
	Title         string            `json:"title"`         // 公告标题
	Content       string            `json:"content"`       // 公告内容（富文本 HTML）
	Summary       string            `json:"summary"`       // 公告摘要
	CoverImage    string            `json:"coverImage"`    // 封面图片对象 key（原始值）
	CoverImageURL string            `json:"coverImageUrl"` // 封面图片签名 URL（1 小时有效）
	IsPublished   bool              `json:"isPublished"`   // 是否发布
	IsPopup       bool              `json:"isPopup"`       // 是否弹窗展示
	Priority      int32             `json:"priority"`      // 优先级
	ViewCount     int64             `json:"viewCount"`     // 浏览次数
	PublishedAt   string            `json:"publishedAt"`   // 发布时间
	StartAt       string            `json:"startAt"`       // 开始展示时间
	EndAt         string            `json:"endAt"`         // 结束展示时间
	Author        string            `json:"author"`        // 作者
	TargetType    string            `json:"targetType"`    // 目标用户类型
	ExtraData     map[string]string `json:"extraData"`     // 扩展数据
	CreatedAt     string            `json:"createdAt"`     // 创建时间
	UpdatedAt     string            `json:"updatedAt"`     // 更新时间
}

// CreateBulletinRequest 创建公告请求
type CreateBulletinRequest struct {
	Title       string            `json:"title" binding:"required"`   // 公告标题（必填）
	Content     string            `json:"content" binding:"required"` // 公告内容（富文本 HTML，必填）
	Summary     string            `json:"summary"`                    // 公告摘要（可选）
	CoverImage  string            `json:"coverImage"`                 // 封面图片 URL（可选）
	IsPublished bool              `json:"isPublished"`                // 是否发布（默认 false）
	IsPopup     bool              `json:"isPopup"`                    // 是否弹窗展示（默认 false）
	Priority    int32             `json:"priority"`                   // 优先级（默认 0）
	StartAt     *string           `json:"startAt"`                    // 开始展示时间（时间戳，可选）
	EndAt       *string           `json:"endAt"`                      // 结束展示时间（时间戳，可选）
	Author      string            `json:"author"`                     // 作者（可选）
	TargetType  string            `json:"targetType"`                 // 目标用户类型（可选）
	ExtraData   map[string]string `json:"extraData"`                  // 扩展数据（可选）
}

// CreateBulletinParams 创建公告服务参数（复用 Request 结构体）
type CreateBulletinParams = CreateBulletinRequest

// UpdateBulletinRequest 更新公告请求
type UpdateBulletinRequest struct {
	ID          string            `json:"id" binding:"required"` // 公告 ID（必填）
	Title       string            `json:"title"`                 // 公告标题（可选）
	Content     string            `json:"content"`               // 公告内容（可选）
	Summary     string            `json:"summary"`               // 公告摘要（可选）
	CoverImage  string            `json:"coverImage"`            // 封面图片 URL（可选）
	IsPublished *bool             `json:"isPublished"`           // 是否发布（可选）
	IsPopup     *bool             `json:"isPopup"`               // 是否弹窗展示（可选）
	Priority    *int32            `json:"priority"`              // 优先级（可选）
	StartAt     *string           `json:"startAt"`               // 开始展示时间（可选）
	EndAt       *string           `json:"endAt"`                 // 结束展示时间（可选）
	Author      string            `json:"author"`                // 作者（可选）
	TargetType  string            `json:"targetType"`            // 目标用户类型（可选）
	ExtraData   map[string]string `json:"extraData"`             // 扩展数据（可选）
}

// UpdateBulletinParams 更新公告服务参数（复用 Request 结构体）
type UpdateBulletinParams = UpdateBulletinRequest

// DeleteBulletinRequest 删除公告请求
type DeleteBulletinRequest struct {
	ID string `json:"id" binding:"required"` // 公告 ID
}

// DeleteBulletinParams 删除公告服务参数（复用 Request 结构体）
type DeleteBulletinParams = DeleteBulletinRequest

// GetBulletinRequest 获取公告详情请求
type GetBulletinRequest struct {
	ID string `json:"id" form:"id" binding:"required"` // 公告 ID
}

// GetBulletinParams 获取公告服务参数（复用 Request 结构体）
type GetBulletinParams = GetBulletinRequest

// ListBulletinsRequest 查询公告列表请求（管理员接口）
type ListBulletinsRequest struct {
	ID          string `json:"id" form:"id"` // 按 ID 筛选（可选）
	Title       string `json:"title" form:"title"`
	IsPublished *bool  `json:"isPublished" form:"isPublished"` // 按发布状态筛选（可选）
	IsPopup     *bool  `json:"isPopup" form:"isPopup"`         // 按弹窗状态筛选（可选）
	TargetType  string `json:"targetType" form:"targetType"`   // 按目标类型筛选（可选）
	StartTime   string `json:"startTime" form:"startTime"`     // 开始展示时间
	EndTime     string `json:"endTime" form:"endTime"`         // 结束展示时间
	Page        int32  `json:"page" form:"page"`               // 页码
	PageSize    int32  `json:"pageSize" form:"pageSize"`       // 每页数量
}

// ListBulletinsParams 查询公告列表服务参数（复用 Request 结构体）
type ListBulletinsParams = ListBulletinsRequest

// ListPublishedBulletinsRequest 查询已发布的公告列表请求（用户端接口）
type ListPublishedBulletinsRequest struct {
	Title      string `json:"title" form:"title"`
	TargetType string `json:"targetType" form:"targetType"` // 按目标类型筛选（可选）
	StartTime  string `json:"startTime" form:"startTime"`   // 开始展示时间
	EndTime    string `json:"endTime" form:"endTime"`       // 结束展示时间
	IsPopup    *bool  `json:"isPopup" form:"isPopup"`       // 按弹窗状态筛选（可选）
	Page       int32  `json:"page" form:"page"`             // 页码
	PageSize   int32  `json:"pageSize" form:"pageSize"`     // 每页数量
}

// ListPublishedBulletinsParams 查询已发布公告列表服务参数（复用 Request 结构体）
type ListPublishedBulletinsParams = ListPublishedBulletinsRequest

// ToPublishedBulletin 将 pb.Bulletin 转换为 PublishedBulletin（用户端）
func ToPublishedBulletin(pbBulletin *pb.Bulletin) *PublishedBulletin {
	if pbBulletin == nil {
		return nil
	}

	return &PublishedBulletin{
		ID:            pbBulletin.Id,
		Title:         pbBulletin.Title,
		Summary:       pbBulletin.Summary,
		CoverImage:    pbBulletin.CoverImage,
		CoverImageURL: "",
		IsPopup:       pbBulletin.IsPopup,
		StartAt:       utils.UnixToStr(pbBulletin.StartAt),
		EndAt:         utils.UnixToStr(pbBulletin.EndAt),
		PublishedAt:   utils.UnixToStr(pbBulletin.PublishedAt),
	}
}

// ToPublishedBulletinList 将 pb.Bulletin 列表转换为 PublishedBulletin 列表（用户端）
func ToPublishedBulletinList(pbBulletins []*pb.Bulletin) []*PublishedBulletin {
	if len(pbBulletins) == 0 {
		return nil
	}
	result := make([]*PublishedBulletin, 0, len(pbBulletins))
	for _, b := range pbBulletins {
		result = append(result, ToPublishedBulletin(b))
	}
	return result
}

// EnrichPublishedBulletinCoverURL 为用户端公告生成封面签名 URL
func EnrichPublishedBulletinCoverURL(bulletin *PublishedBulletin) {
	if bulletin == nil || bulletin.CoverImage == "" {
		return
	}
	ctx := context.Background()
	signedURL, err := oss_minio.GetPresignedURL(ctx, bulletin.CoverImage, 1*time.Hour)
	if err == nil {
		bulletin.CoverImageURL = signedURL
	}
}

// EnrichPublishedBulletinListCoverURL 为用户端公告列表生成封面签名 URL
func EnrichPublishedBulletinListCoverURL(bulletins []*PublishedBulletin) {
	for _, b := range bulletins {
		EnrichPublishedBulletinCoverURL(b)
	}
}

// ToBulletin 将 pb.Bulletin 转换为 Bulletin（纯数据映射）
func ToBulletin(pbBulletin *pb.Bulletin) *Bulletin {
	if pbBulletin == nil {
		return nil
	}

	return &Bulletin{
		ID:            pbBulletin.Id,
		Title:         pbBulletin.Title,
		Summary:       pbBulletin.Summary,
		CoverImage:    pbBulletin.CoverImage,
		CoverImageURL: "",
		IsPublished:   pbBulletin.IsPublished,
		IsPopup:       pbBulletin.IsPopup,
		Priority:      pbBulletin.Priority,
		ViewCount:     pbBulletin.ViewCount,
		PublishedAt:   utils.UnixToStr(pbBulletin.PublishedAt),
		StartAt:       utils.UnixToStr(pbBulletin.StartAt),
		EndAt:         utils.UnixToStr(pbBulletin.EndAt),
		Author:        pbBulletin.Author,
		TargetType:    pbBulletin.TargetType,
		CreatedAt:     utils.UnixToStr(pbBulletin.CreatedAt),
		UpdatedAt:     utils.UnixToStr(pbBulletin.UpdatedAt),
	}
}

// EnrichBulletinCoverURL 为公告生成封面签名 URL（需在 handler 层调用）
func EnrichBulletinCoverURL(bulletin *Bulletin) {
	if bulletin == nil || bulletin.CoverImage == "" {
		return
	}
	ctx := context.Background()
	signedURL, err := oss_minio.GetPresignedURL(ctx, bulletin.CoverImage, 1*time.Hour)
	if err == nil {
		bulletin.CoverImageURL = signedURL
	}
}

// ToBulletinList 将 pb.Bulletin 列表转换为 Bulletin 列表
func ToBulletinList(pbBulletins []*pb.Bulletin) []*Bulletin {
	if len(pbBulletins) == 0 {
		return nil
	}
	result := make([]*Bulletin, 0, len(pbBulletins))
	for _, b := range pbBulletins {
		result = append(result, ToBulletin(b))
	}
	return result
}

// EnrichBulletinListCoverURL 为公告列表生成封面签名 URL
func EnrichBulletinListCoverURL(bulletins []*Bulletin) {
	for _, b := range bulletins {
		EnrichBulletinCoverURL(b)
	}
}

// ToBulletinDetail 将 pb.BulletinDetail 转换为 BulletinDetail（纯数据映射）
func ToBulletinDetail(pbBulletin *pb.BulletinDetail) *BulletinDetail {
	if pbBulletin == nil {
		return nil
	}

	return &BulletinDetail{
		ID:            pbBulletin.Id,
		Title:         pbBulletin.Title,
		Content:       pbBulletin.Content,
		Summary:       pbBulletin.Summary,
		CoverImage:    pbBulletin.CoverImage,
		CoverImageURL: "",
		IsPublished:   pbBulletin.IsPublished,
		IsPopup:       pbBulletin.IsPopup,
		Priority:      pbBulletin.Priority,
		ViewCount:     pbBulletin.ViewCount,
		PublishedAt:   utils.UnixToStr(pbBulletin.PublishedAt),
		StartAt:       utils.UnixToStr(pbBulletin.StartAt),
		EndAt:         utils.UnixToStr(pbBulletin.EndAt),
		Author:        pbBulletin.Author,
		TargetType:    pbBulletin.TargetType,
		ExtraData:     pbBulletin.ExtraData,
		CreatedAt:     utils.UnixToStr(pbBulletin.CreatedAt),
		UpdatedAt:     utils.UnixToStr(pbBulletin.UpdatedAt),
	}
}

// EnrichBulletinDetailCoverURL 为公告详情生成封面签名 URL
func EnrichBulletinDetailCoverURL(detail *BulletinDetail) {
	if detail == nil || detail.CoverImage == "" {
		return
	}
	ctx := context.Background()
	signedURL, err := oss_minio.GetPresignedURL(ctx, detail.CoverImage, 1*time.Hour)
	if err == nil {
		detail.CoverImageURL = signedURL
	}
}
