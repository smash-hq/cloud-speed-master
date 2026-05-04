package service

import (
	"context"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/utils"
	"fmt"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/dto"
)

// NotifyService 通知服务
type NotifyService struct {
	timeout time.Duration
}

// NewNotifyService 创建通知服务
func NewNotifyService() *NotifyService {
	return &NotifyService{
		timeout: 15 * time.Second,
	}
}

func (s *NotifyService) getClients() *client.Clients { return client.GetClients() }
func (s *NotifyService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, s.timeout)
}

// SendSms 发送短信
func (s *NotifyService) SendSms(ctx context.Context, params dto.SendSmsRequest) (string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	var pbType pb.SmsType
	switch params.Type {
	case "verifyCode":
		pbType = pb.SmsType_SMS_TYPE_VERIFY_CODE
	case "notify":
		pbType = pb.SmsType_SMS_TYPE_NOTIFY
	case "marketing":
		pbType = pb.SmsType_SMS_TYPE_MARKETING
	default:
		return "", errorx.New(errorx.CodeInvalidParam, "无效的短信类型")
	}

	pbParams := make(map[string]string)
	if params.Code != "" {
		pbParams["code"] = params.Code
	}
	if params.Content != "" {
		pbParams["content"] = params.Content
	}

	resp, err := s.getClients().NotifyService.SendSms(ctx, &pb.SendSmsRequest{
		UserId: params.UserID,
		Phone:  params.Phone,
		Type:   pbType,
		Params: pbParams,
	})
	if err != nil {
		return "", err
	}
	return resp.MessageId, nil
}

// SendEmail 发送邮件
func (s *NotifyService) SendEmail(ctx context.Context, params dto.SendEmailRequest) (string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.SendEmail(ctx, &pb.SendEmailRequest{
		UserId:       params.UserID,
		Email:        params.Email,
		TemplateType: string(params.TemplateType),
		Lang:         params.Lang,
		Variables:    params.Variables,
	})
	if err != nil {
		return "", err
	}
	return resp.MessageId, nil
}

// BatchSendInternalMessage 批量发送站内信（只有 system 角色）
func (s *NotifyService) BatchSendInternalMessage(ctx context.Context, params dto.BatchSendInternalMessageRequest) (*pb.BatchSendInternalMessageResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	// 在 gateway 层解析 target_type 并获取用户 ID 列表
	p := dto.BatchSendParams{
		ReceiveType:    params.ReceiveType,
		UserIDs:        params.UserIDs,
		GroupID:        params.GroupID,
		VendorID:       params.VendorID,
		VendorType:     params.VendorType,
		CloudAccountID: params.CloudAccountID,
	}
	targetUserIDs, err := s.resolveTargetUserIDs(ctx, p)
	if err != nil {
		return nil, err
	}

	resp, err := s.getClients().NotifyService.BatchSendInternalMessage(ctx, &pb.BatchSendInternalMessageRequest{
		UserIds:     targetUserIDs,
		Title:       params.Title,
		Content:     params.Content,
		NotifyType:  params.NotifyType.String(),
		ReceiveType: params.ReceiveType.String(),
		SenderId:    params.SenderID,
		SenderRole:  enums.RoleTypeSystem.String(),
		ExtraData:   params.ExtraData,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// resolveTargetUserIDs 根据 target_type 解析目标用户 ID 列表
func (s *NotifyService) resolveTargetUserIDs(ctx context.Context, params dto.BatchSendParams) ([]string, error) {
	switch params.ReceiveType {
	case enums.InternalMessageReceiveUsers:
		// 直接使用指定的用户 ID 列表
		if len(params.UserIDs) == 0 {
			return nil, fmt.Errorf("target_type=user 时，user_ids 不能为空")
		}
		return params.UserIDs, nil

	case enums.InternalMessageReceiveGroup, enums.InternalMessageReceiveAll:
		in := &pb.ListUserIdsRequest{}
		if params.GroupID != "" {
			in.GroupId = params.GroupID
		}
		users, err := s.getClients().UserService.ListUserIds(ctx, in)
		if err != nil {
			return nil, err
		}
		return users.UserIds, nil
	case enums.InternalMessageReceiveVendor:
		if params.VendorType == "" {
			return nil, fmt.Errorf("target type=vendor 时，vendor type 不能为空")
		}
		userIDs, err := s.getClients().ResourceService.ListUserIdsByVendor(ctx, &pb.ListUserIdsByVendorRequest{
			VendorType: params.VendorType.String(),
		})
		if err != nil {
			return nil, err
		}
		return userIDs.UserIds, nil
	case enums.InternalMessageReceiveCloudAccount:
		if params.CloudAccountID == "" {
			return nil, fmt.Errorf("target_type=cloud_account 时，cloud_account_id 不能为空")
		}
		userIDs, err := s.getClients().ResourceService.ListUserIdsByAccountId(ctx, &pb.ListUserIdsByAccountIdRequest{
			AccountId: params.CloudAccountID,
		})
		if err != nil {
			return nil, err
		}
		return userIDs.UserIds, nil

	default:
		return nil, fmt.Errorf("不支持的 target_type: %s", params.ReceiveType)
	}
}

// ListInternalMessages 列出站内信
func (s *NotifyService) ListInternalMessages(ctx context.Context, params dto.ListInternalMessagesRequest) ([]*pb.InternalMessage, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListInternalMessagesRequest{
		UserId:     params.UserID,
		NotifyType: params.Type,
		OnlyUnread: params.OnlyUnread,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}
	// 处理时间范围筛选
	if params.StartTime != "" {
		st, err := utils.ParseDateToUnix(params.StartTime)
		if err != nil {
			return nil, 0, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartTime = st
	}
	if params.EndTime != "" {
		et, err := utils.ParseDateToUnix(params.EndTime)
		if err != nil {
			return nil, 0, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndTime = et
	}
	if params.Title != "" {
		req.Title = params.Title
	}
	resp, err := s.getClients().NotifyService.ListInternalMessages(ctx, req)

	if err != nil {
		return nil, 0, err
	}
	return resp.Messages, resp.Pagination.Total, nil
}

// GetInternalMessage 获取单个通知详情
func (s *NotifyService) GetInternalMessage(ctx context.Context, params dto.GetInternalMessageRequest) (*pb.GetInternalMessageResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetInternalMessage(ctx, &pb.GetInternalMessageRequest{
		MessageId: params.MessageID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UserMarkAsRead 批量标记站内信为已读
func (s *NotifyService) UserMarkAsRead(ctx context.Context, params dto.UserMarkAsReadRequest) (int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.UserMarkAsRead(ctx, &pb.UserMarkAsReadRequest{
		UserId:     params.UserID,
		MessageIds: params.MessageIds,
	})
	if err != nil {
		return 0, err
	}
	return resp.MarkedCount, nil
}

// GetInternalMessageByUserMessage 根据 user_id 和 user_message_id 获取站内信详情
func (s *NotifyService) GetInternalMessageByUserMessage(ctx context.Context, params dto.GetInternalMessageByUserMessageRequest) (*pb.InternalMessageDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetInternalMessageByUserMessage(ctx, &pb.GetInternalMessageByUserMessageRequest{
		UserId:        params.UserID,
		UserMessageId: params.UserMessageID,
	})
	if err != nil {
		return nil, err
	}
	return resp.Detail, nil
}

// GetMessageReceivers 根据消息 ID 获取接收用户列表
func (s *NotifyService) GetMessageReceivers(ctx context.Context, params dto.GetMessageReceiversRequest) (*pb.GetMessageReceiversResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetMessageReceivers(ctx, &pb.GetMessageReceiversRequest{
		MessageId: params.MessageID,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ListAllInternalMessages 查询全部站内信（管理员接口）
func (s *NotifyService) ListAllInternalMessages(ctx context.Context, params dto.ListAllInternalMessagesRequest) (*pb.ListAllInternalMessagesResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListAllInternalMessagesRequest{
		Title:       params.Title,
		NotifyType:  params.NotifyType,
		ReceiveType: params.ReceiveType,
		SenderRole:  params.SenderRole,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}
	// 处理时间范围筛选
	if params.StartTime != "" {
		st, err := utils.ParseDateToUnix(params.StartTime)
		if err != nil {
			return nil, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartTime = st
	}
	if params.EndTime != "" {
		et, err := utils.ParseDateToUnix(params.EndTime)
		if err != nil {
			return nil, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndTime = et
	}
	resp, err := s.getClients().NotifyService.ListAllInternalMessages(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetUserMessageStats 获取用户的站内信统计信息
func (s *NotifyService) GetUserMessageStats(ctx context.Context, params dto.GetUserMessageStatsRequest) (*pb.GetUserMessageStatsResponse, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetUserMessageStats(ctx, &pb.GetUserMessageStatsRequest{
		UserId: params.UserID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ========== 客服管理相关方法 ==========

// CreateCustomerService 创建客服地址
func (s *NotifyService) CreateCustomerService(ctx context.Context, params dto.CreateCustomerServiceRequest) (*pb.CustomerService, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.CreateCustomerService(ctx, &pb.CreateCustomerServiceRequest{
		Name:        params.Name,
		Type:        params.Type,
		TelegramUrl: params.TelegramURL,
		Description: params.Description,
		Status:      params.Status,
		MetaData:    params.MetaData,
	})
	if err != nil {
		return nil, err
	}
	return resp.CustomerService, nil
}

// UpdateCustomerService 更新客服地址
func (s *NotifyService) UpdateCustomerService(ctx context.Context, params dto.UpdateCustomerServiceRequest) (*pb.CustomerService, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.UpdateCustomerService(ctx, &pb.UpdateCustomerServiceRequest{
		Id:          params.ID,
		Name:        params.Name,
		TelegramUrl: params.TelegramURL,
		Description: params.Description,
		MetaData:    params.MetaData,
	})
	if err != nil {
		return nil, err
	}
	return resp.CustomerService, nil
}

// DeleteCustomerService 删除客服地址
func (s *NotifyService) DeleteCustomerService(ctx context.Context, params dto.DeleteCustomerServiceRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().NotifyService.DeleteCustomerService(ctx, &pb.DeleteCustomerServiceRequest{
		Id: params.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

// GetCustomerService 获取客服地址
func (s *NotifyService) GetCustomerService(ctx context.Context, params dto.GetCustomerServiceRequest) (*pb.CustomerService, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetCustomerService(ctx, &pb.GetCustomerServiceRequest{
		Id: params.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp.CustomerService, nil
}

// ListCustomerServices 列出客服地址
func (s *NotifyService) ListCustomerServices(ctx context.Context, params dto.ListCustomerServicesRequest) ([]*pb.CustomerService, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.ListCustomerServices(ctx, &pb.ListCustomerServicesRequest{
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
		Type:   params.Type.String(),
		Status: params.Status,
		Name:   params.Name,
	})
	if err != nil {
		return nil, 0, err
	}
	return resp.CustomerServices, resp.Pagination.Total, nil
}

// UpdateCustomerServiceStatus 更新客服状态
func (s *NotifyService) UpdateCustomerServiceStatus(ctx context.Context, params dto.UpdateCustomerServiceStatusRequest) (*pb.CustomerService, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.UpdateCustomerServiceStatus(ctx, &pb.UpdateCustomerServiceStatusRequest{
		Id:     params.ID,
		Status: params.Status.String(),
	})
	if err != nil {
		return nil, err
	}
	return resp.CustomerService, nil
}

// GetRandomAvailableCustomerService 随机获取可用客服地址
func (s *NotifyService) GetRandomAvailableCustomerService(ctx context.Context) (*pb.CustomerService, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetRandomAvailableCustomerService(ctx, &pb.GetRandomAvailableCustomerServiceRequest{})
	if err != nil {
		return nil, err
	}
	return resp.CustomerService, nil
}

// SendSystemMsg 发送系统消息（通过系统机器人或客服机器人发送）
func (s *NotifyService) SendSystemMsg(ctx context.Context, params dto.SendSystemMsgRequest) (string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.SendSystemMsg(ctx, &pb.SendSystemMsgRequest{
		Message:      params.Message,
		TemplateType: params.TemplateType.String(),
		Variables:    params.Variables,
		Type:         params.Type,
		BotId:        params.BotId,
	})
	if err != nil {
		return "", err
	}
	return resp.TaskId, nil
}

// ========== 公告管理相关方法 ==========

// CreateBulletin 创建公告
func (s *NotifyService) CreateBulletin(ctx context.Context, params dto.CreateBulletinRequest) (*pb.BulletinDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.CreateBulletinRequest{
		Title:       params.Title,
		Content:     params.Content,
		Summary:     params.Summary,
		CoverImage:  params.CoverImage,
		IsPublished: params.IsPublished,
		IsPopup:     params.IsPopup,
		Priority:    params.Priority,
		Author:      params.Author,
		TargetType:  params.TargetType,
		ExtraData:   params.ExtraData,
	}

	// 处理时间字段
	if params.StartAt != nil && *params.StartAt != "" {
		start, err := utils.ParseDateToUnix(*params.StartAt)
		if err != nil {
			return nil, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartAt = start
	}
	if params.EndAt != nil && *params.EndAt != "" {
		endAt, err := utils.ParseDateToUnix(*params.EndAt)
		if err != nil {
			return nil, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndAt = endAt
	}
	resp, err := s.getClients().NotifyService.CreateBulletin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Bulletin, nil
}

// UpdateBulletin 更新公告
func (s *NotifyService) UpdateBulletin(ctx context.Context, params dto.UpdateBulletinRequest) (*pb.BulletinDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.UpdateBulletinRequest{
		Id:         params.ID,
		Title:      params.Title,
		Content:    params.Content,
		Summary:    params.Summary,
		CoverImage: params.CoverImage,
		Author:     params.Author,
		TargetType: params.TargetType,
		ExtraData:  params.ExtraData,
	}

	// 处理可选字段
	if params.IsPublished != nil {
		req.IsPublished = params.IsPublished
	}
	if params.IsPopup != nil {
		req.IsPopup = params.IsPopup
	}
	if params.Priority != nil {
		req.Priority = params.Priority
	}

	// 处理时间字段
	if params.StartAt != nil && *params.StartAt != "" {
		start, err := utils.ParseDateToUnix(*params.StartAt)
		if err != nil {
			return nil, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartAt = start
	}
	if params.EndAt != nil && *params.EndAt != "" {
		endAt, err := utils.ParseDateToUnix(*params.EndAt)
		if err != nil {
			return nil, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndAt = endAt
	}

	resp, err := s.getClients().NotifyService.UpdateBulletin(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Bulletin, nil
}

// DeleteBulletin 删除公告
func (s *NotifyService) DeleteBulletin(ctx context.Context, params dto.DeleteBulletinRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().NotifyService.DeleteBulletin(ctx, &pb.DeleteBulletinRequest{
		Id: params.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

// GetBulletin 获取公告详情
func (s *NotifyService) GetBulletin(ctx context.Context, params dto.GetBulletinRequest) (*pb.BulletinDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetBulletin(ctx, &pb.GetBulletinRequest{
		Id: params.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp.Bulletin, nil
}

// ListBulletins 查询公告列表（管理员接口）
func (s *NotifyService) ListBulletins(ctx context.Context, params dto.ListBulletinsRequest) ([]*pb.Bulletin, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListBulletinsRequest{
		Id:         params.ID,
		TargetType: params.TargetType,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}

	// 处理可选过滤条件
	if params.IsPublished != nil {
		req.IsPublished = params.IsPublished
	}
	if params.IsPopup != nil {
		req.IsPopup = params.IsPopup
	}
	// 处理时间范围筛选
	if params.StartTime != "" {
		st, err := utils.ParseDateToUnix(params.StartTime)
		if err != nil {
			return nil, 0, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartTime = st
	}
	if params.EndTime != "" {
		et, err := utils.ParseDateToUnix(params.EndTime)
		if err != nil {
			return nil, 0, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndTime = et
	}
	if params.Title != "" {
		req.Title = params.Title
	}

	resp, err := s.getClients().NotifyService.ListBulletins(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return resp.Bulletins, resp.Pagination.Total, nil
}

// ListPublishedBulletins 查询已发布的公告列表（用户端接口）
func (s *NotifyService) ListPublishedBulletins(ctx context.Context, params dto.ListPublishedBulletinsRequest) ([]*pb.Bulletin, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListPublishedBulletinsRequest{
		Title:      params.Title,
		TargetType: params.TargetType,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}

	// 处理时间范围筛选
	if params.StartTime != "" {
		st, err := utils.ParseDateToUnix(params.StartTime)
		if err != nil {
			return nil, 0, fmt.Errorf("开始时间格式错误: %w", err)
		}
		req.StartTime = st
	}
	if params.EndTime != "" {
		et, err := utils.ParseDateToUnix(params.EndTime)
		if err != nil {
			return nil, 0, fmt.Errorf("结束时间格式错误: %w", err)
		}
		req.EndTime = et
	}

	// 按弹窗状态筛选
	if params.IsPopup != nil {
		req.IsPopup = params.IsPopup
	}

	resp, err := s.getClients().NotifyService.ListPublishedBulletins(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return resp.Bulletins, resp.Pagination.Total, nil
}

// GetPopupBulletin 获取弹窗公告
func (s *NotifyService) GetPopupBulletin(ctx context.Context) (*pb.BulletinDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetPopupBulletin(ctx, &pb.GetPopupBulletinRequest{})
	if err != nil {
		return nil, err
	}
	return resp.Bulletin, nil
}

// ========== 邮件配置管理相关方法 ==========

// CreateEmailConfig 创建邮件配置
func (s *NotifyService) CreateEmailConfig(ctx context.Context, params dto.CreateEmailConfigRequest) (*pb.EmailConfig, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.CreateEmailConfig(ctx, &pb.CreateEmailConfigRequest{
		Name:        params.Name,
		HostUrl:     params.HostURL,
		SmtpServer:  params.SMTPServer,
		SmtpPort:    params.SMTPPort,
		SmtpUser:    params.SMTPUser,
		SmtpPass:    params.SMTPPass,
		EnableSsl:   params.EnableSSL,
		Enabled:     params.Enabled,
		Description: params.Description,
	})
	if err != nil {
		return nil, err
	}
	return resp.EmailConfig, nil
}

// UpdateEmailConfig 更新邮件配置
func (s *NotifyService) UpdateEmailConfig(ctx context.Context, params dto.UpdateEmailConfigRequest) (*pb.EmailConfig, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.UpdateEmailConfigRequest{
		Id:          params.ID,
		Name:        params.Name,
		HostUrl:     params.HostURL,
		SmtpServer:  params.SMTPServer,
		SmtpPort:    params.SMTPPort,
		SmtpUser:    params.SMTPUser,
		SmtpPass:    params.SMTPPass,
		Description: params.Description,
	}
	if params.EnableSSL != nil {
		req.EnableSsl = params.EnableSSL
	}
	if params.Enabled != nil {
		req.Enabled = params.Enabled
	}

	resp, err := s.getClients().NotifyService.UpdateEmailConfig(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.EmailConfig, nil
}

// DeleteEmailConfig 删除邮件配置
func (s *NotifyService) DeleteEmailConfig(ctx context.Context, params dto.DeleteEmailConfigRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().NotifyService.DeleteEmailConfig(ctx, &pb.DeleteEmailConfigRequest{
		Id: params.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

// GetEmailConfig 获取邮件配置详情
func (s *NotifyService) GetEmailConfig(ctx context.Context, params dto.GetEmailConfigRequest) (*pb.EmailConfig, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetEmailConfig(ctx, &pb.GetEmailConfigRequest{
		Id: params.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp.EmailConfig, nil
}

// ListEmailConfigs 查询邮件配置列表
func (s *NotifyService) ListEmailConfigs(ctx context.Context, params dto.ListEmailConfigsRequest) ([]*pb.EmailConfig, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListEmailConfigsRequest{
		Id:   params.ID,
		Name: params.Name,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}
	if params.Enabled != nil {
		req.Enabled = params.Enabled
	}

	resp, err := s.getClients().NotifyService.ListEmailConfigs(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return resp.EmailConfigs, resp.Pagination.Total, nil
}

// UpdateEmailConfigStatus 更新邮件配置状态
func (s *NotifyService) UpdateEmailConfigStatus(ctx context.Context, params dto.UpdateEmailConfigStatusRequest) (bool, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.UpdateEmailConfigStatus(ctx, &pb.UpdateEmailConfigStatusRequest{
		Id:      params.ID,
		Enabled: params.Enabled,
	})
	if err != nil {
		return false, err
	}
	return resp.Enabled, nil
}

// GetEmailSendRecord 获取发送记录详情
func (s *NotifyService) GetEmailSendRecord(ctx context.Context, params dto.GetEmailSendRecordRequest) (*pb.EmailSendRecord, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetEmailSendRecord(ctx, &pb.GetEmailSendRecordRequest{
		Id: params.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp.Record, nil
}

// ListEmailSendRecords 查询发送记录列表
func (s *NotifyService) ListEmailSendRecords(ctx context.Context, params dto.ListEmailSendRecordsRequest) ([]*pb.EmailSendRecord, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.ListEmailSendRecords(ctx, &pb.ListEmailSendRecordsRequest{
		UserId: params.UserID,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	})
	if err != nil {
		return nil, 0, err
	}
	return resp.Records, resp.Pagination.Total, nil
}

// ========== 模板管理相关方法 ==========

// CreateTemplate 创建通知模板
func (s *NotifyService) CreateTemplate(ctx context.Context, params dto.CreateTemplateRequest) (*pb.TemplateDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.CreateTemplate(ctx, &pb.CreateTemplateRequest{
		Name:        params.Name,
		Type:        string(params.Type),
		Channel:     string(params.Channel),
		Title:       params.Title,
		Content:     params.Content,
		Enabled:     params.Enabled,
		Lang:        params.Lang,
		Description: params.Description,
		ExtraData:   params.ExtraData,
	})
	if err != nil {
		return nil, err
	}
	return resp.Template, nil
}

// UpdateTemplate 更新通知模板
func (s *NotifyService) UpdateTemplate(ctx context.Context, params dto.UpdateTemplateRequest) (*pb.TemplateDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.UpdateTemplateRequest{
		Id:          params.ID,
		Name:        params.Name,
		Type:        params.Type,
		Channel:     params.Channel,
		Title:       params.Title,
		Content:     params.Content,
		Lang:        params.Lang,
		Description: params.Description,
		ExtraData:   params.ExtraData,
	}
	if params.Enabled != nil {
		req.Enabled = params.Enabled
	}

	resp, err := s.getClients().NotifyService.UpdateTemplate(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Template, nil
}

// DeleteTemplate 删除通知模板
func (s *NotifyService) DeleteTemplate(ctx context.Context, params dto.DeleteTemplateRequest) error {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	_, err := s.getClients().NotifyService.DeleteTemplate(ctx, &pb.DeleteTemplateRequest{
		Id: params.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

// GetTemplate 获取通知模板详情
func (s *NotifyService) GetTemplate(ctx context.Context, params dto.GetTemplateRequest) (*pb.TemplateDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetTemplate(ctx, &pb.GetTemplateRequest{
		Id: params.ID,
	})
	if err != nil {
		return nil, err
	}
	return resp.Template, nil
}

// ListTemplates 查询通知模板列表
func (s *NotifyService) ListTemplates(ctx context.Context, params dto.ListTemplatesRequest) ([]*pb.Template, int64, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.ListTemplatesRequest{
		Id:      params.ID,
		Type:    string(params.Type),
		Channel: string(params.Channel),
		Lang:    params.Lang,
		Name:    params.Name,
		Pagination: &pb.PaginationRequest{
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	}
	if params.Enabled != nil {
		req.Enabled = params.Enabled
	}

	resp, err := s.getClients().NotifyService.ListTemplates(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return resp.Templates, resp.Pagination.Total, nil
}

// SetTemplateStatus 设置通知模板状态
func (s *NotifyService) SetTemplateStatus(ctx context.Context, params dto.SetTemplateStatusRequest) (bool, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.SetTemplateStatus(ctx, &pb.SetTemplateStatusRequest{
		Id:      params.ID,
		Enabled: params.Enabled,
	})
	if err != nil {
		return false, err
	}
	return resp.Enabled, nil
}

// ToggleTemplateStatus 切换通知模板状态
func (s *NotifyService) ToggleTemplateStatus(ctx context.Context, params dto.ToggleTemplateStatusRequest) (bool, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.ToggleTemplateStatus(ctx, &pb.ToggleTemplateStatusRequest{
		Id: params.ID,
	})
	if err != nil {
		return false, err
	}
	return resp.Enabled, nil
}

// GetTemplateByTypeAndChannel 根据类型和渠道获取模板
func (s *NotifyService) GetTemplateByTypeAndChannel(ctx context.Context, params dto.GetTemplateByTypeAndChannelRequest) (*pb.TemplateDetail, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	resp, err := s.getClients().NotifyService.GetTemplateByTypeAndChannel(ctx, &pb.GetTemplateByTypeAndChannelRequest{
		Type:    string(params.Type),
		Channel: string(params.Channel),
		Lang:    params.Lang,
	})
	if err != nil {
		return nil, err
	}
	return resp.Template, nil
}

// RenderTemplate 渲染模板
func (s *NotifyService) RenderTemplate(ctx context.Context, params dto.RenderTemplateRequest) (string, string, error) {
	ctx, cancel := s.withTimeout(ctx)
	defer cancel()

	req := &pb.RenderTemplateRequest{
		Id:        params.ID,
		Variables: params.Variables,
	}

	resp, err := s.getClients().NotifyService.RenderTemplate(ctx, req)
	if err != nil {
		return "", "", err
	}
	return resp.Content, resp.Title, nil
}
