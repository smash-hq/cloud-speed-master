package handler

import (
	"context"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"

	"csm-protocol/pb"

	"go.uber.org/zap"
)

// BatchSendInternalMessage 批量发送站内信（只有 system 角色可以调用）
func (s *Notify) BatchSendInternalMessage(ctx context.Context, req *pb.BatchSendInternalMessageRequest) (*pb.BatchSendInternalMessageResponse, error) {
	log.GetLogger().Info("BatchSendInternalMessage request",
		zap.Int("user_count", len(req.UserIds)),
		zap.String("sender_id", req.SenderId),
		zap.String("sender_role", req.SenderRole))

	if req.SenderRole != enums.RoleTypeSystem.String() {
		log.GetLogger().Warn("BatchSendInternalMessage permission denied",
			zap.String("sender_role", req.SenderRole))
		return nil, errorx.ErrPermissionDenied
	}

	resp, err := s.internalMessage.BatchSendInternalMessage(ctx, req)
	if err != nil {
		log.GetLogger().Error("BatchSendInternalMessage failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Batch internal messages sent",
		zap.Int64("total_sent", resp.TotalSent),
		zap.String("message_id", resp.MessageId))

	return &pb.BatchSendInternalMessageResponse{
		Header:    newHeader(ctx),
		TotalSent: resp.TotalSent,
		MessageId: resp.MessageId,
	}, nil
}

// ListInternalMessages 根据 user_id 获取站内信列表
func (s *Notify) ListInternalMessages(ctx context.Context, req *pb.ListInternalMessagesRequest) (*pb.ListInternalMessagesResponse, error) {
	log.GetLogger().Info("ListInternalMessages request",
		zap.String("user_id", req.UserId),
		zap.String("notify_type", req.NotifyType),
		zap.Bool("only_unread", req.OnlyUnread))

	resp, err := s.internalMessage.ListInternalMessages(ctx, req)
	if err != nil {
		log.GetLogger().Error("ListInternalMessages failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Internal messages listed",
		zap.String("user_id", req.UserId),
		zap.Int("count", len(resp.Messages)))

	return &pb.ListInternalMessagesResponse{
		Header:     newHeader(ctx),
		Messages:   resp.Messages,
		Pagination: resp.Pagination,
	}, nil
}

// GetInternalMessage 获取单个站内信详情
func (s *Notify) GetInternalMessage(ctx context.Context, req *pb.GetInternalMessageRequest) (*pb.GetInternalMessageResponse, error) {
	log.GetLogger().Info("GetInternalMessage request",
		zap.String("message_id", req.MessageId))

	detail, err := s.internalMessage.GetInternalMessage(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetInternalMessage failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("Internal message details retrieved",
		zap.String("message_id", req.MessageId),
		zap.String("title", detail.Title))

	return &pb.GetInternalMessageResponse{
		Header: newHeader(ctx),
		Detail: detail,
	}, nil
}

// UserMarkAsRead 批量标记站内信为已读（支持单个）
func (s *Notify) UserMarkAsRead(ctx context.Context, req *pb.UserMarkAsReadRequest) (*pb.UserMarkAsReadResponse, error) {
	log.GetLogger().Info("UserMarkAsRead request",
		zap.String("user_id", req.UserId),
		zap.Int("message_count", len(req.MessageIds)))

	markedCount, err := s.internalMessage.UserMarkAsRead(ctx, req.UserId, req.MessageIds)
	if err != nil {
		log.GetLogger().Error("UserMarkAsRead failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("User internal messages marked as read",
		zap.Int64("marked_count", markedCount))

	return &pb.UserMarkAsReadResponse{
		Header:      newHeader(ctx),
		MarkedCount: markedCount,
	}, nil
}

// GetInternalMessageByUserMessage 根据 user_id 和 user_message_id 获取站内信详情
func (s *Notify) GetInternalMessageByUserMessage(ctx context.Context, req *pb.GetInternalMessageByUserMessageRequest) (*pb.GetInternalMessageByUserMessageResponse, error) {
	log.GetLogger().Info("GetInternalMessageByUserMessage request",
		zap.String("user_id", req.UserId),
		zap.String("user_message_id", req.UserMessageId))

	detail, err := s.internalMessage.GetInternalMessageByUserMessage(ctx, req.UserId, req.UserMessageId)
	if err != nil {
		log.GetLogger().Error("GetInternalMessageByUserMessage failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("GetInternalMessageByUserMessage success",
		zap.String("user_id", req.UserId),
		zap.String("title", detail.Title))

	return &pb.GetInternalMessageByUserMessageResponse{
		Header: newHeader(ctx),
		Detail: detail,
	}, nil
}

// GetMessageReceivers 根据消息 ID 获取接收用户列表（支持分页）
func (s *Notify) GetMessageReceivers(ctx context.Context, req *pb.GetMessageReceiversRequest) (*pb.GetMessageReceiversResponse, error) {
	log.GetLogger().Info("GetMessageReceivers request",
		zap.String("message_id", req.MessageId))

	resp, err := s.internalMessage.GetMessageReceivers(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetMessageReceivers failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("GetMessageReceivers success",
		zap.Int("receiver_count", len(resp.Receivers)),
		zap.Int64("total", resp.Pagination.Total))

	return &pb.GetMessageReceiversResponse{
		Header:     newHeader(ctx),
		Receivers:  resp.Receivers,
		Pagination: resp.Pagination,
	}, nil
}

// ListAllInternalMessages 查询全部站内信（管理员接口）
func (s *Notify) ListAllInternalMessages(ctx context.Context, req *pb.ListAllInternalMessagesRequest) (*pb.ListAllInternalMessagesResponse, error) {
	log.GetLogger().Info("ListAllInternalMessages request",
		zap.String("notify_type", req.NotifyType),
		zap.String("receive_type", req.ReceiveType),
		zap.String("sender_role", req.SenderRole))

	resp, err := s.internalMessage.ListAllInternalMessages(ctx, req)
	if err != nil {
		log.GetLogger().Error("ListAllInternalMessages failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("ListAllInternalMessages success",
		zap.Int64("total", resp.Pagination.Total),
		zap.Int("count", len(resp.Messages)))

	return &pb.ListAllInternalMessagesResponse{
		Header:     newHeader(ctx),
		Messages:   resp.Messages,
		Pagination: resp.Pagination,
	}, nil
}

// GetUserMessageStats 获取用户的站内信统计信息（总数量、已读数量、未读数量）
func (s *Notify) GetUserMessageStats(ctx context.Context, req *pb.GetUserMessageStatsRequest) (*pb.GetUserMessageStatsResponse, error) {
	log.GetLogger().Info("GetUserMessageStats request",
		zap.String("user_id", req.UserId))

	resp, err := s.internalMessage.GetUserMessageStats(ctx, req)
	if err != nil {
		log.GetLogger().Error("GetUserMessageStats failed", zap.Error(err))
		return nil, err
	}

	log.GetLogger().Info("GetUserMessageStats success",
		zap.Int64("total", resp.Total),
		zap.Int64("read", resp.Read),
		zap.Int64("unread", resp.Unread))

	return &pb.GetUserMessageStatsResponse{
		Header: newHeader(ctx),
		Total:  resp.Total,
		Read:   resp.Read,
		Unread: resp.Unread,
	}, nil
}
