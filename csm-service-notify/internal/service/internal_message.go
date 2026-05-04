package service

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"csm-common/task"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-notify/internal/model"
	"go.uber.org/zap"
)

// InternalMessage 站内信服务（数据库存储层 + Redis Pub/Sub 推送）
// 核心设计：发送 = 存储到数据库 + 推送至 Redis Pub/Sub，查询 = 从数据库读取
// 数据模型：internal_messages（消息基本信息） + user_messages（用户关联关系）
type InternalMessage struct {
	repo model.InternalMessageRepository
}

// NewInternalMessageService 创建站内信服务
func NewInternalMessageService(repo model.InternalMessageRepository) *InternalMessage {
	return &InternalMessage{
		repo: repo,
	}
}

// pushMessageToUser 推送站内信统计到用户（通过 Redis Pub/Sub）
// 只推送统计数据（总数、已读、未读），前端铃铛显示数量，详情调用其他 gRPC 接口
func (s *InternalMessage) pushMessageToUser(ctx context.Context, userID string) {
	// 初始化 task queue（如果未初始化）
	task.GetQueue()

	// 查询用户的站内信统计
	stats, err := s.repo.CountByUserID(ctx, userID)
	if err != nil {
		log.GetLogger().Warn("Failed to get message stats for user",
			zap.String("user_id", userID),
			zap.Error(err))
		return
	}

	// 构建统计数据（参考 pb.GetUserMessageStatsResponse 结构）
	statsData := map[string]interface{}{
		"total":  stats.TotalSent,
		"read":   stats.TotalRead,
		"unread": stats.TotalUnread,
	}

	result := task.Result{
		Type:     enums.InternalMessage,
		UserID:   userID,
		Data:     statsData,
		Datetime: time.Now().Format(time.RFC3339),
	}

	if err := task.GetQueue().PublishResult(ctx, result); err != nil {
		log.GetLogger().Warn("Failed to push message stats to user",
			zap.String("user_id", userID),
			zap.Error(err))
	} else {
		log.GetLogger().Debug("Pushed message stats to user",
			zap.String("user_id", userID),
			zap.Int64("total", stats.TotalSent),
			zap.Int64("read", stats.TotalRead),
			zap.Int64("unread", stats.TotalUnread))
	}
}

// BatchSendInternalMessage 批量发送站内信（存储到数据库）
// 发送逻辑：创建消息基本信息，并为每个 user_id 创建关联记录
// 优化：使用分片处理（每100个用户），避免大批量操作导致数据库和Redis压力过大
func (s *InternalMessage) BatchSendInternalMessage(ctx context.Context, req *pb.BatchSendInternalMessageRequest) (*pb.BatchSendInternalMessageResponse, error) {
	log.GetLogger().Info("BatchSendInternalMessage",
		zap.Int("user_count", len(req.UserIds)),
		zap.String("notify_type", req.NotifyType),
		zap.String("sender_role", req.SenderRole))

	// 验证通知类型
	notifyType := enums.ParseInternalMessageNotifyType(req.NotifyType)
	if !notifyType.IsValid() {
		return nil, errorx.InvalidParam("无效的通知类型：" + req.NotifyType)
	}

	// 验证用户 ID 列表
	if len(req.UserIds) == 0 {
		return nil, errorx.InvalidParam("用户 ID 列表不能为空")
	}

	// 序列化扩展数据
	var extraDataJSON string
	if req.ExtraData != nil && len(req.ExtraData) > 0 {
		data, err := json.Marshal(req.ExtraData)
		if err != nil {
			log.GetLogger().Error("序列化扩展数据失败", zap.Error(err))
			return nil, errorx.InternalError("failed to serialize extra data")
		}
		extraDataJSON = string(data)
	}

	// 准备创建数据
	createData := &model.MessageCreate{
		Title:       req.Title,
		Content:     req.Content,
		NotifyType:  notifyType, // 复用已解析的结果
		ReceiveType: enums.ParseInternalMessageReceiveType(req.ReceiveType),
		SenderID:    req.SenderId,
		SenderRole:  req.SenderRole,
		ExtraData:   extraDataJSON,
	}

	// 1. 创建消息（不创建用户关联记录）
	messageID, err := s.repo.CreateMessage(ctx, createData)
	if err != nil {
		log.GetLogger().Error("BatchSendInternalMessage create message failed", zap.Error(err))
		return nil, errorx.InternalError("failed to create message")
	}

	// 2. 分片创建用户关联记录（每100个用户一片）
	const chunkSize = 100
	if err := s.repo.CreateUserMessages(ctx, messageID, req.UserIds, chunkSize); err != nil {
		log.GetLogger().Error("BatchSendInternalMessage create user messages failed", zap.Error(err))
		return nil, errorx.InternalError("failed to create user messages")
	}

	log.GetLogger().Info("BatchSendInternalMessage success",
		zap.String("message_id", messageID),
		zap.Int("total_sent", len(req.UserIds)))

	// 3. 分片推送站内信统计到每个用户（每100个用户一片，通过 Redis Pub/Sub）
	for i := 0; i < len(req.UserIds); i += chunkSize {
		end := i + chunkSize
		if end > len(req.UserIds) {
			end = len(req.UserIds)
		}

		// 推送当前分片
		for _, userID := range req.UserIds[i:end] {
			s.pushMessageToUser(ctx, userID)
		}

		log.GetLogger().Debug("Pushed message stats chunk",
			zap.Int("chunk_start", i),
			zap.Int("chunk_end", end))
	}

	return &pb.BatchSendInternalMessageResponse{
		TotalSent: int64(len(req.UserIds)),
		MessageId: messageID,
	}, nil
}

// ListInternalMessages 查询用户的站内信列表（从数据库读取）
// 查询逻辑：通过 user_messages 关联 internal_messages，获取该用户的消息及阅读状态
func (s *InternalMessage) ListInternalMessages(ctx context.Context, req *pb.ListInternalMessagesRequest) (*pb.ListInternalMessagesResponse, error) {
	log.GetLogger().Info("ListInternalMessages",
		zap.String("user_id", req.UserId),
		zap.String("notify_type", req.NotifyType),
		zap.Bool("only_unread", req.OnlyUnread))

	// 分页参数验证和默认值设置
	if req.Pagination.Page <= 0 {
		req.Pagination.Page = 1
	}
	if req.Pagination.PageSize <= 0 || req.Pagination.PageSize > 100 {
		req.Pagination.PageSize = 20 // 默认值
	}

	// 构建查询条件
	filter := model.MessageFilter{
		UserID:   req.UserId,
		Page:     req.Pagination.Page,
		PageSize: req.Pagination.PageSize,
	}

	// 按通知类型过滤
	if req.NotifyType != "" {
		filter.NotifyType = req.NotifyType
	}

	// 按已读状态过滤
	if req.OnlyUnread {
		filter.IsRead = new(false)
	}
	if req.StartTime > 0 {
		filter.StartTime = new(time.Unix(req.StartTime, 0))
	}
	if req.EndTime > 0 {
		filter.EndTime = new(time.Unix(req.EndTime, 0))
	}
	if req.Title != "" {
		filter.Title = req.Title
	}

	// 从数据库查询（联表）
	dbMessages, total, err := s.repo.ListByUserID(ctx, filter)
	if err != nil {
		log.GetLogger().Error("ListInternalMessages query failed", zap.Error(err))
		return nil, errorx.InternalError("failed to query messages")
	}

	// 转换为 pb 格式
	messages := make([]*pb.InternalMessage, 0, len(dbMessages))
	for _, msg := range dbMessages {
		createdAt := msg.CreatedAt.Unix()
		if msg.CreatedAt.IsZero() {
			createdAt = 0
		}

		messages = append(messages, &pb.InternalMessage{
			Id:          msg.ID,
			UserId:      req.UserId, // 当前查询的用户 ID
			Title:       msg.Title,
			Content:     msg.Content,
			NotifyType:  msg.NotifyType,
			ReceiveType: msg.ReceiveType,
			SenderId:    msg.SenderID,
			SenderRole:  msg.SenderRole,
			IsRead:      msg.IsRead,
			CreatedAt:   createdAt,
		})
	}

	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize))
	}

	log.GetLogger().Info("ListInternalMessages success",
		zap.Int64("total", total),
		zap.Int("count", len(messages)))

	return &pb.ListInternalMessagesResponse{
		Messages: messages,
		Pagination: &pb.PaginationResponse{
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetInternalMessage 获取单条站内信详情（管理员接口）
// 使用聚合查询获取统计信息，避免加载所有 user_messages 记录，适合大数据量场景
func (s *InternalMessage) GetInternalMessage(ctx context.Context, req *pb.GetInternalMessageRequest) (*pb.InternalMessageAdminDetail, error) {
	log.GetLogger().Info("GetInternalMessage",
		zap.String("message_id", req.MessageId))

	// 使用聚合查询快速获取消息和统计信息（不加载具体用户列表）
	dbMessage, stats, err := s.repo.GetWithStats(ctx, req.MessageId)
	if err != nil {
		log.GetLogger().Error("GetInternalMessage query failed", zap.Error(err))
		return nil, err
	}

	// 处理 stats 为 nil 的情况
	if stats == nil {
		stats = &model.MessageStats{}
	}

	// 反序列化扩展数据
	var extraData map[string]string
	if dbMessage.ExtraData != "" {
		if err := json.Unmarshal([]byte(dbMessage.ExtraData), &extraData); err != nil {
			log.GetLogger().Warn("Failed to unmarshal extra_data", zap.Error(err))
		}
	}

	// 转换为 pb 格式
	createdAt := dbMessage.CreatedAt.Unix()
	if dbMessage.CreatedAt.IsZero() {
		createdAt = 0
	}

	detail := &pb.InternalMessageAdminDetail{
		Id:          dbMessage.ID.String(),
		Title:       dbMessage.Title,
		Content:     dbMessage.Content,
		NotifyType:  dbMessage.NotifyType.String(),
		ReceiveType: dbMessage.ReceiveType.String(),
		SenderId:    dbMessage.SenderID,
		SenderRole:  dbMessage.SenderRole,
		CreatedAt:   createdAt,
		ExtraData:   extraData,
		TotalSent:   stats.TotalSent,
		TotalRead:   stats.TotalRead,
		TotalUnread: stats.TotalUnread,
		// ReceiverUserIds 需要单独查询，这里不返回完整列表以避免大数据量传输
	}

	log.GetLogger().Info("GetInternalMessage success",
		zap.String("title", dbMessage.Title),
		zap.Int64("total_sent", stats.TotalSent),
		zap.Int64("total_read", stats.TotalRead),
		zap.Int64("total_unread", stats.TotalUnread))

	return detail, nil
}

// GetInternalMessageByUserMessage 根据 user_id 和 user_message_id 获取站内信详情
func (s *InternalMessage) GetInternalMessageByUserMessage(ctx context.Context, userID, userMessageID string) (*pb.InternalMessageDetail, error) {
	log.GetLogger().Info("GetInternalMessageByUserMessage",
		zap.String("user_id", userID),
		zap.String("user_message_id", userMessageID))

	// 从数据库查询
	dbMessage, err := s.repo.GetByUserMessageID(ctx, userID, userMessageID)
	if err != nil {
		log.GetLogger().Error("GetInternalMessageByUserMessage query failed", zap.Error(err))
		return nil, err
	}

	// 反序列化扩展数据
	var extraData map[string]string
	if dbMessage.ExtraData != "" {
		if err := json.Unmarshal([]byte(dbMessage.ExtraData), &extraData); err != nil {
			log.GetLogger().Warn("Failed to unmarshal extra_data", zap.Error(err))
		}
	}

	// 转换为 pb 格式
	createdAt := dbMessage.CreatedAt.Unix()
	if dbMessage.CreatedAt.IsZero() {
		createdAt = 0
	}

	readAt := int64(0)
	if dbMessage.ReadAt != nil && !dbMessage.ReadAt.IsZero() {
		readAt = dbMessage.ReadAt.Unix()
	}

	detail := &pb.InternalMessageDetail{
		Id:          dbMessage.ID,
		UserId:      userID,
		Title:       dbMessage.Title,
		Content:     dbMessage.Content,
		NotifyType:  dbMessage.NotifyType,
		ReceiveType: dbMessage.ReceiveType,
		SenderId:    dbMessage.SenderID,
		SenderRole:  dbMessage.SenderRole,
		IsRead:      dbMessage.IsRead,
		CreatedAt:   createdAt,
		ReadAt:      readAt,
		ExtraData:   extraData,
	}

	log.GetLogger().Info("GetInternalMessageByUserMessage success",
		zap.String("title", dbMessage.Title))

	return detail, nil
}

// GetMessageReceivers 根据消息 ID 获取接收用户列表（支持分页）
func (s *InternalMessage) GetMessageReceivers(ctx context.Context, req *pb.GetMessageReceiversRequest) (*pb.GetMessageReceiversResponse, error) {
	log.GetLogger().Info("GetMessageReceivers",
		zap.String("message_id", req.MessageId))

	// 分页参数验证和默认值设置
	page := req.Pagination.Page
	pageSize := req.Pagination.PageSize

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20 // 默认值
	}

	// 从数据库查询（支持分页）
	userMessages, total, err := s.repo.GetUsersByMessageID(ctx, req.MessageId, page, pageSize)
	if err != nil {
		log.GetLogger().Error("GetMessageReceivers query failed", zap.Error(err))
		return nil, err
	}

	// 转换为 pb 格式
	receivers := make([]*pb.MessageReceiver, 0, len(userMessages))
	for _, um := range userMessages {
		readAt := int64(0)
		if um.ReadAt != nil && !um.ReadAt.IsZero() {
			readAt = um.ReadAt.Unix()
		}

		receivedAt := um.CreatedAt.Unix()
		if um.CreatedAt.IsZero() {
			receivedAt = 0
		}

		receivers = append(receivers, &pb.MessageReceiver{
			UserId:     um.UserID,
			IsRead:     um.IsRead,
			ReadAt:     readAt,
			ReceivedAt: receivedAt,
		})
	}

	pagination := &pb.PaginationResponse{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: int32(math.Ceil(float64(total) / float64(pageSize))),
	}

	log.GetLogger().Info("GetMessageReceivers success",
		zap.Int("receiver_count", len(receivers)),
		zap.Int64("total", total))

	return &pb.GetMessageReceiversResponse{
		Receivers:  receivers,
		Pagination: pagination,
	}, nil
}

// ListAllInternalMessages 查询全部站内信（管理员接口）
func (s *InternalMessage) ListAllInternalMessages(ctx context.Context, req *pb.ListAllInternalMessagesRequest) (*pb.ListAllInternalMessagesResponse, error) {
	log.GetLogger().Info("ListAllInternalMessages",
		zap.String("notify_type", req.NotifyType),
		zap.String("receive_type", req.ReceiveType),
		zap.String("sender_role", req.SenderRole))

	// 分页参数验证和默认值设置
	if req.Pagination.Page <= 0 {
		req.Pagination.Page = 1
	}
	if req.Pagination.PageSize <= 0 || req.Pagination.PageSize > 100 {
		req.Pagination.PageSize = 20 // 默认值
	}

	// 构建查询条件
	filter := model.AllMessagesFilter{
		Title:       req.Title,
		NotifyType:  req.NotifyType,
		ReceiveType: req.ReceiveType,
		SenderRole:  req.SenderRole,
		Page:        req.Pagination.Page,
		PageSize:    req.Pagination.PageSize,
	}

	// 按时间范围过滤
	if req.StartTime > 0 {
		filter.StartTime = new(time.Unix(req.StartTime, 0))
	}
	if req.EndTime > 0 {
		filter.EndTime = new(time.Unix(req.EndTime, 0))
	}

	// 从数据库查询
	dbMessages, total, err := s.repo.ListAll(ctx, filter)
	if err != nil {
		log.GetLogger().Error("ListAllInternalMessages query failed", zap.Error(err))
		return nil, errorx.InternalError("failed to query messages")
	}

	// 转换为 pb 格式
	messages := make([]*pb.InternalMessageSummary, 0, len(dbMessages))
	for _, msg := range dbMessages {
		createdAt := msg.CreatedAt.Unix()
		if msg.CreatedAt.IsZero() {
			createdAt = 0
		}

		messages = append(messages, &pb.InternalMessageSummary{
			Id:          msg.ID,
			Title:       msg.Title,
			Content:     msg.Content,
			NotifyType:  msg.NotifyType,
			ReceiveType: msg.ReceiveType,
			SenderId:    msg.SenderID,
			SenderRole:  msg.SenderRole,
			TotalSent:   msg.TotalSent,
			TotalRead:   msg.TotalRead,
			TotalUnread: msg.TotalUnread,
			CreatedAt:   createdAt,
		})
	}

	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize))
	}

	log.GetLogger().Info("ListAllInternalMessages success",
		zap.Int64("total", total),
		zap.Int("count", len(messages)))

	return &pb.ListAllInternalMessagesResponse{
		Messages: messages,
		Pagination: &pb.PaginationResponse{
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// UserMarkAsRead 批量标记消息为已读（更新数据库状态）
// 更新逻辑：根据 user_id 和 message_ids 更新 user_messages 表的 is_read 和 read_at 字段
func (s *InternalMessage) UserMarkAsRead(ctx context.Context, userID string, messageIDs []string) (int64, error) {
	log.GetLogger().Info("UserMarkAsRead",
		zap.String("user_id", userID),
		zap.Int("message_count", len(messageIDs)))

	// 更新数据库状态
	markedCount, err := s.repo.MarkAsRead(ctx, userID, messageIDs)
	if err != nil {
		log.GetLogger().Error("UserMarkAsRead update failed", zap.Error(err))
		return 0, errorx.InternalError("failed to mark messages as read")
	}

	log.GetLogger().Info("UserMarkAsRead success",
		zap.Int64("marked_count", markedCount))

	return markedCount, nil
}

// GetUserMessageStats 获取用户的站内信统计信息（总数量、已读数量、未读数量）
func (s *InternalMessage) GetUserMessageStats(ctx context.Context, req *pb.GetUserMessageStatsRequest) (*pb.GetUserMessageStatsResponse, error) {
	log.GetLogger().Info("GetUserMessageStats",
		zap.String("user_id", req.UserId))

	// 验证用户ID
	if req.UserId == "" {
		return nil, errorx.InvalidParam("用户ID 不能为空")
	}

	// 查询统计信息
	stats, err := s.repo.CountByUserID(ctx, req.UserId)
	if err != nil {
		log.GetLogger().Error("GetUserMessageStats query failed", zap.Error(err))
		return nil, errorx.InternalError("查询消息统计失败")
	}

	log.GetLogger().Info("GetUserMessageStats success",
		zap.Int64("total", stats.TotalSent),
		zap.Int64("read", stats.TotalRead),
		zap.Int64("unread", stats.TotalUnread))

	return &pb.GetUserMessageStatsResponse{
		Total:  stats.TotalSent,
		Read:   stats.TotalRead,
		Unread: stats.TotalUnread,
	}, nil
}
