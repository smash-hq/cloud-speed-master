package model

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// internalMessageRepo 站内信仓储实现
type internalMessageRepo struct {
	db *gorm.DB
}

// NewInternalMessageRepository 创建站内信仓储实例
func NewInternalMessageRepository(db *gorm.DB) InternalMessageRepository {
	return &internalMessageRepo{
		db: db,
	}
}

// CreateWithUsers 创建消息并绑定用户（发送逻辑）
// 核心：事务中先插入消息，再批量插入 user_messages 关联记录
func (r *internalMessageRepo) CreateWithUsers(ctx context.Context, data *MessageCreate) (string, []string, error) {
	if len(data.UserIDs) == 0 {
		return "", nil, fmt.Errorf("用户 ID 列表不能为空")
	}

	var messageID string
	var userMessageIDs []string

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		// 1. 插入消息基本信息到 internal_messages 表
		message := &InternalMessage{
			Title:       data.Title,
			Content:     data.Content,
			NotifyType:  data.NotifyType,
			SenderID:    data.SenderID,
			SenderRole:  data.SenderRole,
			ReceiveType: data.ReceiveType,
			ExtraData:   data.ExtraData,
		}

		if err := tx.Create(message).Error; err != nil {
			return fmt.Errorf("创建消息失败：%w", err)
		}
		messageID = message.ID.String() // 转换为字符串

		// 2. 批量插入 user_messages 关联表
		userMessages := make([]*UserMessage, 0, len(data.UserIDs))
		for _, userID := range data.UserIDs {
			userMessages = append(userMessages, &UserMessage{
				UserID:    userID,
				MessageID: message.ID.String(), // 使用字符串格式的 UUID
				IsRead:    false,
				ReadAt:    nil,
				CreatedAt: now,
			})
		}

		if err := tx.Create(&userMessages).Error; err != nil {
			return fmt.Errorf("创建用户关联记录失败：%w", err)
		}

		// 3. 收集所有 user_message IDs
		for _, um := range userMessages {
			userMessageIDs = append(userMessageIDs, um.ID.String()) // 转换为字符串
		}

		return nil
	})

	if err != nil {
		return "", nil, err
	}

	return messageID, userMessageIDs, nil
}

// CreateMessage 创建消息（不创建用户关联记录）
// 返回 messageID，用于后续分片创建用户关联
func (r *internalMessageRepo) CreateMessage(ctx context.Context, data *MessageCreate) (string, error) {
	message := &InternalMessage{
		Title:       data.Title,
		Content:     data.Content,
		NotifyType:  data.NotifyType,
		SenderID:    data.SenderID,
		SenderRole:  data.SenderRole,
		ReceiveType: data.ReceiveType,
		ExtraData:   data.ExtraData,
	}

	if err := r.db.WithContext(ctx).Create(message).Error; err != nil {
		return "", fmt.Errorf("创建消息失败：%w", err)
	}

	return message.ID.String(), nil
}

// CreateUserMessages 批量创建用户关联记录（支持分片处理）
// messageID: 消息ID
// userIDs: 用户ID列表
// chunkSize: 分片大小（建议100）
func (r *internalMessageRepo) CreateUserMessages(ctx context.Context, messageID string, userIDs []string, chunkSize int) error {
	if len(userIDs) == 0 {
		return nil
	}

	now := time.Now()

	// 分片处理
	for i := 0; i < len(userIDs); i += chunkSize {
		end := i + chunkSize
		if end > len(userIDs) {
			end = len(userIDs)
		}

		chunk := userIDs[i:end]
		userMessages := make([]*UserMessage, 0, len(chunk))

		for _, userID := range chunk {
			userMessages = append(userMessages, &UserMessage{
				UserID:    userID,
				MessageID: messageID,
				IsRead:    false,
				ReadAt:    nil,
				CreatedAt: now,
			})
		}

		if err := r.db.WithContext(ctx).Create(&userMessages).Error; err != nil {
			return fmt.Errorf("创建用户关联记录失败（chunk %d-%d）：%w", i, end, err)
		}
	}

	return nil
}

// ListByUserID 根据用户 ID 查询消息列表（高性能优化版本）
// 优化点：
// 1. 使用子查询替代 JOIN，减少大表关联开销
// 2. 利用窗口函数一次性获取总数和分页数据（支持 MySQL 8.0+/PostgreSQL）
// 3. 只查询必要字段，减少数据传输量
func (r *internalMessageRepo) ListByUserID(ctx context.Context, filter MessageFilter) ([]*InternalMessageWithReceivers, int64, error) {
	// 构建基础条件
	whereConditions := []string{"user_messages.user_id = ?"}
	whereArgs := []interface{}{filter.UserID}

	// 按通知类型过滤
	if filter.NotifyType != "" {
		whereConditions = append(whereConditions, "internal_messages.notify_type = ?")
		whereArgs = append(whereArgs, filter.NotifyType)
	}

	// 按已读状态过滤
	if filter.IsRead != nil {
		whereConditions = append(whereConditions, "user_messages.is_read = ?")
		whereArgs = append(whereArgs, *filter.IsRead)
	}

	// 按时间范围过滤
	if filter.StartTime != nil {
		whereConditions = append(whereConditions, "internal_messages.created_at >= ?")
		whereArgs = append(whereArgs, *filter.StartTime)
	}
	if filter.EndTime != nil {
		whereConditions = append(whereConditions, "internal_messages.created_at <= ?")
		whereArgs = append(whereArgs, *filter.EndTime)
	}
	if filter.Title != "" {
		whereConditions = append(whereConditions, "internal_messages.title LIKE ?")
		whereArgs = append(whereArgs, "%"+filter.Title+"%")
	}

	whereClause := strings.Join(whereConditions, " AND ")

	// 使用子查询优化：先获取分页的 message_id，再 JOIN 获取详情
	// 第一步：获取总数和分页的 user_message IDs（使用覆盖索引优化）
	type PageResult struct {
		ID          string
		Title       string
		Content     string
		NotifyType  string
		SenderID    string
		SenderRole  string
		ReceiveType string
		ExtraData   string
		CreatedAt   time.Time
		IsRead      bool
		ReadAt      *time.Time
		UserID      string
		ReceivedAt  time.Time
	}

	var pageResults []PageResult
	offset := (filter.Page - 1) * filter.PageSize

	// 方案 A：直接分页查询（适合有索引的场景）
	// 通过减少 SELECT 字段和优化索引来提高性能
	err := r.db.WithContext(ctx).Table("user_messages").
		Joins("JOIN internal_messages ON user_messages.message_id = internal_messages.id").
		Where(whereClause, whereArgs...).
		Select(`
			user_messages.id,
			internal_messages.title,
			internal_messages.content,
			internal_messages.notify_type,
			internal_messages.sender_id,
			internal_messages.sender_role,
			internal_messages.receive_type,
			internal_messages.extra_data,
			internal_messages.created_at,
			user_messages.is_read,
			user_messages.read_at,
			user_messages.user_id,
			user_messages.created_at as received_at
		`).
		Order("internal_messages.created_at DESC").
		Offset(int(offset)).
		Limit(int(filter.PageSize)).
		Scan(&pageResults).Error

	if err != nil {
		return nil, 0, fmt.Errorf("查询消息列表失败：%w", err)
	}

	// 第二步：单独查询总数（仅在需要时查询）
	var total int64
	if err := r.db.WithContext(ctx).Table("user_messages").
		Joins("JOIN internal_messages ON user_messages.message_id = internal_messages.id").
		Where(whereClause, whereArgs...).
		Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询消息总数失败：%w", err)
	}

	// 转换为最终结构体
	messages := make([]*InternalMessageWithReceivers, 0, len(pageResults))
	for _, res := range pageResults {
		msg := &InternalMessageWithReceivers{
			ID:          res.ID,
			Title:       res.Title,
			Content:     res.Content,
			NotifyType:  res.NotifyType,
			SenderID:    res.SenderID,
			SenderRole:  res.SenderRole,
			ReceiveType: res.ReceiveType,
			ExtraData:   res.ExtraData,
			CreatedAt:   res.CreatedAt,
			IsRead:      res.IsRead,
			ReadAt:      res.ReadAt,
			ReceiverInfo: &ReceiverInfo{
				UserID:     res.UserID,
				IsRead:     res.IsRead,
				ReadAt:     res.ReadAt,
				ReceivedAt: res.ReceivedAt,
			},
		}
		messages = append(messages, msg)
	}

	return messages, total, nil
}

// GetByID 根据消息 ID 获取详情（单表查询）
func (r *internalMessageRepo) GetByID(ctx context.Context, messageID string) (*InternalMessage, error) {
	var message InternalMessage

	// 使用 Take 替代 First：主键查询结果唯一，无需额外排序
	err := r.db.WithContext(ctx).Where("id = ?", messageID).Take(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("消息不存在：%s", messageID)
		}
		return nil, fmt.Errorf("查询消息详情失败：%w", err)
	}

	return &message, nil
}

// GetWithReceivers 根据消息 ID 获取详情及接收者列表
// 优化：拆分为两次简单查询，避免 JOIN + Preload 的开销
func (r *internalMessageRepo) GetWithReceivers(ctx context.Context, messageID string) (*InternalMessage, []*UserMessage, error) {
	// 第 1 步：查询消息基本信息（主键查询，极致性能）
	var message InternalMessage
	err := r.db.WithContext(ctx).Where("id = ?", messageID).Take(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, fmt.Errorf("消息不存在：%s", messageID)
		}
		return nil, nil, fmt.Errorf("查询消息详情失败：%w", err)
	}

	// 第 2 步：查询接收者列表（按 message_id 索引查询）
	var userMessages []*UserMessage
	err = r.db.WithContext(ctx).Where("message_id = ?", messageID).Find(&userMessages).Error
	if err != nil {
		return nil, nil, fmt.Errorf("查询接收用户列表失败：%w", err)
	}

	return &message, userMessages, nil
}

// GetWithStats 根据消息 ID 获取详情及统计信息（高性能聚合查询）
// 优化：主键查询 + 聚合统计，避免加载所有 user_messages 记录
func (r *internalMessageRepo) GetWithStats(ctx context.Context, messageID string) (*InternalMessage, *MessageStats, error) {
	// 第 1 步：主键查询消息（极致性能，无排序）
	var message InternalMessage
	if err := r.db.WithContext(ctx).Where("id = ?", messageID).Take(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, fmt.Errorf("消息不存在：%s", messageID)
		}
		return nil, nil, fmt.Errorf("查询消息详情失败：%w", err)
	}

	// 第 2 步：利用 message_id 索引进行聚合统计
	var stats MessageStats
	if err := r.db.WithContext(ctx).Table("user_messages").
		Where("message_id = ?", messageID).
		Select(`
			COUNT(*) as total_sent,
			SUM(CASE WHEN is_read = true THEN 1 ELSE 0 END) as total_read,
			SUM(CASE WHEN is_read = false THEN 1 ELSE 0 END) as total_unread
		`).
		Scan(&stats).Error; err != nil {
		return nil, nil, fmt.Errorf("查询统计信息失败：%w", err)
	}

	return &message, &stats, nil
}

// GetWithStatsAndSample 根据消息 ID 获取详情、统计信息和部分接收者样本
// 优化：三次简单查询（主键 + 聚合 + 索引分页），性能最优
func (r *internalMessageRepo) GetWithStatsAndSample(ctx context.Context, messageID string, sampleLimit int) (*InternalMessage, *MessageStats, []*UserMessage, error) {
	// 第 1 步：主键查询消息（极致性能）
	var message InternalMessage
	if err := r.db.WithContext(ctx).Where("id = ?", messageID).Take(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil, fmt.Errorf("消息不存在：%s", messageID)
		}
		return nil, nil, nil, fmt.Errorf("查询消息详情失败：%w", err)
	}

	// 第 2 步：聚合统计（利用 message_id 索引）
	var stats MessageStats
	if err := r.db.WithContext(ctx).Table("user_messages").
		Where("message_id = ?", messageID).
		Select(`
			COUNT(*) as total_sent,
			SUM(CASE WHEN is_read = true THEN 1 ELSE 0 END) as total_read,
			SUM(CASE WHEN is_read = false THEN 1 ELSE 0 END) as total_unread
		`).
		Scan(&stats).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("查询统计信息失败：%w", err)
	}

	// 第 3 步：获取样本（利用 message_id 索引 + LIMIT）
	var sampleUsers []*UserMessage
	if err := r.db.WithContext(ctx).Table("user_messages").
		Where("message_id = ?", messageID).
		Limit(sampleLimit).
		Order("created_at ASC").
		Find(&sampleUsers).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("查询接收者样本失败：%w", err)
	}

	return &message, &stats, sampleUsers, nil
}

// GetByUserMessageID 根据 user_id 和 user_message_id 获取详情
// 优化：使用 Take 替代 First，WHERE 条件已包含主键，无需排序
func (r *internalMessageRepo) GetByUserMessageID(ctx context.Context, userID, userMessageID string) (*InternalMessageWithStatus, error) {
	var result InternalMessageWithStatus

	// 使用 Take 替代 First：user_message_id 是主键，无需额外排序
	err := r.db.WithContext(ctx).Table("user_messages").
		Joins("JOIN internal_messages ON user_messages.message_id = internal_messages.id").
		Where("user_messages.user_id = ? AND user_messages.id = ?", userID, userMessageID).
		Select(`
			internal_messages.id,
			internal_messages.title,
			internal_messages.content,
			internal_messages.notify_type,
			internal_messages.sender_id,
			internal_messages.sender_role,
			internal_messages.receive_type,
			internal_messages.extra_data,
			internal_messages.created_at,
			user_messages.is_read,
			user_messages.read_at
		`).
		Take(&result).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("消息不存在或不属于该用户")
		}
		return nil, fmt.Errorf("查询消息详情失败：%w", err)
	}

	return &result, nil
}

// GetUsersByMessageID 根据消息 ID 获取接收用户列表（支持分页）
// 优化：直接使用 Model 替代 Table，利用 message_id 索引
func (r *internalMessageRepo) GetUsersByMessageID(ctx context.Context, messageID string, page, pageSize int32) ([]*UserMessage, int64, error) {
	// 构建查询（利用 message_id 索引）
	query := r.db.WithContext(ctx).Model(&UserMessage{}).Where("message_id = ?", messageID)

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询接收者总数失败：%w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	var userMessages []*UserMessage
	if err := query.Order("created_at ASC").Offset(int(offset)).Limit(int(pageSize)).Find(&userMessages).Error; err != nil {
		return nil, 0, fmt.Errorf("查询接收用户列表失败：%w", err)
	}

	return userMessages, total, nil
}

// ListAll 查询全部站内信（管理员接口，只查 internal_messages）
func (r *internalMessageRepo) ListAll(ctx context.Context, filter AllMessagesFilter) ([]*InternalMessageSummary, int64, error) {
	var messages []*InternalMessageSummary
	var total int64

	// 构建查询
	query := r.db.WithContext(ctx).Table("internal_messages").
		Joins("LEFT JOIN user_messages ON internal_messages.id = user_messages.message_id")

	// 按通知类型过滤
	if filter.NotifyType != "" {
		query = query.Where("internal_messages.notify_type = ?", filter.NotifyType)
	}

	if filter.Title != "" {
		query = query.Where("internal_messages.title LIKE ?", "%"+filter.Title+"%")
	}

	// 按接收类型过滤
	if filter.ReceiveType != "" {
		query = query.Where("internal_messages.receive_type = ?", filter.ReceiveType)
	}

	// 按发送者角色过滤
	if filter.SenderRole != "" {
		query = query.Where("internal_messages.sender_role = ?", filter.SenderRole)
	}

	// 按时间范围过滤
	if filter.StartTime != nil {
		query = query.Where("internal_messages.created_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		query = query.Where("internal_messages.created_at <= ?", *filter.EndTime)
	}

	// 分组统计
	type Stats struct {
		MessageID   string
		TotalSent   int64
		TotalRead   int64
		TotalUnread int64
	}

	var stats []Stats
	statsQuery := r.db.WithContext(ctx).Table("user_messages").
		Select("message_id, COUNT(*) as total_sent, SUM(CASE WHEN is_read = true THEN 1 ELSE 0 END) as total_read, SUM(CASE WHEN is_read = false THEN 1 ELSE 0 END) as total_unread").
		Group("message_id")

	// 获取总数
	if err := query.Distinct("internal_messages.id").Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询消息总数失败：%w", err)
	}

	// 分页查询消息基本信息
	offset := (filter.Page - 1) * filter.PageSize
	var baseMessages []*InternalMessage
	if err := query.Select("internal_messages.*").
		Order("internal_messages.created_at DESC").
		Offset(int(offset)).
		Limit(int(filter.PageSize)).
		Find(&baseMessages).Error; err != nil {
		return nil, 0, fmt.Errorf("查询消息列表失败：%w", err)
	}

	// 收集消息 ID
	messageIDs := make([]string, 0, len(baseMessages))
	for _, msg := range baseMessages {
		messageIDs = append(messageIDs, msg.ID.String())
	}

	// 批量查询统计信息
	if err := statsQuery.Where("message_id IN ?", messageIDs).Scan(&stats).Error; err != nil {
		return nil, 0, fmt.Errorf("查询统计信息失败：%w", err)
	}

	// 构建统计映射
	statsMap := make(map[string]*Stats)
	for _, s := range stats {
		statsMap[s.MessageID] = &s
	}

	// 组装结果
	messages = make([]*InternalMessageSummary, 0, len(baseMessages))
	for _, msg := range baseMessages {
		summary := &InternalMessageSummary{
			ID:          msg.ID.String(),
			Title:       msg.Title,
			Content:     msg.Content,
			NotifyType:  msg.NotifyType.String(),
			ReceiveType: msg.ReceiveType.String(),
			SenderID:    msg.SenderID,
			SenderRole:  msg.SenderRole,
			ExtraData:   msg.ExtraData,
			CreatedAt:   msg.CreatedAt,
			TotalSent:   0,
			TotalRead:   0,
			TotalUnread: 0,
		}

		if stat, ok := statsMap[msg.ID.String()]; ok {
			summary.TotalSent = stat.TotalSent
			summary.TotalRead = stat.TotalRead
			summary.TotalUnread = stat.TotalUnread
		}

		messages = append(messages, summary)
	}

	return messages, total, nil
}

// MarkAsRead 批量标记为已读（更新 user_messages 表）
// 优化：直接使用 Model，利用 (user_id, id) 复合索引
func (r *internalMessageRepo) MarkAsRead(ctx context.Context, userID string, messageIDs []string) (int64, error) {
	if len(messageIDs) == 0 {
		return 0, nil
	}

	now := time.Now()
	result := r.db.WithContext(ctx).Model(&UserMessage{}).
		Where("user_id = ? AND id IN ? AND is_read = false", userID, messageIDs).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		})

	if result.Error != nil {
		return 0, fmt.Errorf("标记消息已读失败：%w", result.Error)
	}

	return result.RowsAffected, nil
}

// CountByUserID 根据用户ID 统计消息数量（总数量、已读数量、未读数量）
// 使用聚合查询，高性能统计用户的消息数量
func (r *internalMessageRepo) CountByUserID(ctx context.Context, userID string) (*MessageStats, error) {
	var stats MessageStats

	err := r.db.WithContext(ctx).Model(&UserMessage{}).
		Where("user_id = ?", userID).
		Select(`
			COUNT(*) as total_sent,
			SUM(CASE WHEN is_read = true THEN 1 ELSE 0 END) as total_read,
			SUM(CASE WHEN is_read = false THEN 1 ELSE 0 END) as total_unread
		`).
		Scan(&stats).Error

	if err != nil {
		return nil, fmt.Errorf("查询用户消息统计失败：%w", err)
	}

	return &stats, nil
}
