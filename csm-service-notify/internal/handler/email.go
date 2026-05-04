package handler

import (
	"context"
	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"
)

// SendEmail 发送邮件
func (s *Notify) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	log.GetLogger().Info("SendEmail request",
		zap.String("user_id", req.UserId),
		zap.String("email", req.Email),
		zap.String("template_type", req.TemplateType))

	messageID, err := s.email.SendEmail(ctx, req)
	if err != nil {
		log.GetLogger().Error("SendEmail failed", zap.Error(err))
		return nil, err
	}

	return &pb.SendEmailResponse{
		Header:    newHeader(ctx),
		MessageId: messageID,
	}, nil
}

// CreateEmailConfig 创建邮件配置
func (s *Notify) CreateEmailConfig(ctx context.Context, req *pb.CreateEmailConfigRequest) (*pb.CreateEmailConfigResponse, error) {
	log.GetLogger().Info("CreateEmailConfig request", zap.String("name", req.Name))

	cfg, err := s.email.CreateEmailConfig(ctx, req)
	if err != nil {
		log.GetLogger().Error("CreateEmailConfig failed", zap.Error(err))
		return nil, err
	}

	return &pb.CreateEmailConfigResponse{
		Header:      newHeader(ctx),
		EmailConfig: cfg,
	}, nil
}

// UpdateEmailConfig 更新邮件配置
func (s *Notify) UpdateEmailConfig(ctx context.Context, req *pb.UpdateEmailConfigRequest) (*pb.UpdateEmailConfigResponse, error) {
	log.GetLogger().Info("UpdateEmailConfig request", zap.String("id", req.Id))

	cfg, err := s.email.UpdateEmailConfig(ctx, req)
	if err != nil {
		log.GetLogger().Error("UpdateEmailConfig failed", zap.Error(err))
		return nil, err
	}

	return &pb.UpdateEmailConfigResponse{
		Header:      newHeader(ctx),
		EmailConfig: cfg,
	}, nil
}

// DeleteEmailConfig 删除邮件配置
func (s *Notify) DeleteEmailConfig(ctx context.Context, req *pb.DeleteEmailConfigRequest) (*pb.DeleteEmailConfigResponse, error) {
	log.GetLogger().Info("DeleteEmailConfig request", zap.String("id", req.Id))

	if err := s.email.DeleteEmailConfig(ctx, req); err != nil {
		log.GetLogger().Error("DeleteEmailConfig failed", zap.Error(err))
		return nil, err
	}

	return &pb.DeleteEmailConfigResponse{
		Header: newHeader(ctx),
	}, nil
}

// GetEmailConfig 获取邮件配置详情
func (s *Notify) GetEmailConfig(ctx context.Context, req *pb.GetEmailConfigRequest) (*pb.GetEmailConfigResponse, error) {
	log.GetLogger().Info("GetEmailConfig request", zap.String("id", req.Id))

	cfg, err := s.email.GetEmailConfig(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetEmailConfig failed", zap.Error(err))
		return nil, err
	}

	return &pb.GetEmailConfigResponse{
		Header:      newHeader(ctx),
		EmailConfig: cfg,
	}, nil
}

// ListEmailConfigs 查询邮件配置列表
func (s *Notify) ListEmailConfigs(ctx context.Context, req *pb.ListEmailConfigsRequest) (*pb.ListEmailConfigsResponse, error) {
	log.GetLogger().Info("ListEmailConfigs request")

	configs, total, err := s.email.ListEmailConfigs(ctx, req)
	if err != nil {
		log.GetLogger().Error("ListEmailConfigs failed", zap.Error(err))
		return nil, err
	}

	return &pb.ListEmailConfigsResponse{
		Header:       newHeader(ctx),
		EmailConfigs: configs,
		Pagination: &pb.PaginationResponse{
			Total:      total,
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			TotalPages: int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize)),
		},
	}, nil
}

// UpdateEmailConfigStatus 更新邮件配置状态
func (s *Notify) UpdateEmailConfigStatus(ctx context.Context, req *pb.UpdateEmailConfigStatusRequest) (*pb.UpdateEmailConfigStatusResponse, error) {
	log.GetLogger().Info("UpdateEmailConfigStatus request", zap.String("id", req.Id), zap.Bool("enabled", req.Enabled))

	enabled, err := s.email.UpdateEmailConfigStatus(ctx, req)
	if err != nil {
		log.GetLogger().Error("UpdateEmailConfigStatus failed", zap.Error(err))
		return nil, err
	}

	return &pb.UpdateEmailConfigStatusResponse{
		Header:  newHeader(ctx),
		Enabled: enabled,
	}, nil
}

// GetEmailSendRecord 获取发送记录详情
func (s *Notify) GetEmailSendRecord(ctx context.Context, req *pb.GetEmailSendRecordRequest) (*pb.GetEmailSendRecordResponse, error) {
	log.GetLogger().Info("GetEmailSendRecord request", zap.String("id", req.Id))

	record, err := s.email.GetEmailSendRecord(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetEmailSendRecord failed", zap.Error(err))
		return nil, err
	}

	return &pb.GetEmailSendRecordResponse{
		Header: newHeader(ctx),
		Record: record,
	}, nil
}

// ListEmailSendRecords 查询发送记录列表
func (s *Notify) ListEmailSendRecords(ctx context.Context, req *pb.ListEmailSendRecordsRequest) (*pb.ListEmailSendRecordsResponse, error) {
	log.GetLogger().Info("ListEmailSendRecords request", zap.String("user_id", req.UserId))

	records, total, err := s.email.ListEmailSendRecords(ctx, req)
	if err != nil {
		log.GetLogger().Error("ListEmailSendRecords failed", zap.Error(err))
		return nil, err
	}

	return &pb.ListEmailSendRecordsResponse{
		Header:  newHeader(ctx),
		Records: records,
		Pagination: &pb.PaginationResponse{
			Total:      total,
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			TotalPages: int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize)),
		},
	}, nil
}
