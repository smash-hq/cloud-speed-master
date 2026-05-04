package handler

import (
	"context"

	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"
)

// ========== 客服管理服务 ==========

// CreateCustomerService 创建客服地址
func (s *Notify) CreateCustomerService(ctx context.Context, req *pb.CreateCustomerServiceRequest) (*pb.CreateCustomerServiceResponse, error) {
	log.GetLogger().Info("CreateCustomer request",
		zap.String("name", req.Name),
		zap.String("telegram_url", req.TelegramUrl))

	cs, err := s.customerService.CreateCustomer(ctx, req)
	if err != nil {
		log.GetLogger().Error("CreateCustomer failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Customer service created",
		zap.String("id", cs.Id),
		zap.String("name", cs.Name))

	return &pb.CreateCustomerServiceResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// UpdateCustomerService 更新客服地址
func (s *Notify) UpdateCustomerService(ctx context.Context, req *pb.UpdateCustomerServiceRequest) (*pb.UpdateCustomerServiceResponse, error) {
	log.GetLogger().Info("UpdateCustomer request",
		zap.String("id", req.Id))

	cs, err := s.customerService.UpdateCustomer(ctx, req)
	if err != nil {
		log.GetLogger().Error("UpdateCustomer failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Customer service updated",
		zap.String("id", cs.Id),
		zap.String("name", cs.Name))

	return &pb.UpdateCustomerServiceResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// DeleteCustomerService 删除客服地址
func (s *Notify) DeleteCustomerService(ctx context.Context, req *pb.DeleteCustomerServiceRequest) (*pb.DeleteCustomerServiceResponse, error) {
	log.GetLogger().Info("DeleteCustomer request",
		zap.String("id", req.Id))

	err := s.customerService.DeleteCustomer(ctx, req)
	if err != nil {
		log.GetLogger().Error("DeleteCustomer failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Customer service deleted",
		zap.String("id", req.Id))

	return &pb.DeleteCustomerServiceResponse{
		Header: newHeader(ctx),
	}, nil
}

// GetCustomerService 获取客服地址
func (s *Notify) GetCustomerService(ctx context.Context, req *pb.GetCustomerServiceRequest) (*pb.GetCustomerServiceResponse, error) {
	log.GetLogger().Info("GetCustomer request",
		zap.String("id", req.Id))

	cs, err := s.customerService.GetCustomer(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetCustomer failed", zap.Error(err))
		return nil, err
	}

	return &pb.GetCustomerServiceResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// ListCustomerServices 列出客服地址
func (s *Notify) ListCustomerServices(ctx context.Context, req *pb.ListCustomerServicesRequest) (*pb.ListCustomerServicesResponse, error) {
	log.GetLogger().Info("ListCustomer request",
		zap.String("status", req.Status),
		zap.String("name", req.Name),
		zap.String("type", req.Type))

	css, total, err := s.customerService.ListCustomer(ctx, req)
	if err != nil {
		log.GetLogger().Error("ListCustomer failed", zap.Error(err))
		return nil, err
	}

	// 计算分页
	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize))
	}

	return &pb.ListCustomerServicesResponse{
		Header:           newHeader(ctx),
		CustomerServices: css,
		Pagination: &pb.PaginationResponse{
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// UpdateCustomerServiceStatus 更新客服状态
func (s *Notify) UpdateCustomerServiceStatus(ctx context.Context, req *pb.UpdateCustomerServiceStatusRequest) (*pb.UpdateCustomerServiceStatusResponse, error) {
	log.GetLogger().Info("UpdateCustomerStatus request",
		zap.String("id", req.Id),
		zap.String("status", req.Status))

	cs, err := s.customerService.UpdateCustomerStatus(ctx, req)
	if err != nil {
		log.GetLogger().Error("UpdateCustomerStatus failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Customer service status updated",
		zap.String("id", cs.Id),
		zap.String("status", cs.Status))

	return &pb.UpdateCustomerServiceStatusResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// GetRandomAvailableCustomerService 随机获取可用客服地址
func (s *Notify) GetRandomAvailableCustomerService(ctx context.Context, req *pb.GetRandomAvailableCustomerServiceRequest) (*pb.GetRandomAvailableCustomerServiceResponse, error) {
	log.GetLogger().Info("GetRandomAvailableService request")

	cs, err := s.customerService.GetRandomAvailableService(ctx)
	if err != nil {
		log.GetLogger().Error("GetRandomAvailableService failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Random available customer service found",
		zap.String("id", cs.Id),
		zap.String("name", cs.Name),
		zap.String("telegram_url", cs.TelegramUrl))

	return &pb.GetRandomAvailableCustomerServiceResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// GetRandomAvailableSystemBot 随机获取可用系统机器人
func (s *Notify) GetRandomAvailableSystemBot(ctx context.Context, req *pb.GetRandomAvailableSystemBotRequest) (*pb.GetRandomAvailableSystemBotResponse, error) {
	log.GetLogger().Info("GetRandomAvailableSystemBot request")

	cs, err := s.customerService.GetRandomAvailableSystemBot(ctx)
	if err != nil {
		log.GetLogger().Error("GetRandomAvailableSystemBot failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Random available system bot found",
		zap.String("id", cs.Id),
		zap.String("name", cs.Name),
		zap.String("telegram_url", cs.TelegramUrl))

	return &pb.GetRandomAvailableSystemBotResponse{
		Header:          newHeader(ctx),
		CustomerService: cs,
	}, nil
}

// SendSystemMsg 发送系统消息（通过系统机器人发送告警，异步）
func (s *Notify) SendSystemMsg(ctx context.Context, req *pb.SendSystemMsgRequest) (*pb.SendSystemMsgResponse, error) {
	log.GetLogger().Info("SendSystemMsg request",
		zap.String("message", req.Message),
		zap.String("template_type", req.TemplateType))

	taskID, err := s.customerService.SendSystemMsg(ctx, req)
	if err != nil {
		log.GetLogger().Error("SendSystemMsg failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("System message task queued",
		zap.String("task_id", taskID),
		zap.String("template_type", req.TemplateType))

	return &pb.SendSystemMsgResponse{
		Header: newHeader(ctx),
		TaskId: taskID,
	}, nil
}
