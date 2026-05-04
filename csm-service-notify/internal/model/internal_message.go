package model

import (
	"context"
	"csm-common/db"
	"csm-common/enums"
	"time"
)

// InternalMessage 站内信消息表（存储通知基本信息）
// 核心设计：一条消息可以被多个用户接收，通过 user_messages 关联
// 索引说明：
//   - idx_title: 按标题搜索
//   - idx_notify_type: 按通知类型过滤
//   - idx_sender_id: 按发送者 ID 过滤
//   - idx_sender_role: 按发送者角色过滤
type InternalMessage struct {
	db.CommonModel
	Title       string                           `gorm:"column:title;size:255;not null;index:idx_title" json:"title"`                  // 消息标题
	Content     string                           `gorm:"column:content;type:text;not null" json:"content"`                             // 消息内容
	NotifyType  enums.InternalMessageNotifyType  `gorm:"column:notify_type;size:32;not null;index:idx_notify_type" json:"notify_type"` // 通知类型（traffic_alert/package_alert/system_notify 等）
	ReceiveType enums.InternalMessageReceiveType `gorm:"column:receive_type;size:32;not null" json:"receive_type"`                     // 目标类型（user/all/group/vendor/cloud_account/user_role）
	SenderID    string                           `gorm:"column:sender_id;size:64;index:idx_sender_id" json:"sender_id"`                // 发送者 ID
	SenderRole  string                           `gorm:"column:sender_role;size:32;not null;index:idx_sender_role" json:"sender_role"` // 发送者角色（system/admin/user 等）
	ExtraData   string                           `gorm:"column:extra_data;type:text" json:"extra_data"`                                // 扩展数据（JSON 格式存储）

	// 关联关系
	UserMessages []*UserMessage `gorm:"foreignKey:MessageID" json:"-"` // 一对多：一个消息对应多个用户接收记录
}

// TableName 指定表名
func (InternalMessage) TableName() string {
	return "internal_messages"
}

// UserMessage 用户 - 消息关联表（存储用户与消息的绑定关系）
// 核心设计：记录哪个用户接收了哪条消息，以及用户的阅读状态
// 索引说明：
//   - idx_user_message (UNIQUE): 唯一约束，确保同一用户不重复接收同一条消息
//   - idx_user_id: 按用户 ID查询消息列表（List, CountByUserID）
//   - idx_message_id: 按消息 ID查询接收者（GetUsersByMessageID, GetWithStats）
//   - idx_is_read: 按已读状态过滤
//   - idx_read_at: 按阅读时间排序
//   - idx_message_created: 复合索引优化 (message_id + created_at) 查询
type UserMessage struct {
	db.CommonModel
	UserID    string     `gorm:"column:user_id;not null;uniqueIndex:idx_user_message;index:idx_user_id" json:"user_id"`          // 接收用户 ID
	MessageID string     `gorm:"column:message_id;not null;uniqueIndex:idx_user_message;index:idx_message_id" json:"message_id"` // 消息 ID（关联 internal_messages.id）
	IsRead    bool       `gorm:"column:is_read;not null;default:false;index:idx_is_read" json:"is_read"`                         // 是否已读
	ReadAt    *time.Time `gorm:"column:read_at;index:idx_read_at" json:"read_at"`                                                // 阅读时间
	CreatedAt time.Time  `gorm:"column:created_at;not null;index:idx_message_created" json:"created_at"`                         // 绑定时间

	// 关联关系（可选，用于联表查询）
	Message *InternalMessage `gorm:"foreignKey:MessageID" json:"message,omitempty"`
}

// TableName 指定表名
func (UserMessage) TableName() string {
	return "user_messages"
}

// MessageCreate 创建消息请求参数（包含接收用户列表）
type MessageCreate struct {
	Title       string
	Content     string
	NotifyType  enums.InternalMessageNotifyType
	ReceiveType enums.InternalMessageReceiveType
	SenderID    string
	SenderRole  string
	ExtraData   string
	UserIDs     []string // 接收该消息的所有用户 ID（字符串格式）
}

// MessageFilter 消息查询过滤条件
type MessageFilter struct {
	UserID     string     `json:"user_id"` // 按用户 ID 筛选（必填）
	Title      string     `json:"title,omitempty"`
	NotifyType string     `json:"notify_type,omitempty"`             // 按通知类型筛选（可选）
	IsRead     *bool      `json:"is_read,omitempty"`                 // 按已读状态筛选（可选）
	StartTime  *time.Time `json:"start_time,omitempty"`              // 按开始时间筛选（可选）
	EndTime    *time.Time `json:"end_time,omitempty"`                // 按结束时间筛选（可选）
	Page       int32      `json:"page" binding:"min=1"`              // 页码
	PageSize   int32      `json:"page_size" binding:"min=1,max=100"` // 每页数量
}

// InternalMessageRepository 站内信仓储接口
type InternalMessageRepository interface {
	// CreateWithUsers 创建消息并绑定用户（发送逻辑）
	CreateWithUsers(ctx context.Context, data *MessageCreate) (messageID string, userMessageIDs []string, err error)

	// CreateMessage 创建消息（不创建用户关联记录）
	CreateMessage(ctx context.Context, data *MessageCreate) (messageID string, err error)

	// CreateUserMessages 批量创建用户关联记录（支持分片处理）
	CreateUserMessages(ctx context.Context, messageID string, userIDs []string, chunkSize int) error

	// ListByUserID 根据用户 ID 查询消息列表（查询逻辑 - 联表查询）
	ListByUserID(ctx context.Context, filter MessageFilter) ([]*InternalMessageWithReceivers, int64, error)

	// GetByID 根据消息 ID 获取详情（单表查询）
	GetByID(ctx context.Context, messageID string) (*InternalMessage, error)

	// GetWithReceivers 根据消息 ID 获取详情及接收者列表（JOIN 关联查询，返回所有用户）
	GetWithReceivers(ctx context.Context, messageID string) (*InternalMessage, []*UserMessage, error)

	// GetWithStats 根据消息 ID 获取详情及统计信息（聚合查询，高性能，不返回具体用户）
	GetWithStats(ctx context.Context, messageID string) (*InternalMessage, *MessageStats, error)

	// GetWithStatsAndSample 根据消息 ID 获取详情、统计信息和部分接收者样本（平衡性能和展示需求）
	GetWithStatsAndSample(ctx context.Context, messageID string, sampleLimit int) (*InternalMessage, *MessageStats, []*UserMessage, error)

	// GetByUserMessageID 根据 user_id 和 user_message_id 获取详情
	GetByUserMessageID(ctx context.Context, userID, userMessageID string) (*InternalMessageWithStatus, error)

	// GetUsersByMessageID 根据消息 ID 获取接收用户列表（支持分页）
	GetUsersByMessageID(ctx context.Context, messageID string, page, pageSize int32) ([]*UserMessage, int64, error)

	// ListAll 查询全部站内信（管理员接口，只查 internal_messages）
	ListAll(ctx context.Context, filter AllMessagesFilter) ([]*InternalMessageSummary, int64, error)

	// MarkAsRead 批量标记为已读（更新 user_messages 表）
	MarkAsRead(ctx context.Context, userID string, messageIDs []string) (int64, error)

	// CountByUserID 根据用户ID 统计消息数量（总数量、已读数量、未读数量）
	CountByUserID(ctx context.Context, userID string) (*MessageStats, error)
}

// InternalMessageWithStatus 消息详情（包含用户阅读状态）
type InternalMessageWithStatus struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	NotifyType  string     `json:"notify_type"`
	ReceiveType string     `json:"receive_type"`
	SenderID    string     `json:"sender_id"`
	SenderRole  string     `json:"sender_role"`
	ExtraData   string     `json:"extra_data"`
	CreatedAt   time.Time  `json:"created_at"`
	IsRead      bool       `json:"is_read"` // 当前用户的阅读状态
	ReadAt      *time.Time `json:"read_at"` // 当前用户的阅读时间
}

// InternalMessageWithReceivers 消息列表项（包含接收人信息）
type InternalMessageWithReceivers struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Content      string        `json:"content"`
	NotifyType   string        `json:"notify_type"`
	ReceiveType  string        `json:"receive_type"`
	SenderID     string        `json:"sender_id"`
	SenderRole   string        `json:"sender_role"`
	ExtraData    string        `json:"extra_data"`
	CreatedAt    time.Time     `json:"created_at"`
	IsRead       bool          `json:"is_read"` // 当前用户的阅读状态
	ReadAt       *time.Time    `json:"read_at"`
	ReceiverInfo *ReceiverInfo `json:"receiver_info,omitempty"` // 接收人信息
}

// ReceiverInfo 接收人信息
type ReceiverInfo struct {
	UserID     string     `json:"user_id"`
	Username   string     `json:"username,omitempty"`  // 预留：用户名
	UserRole   string     `json:"user_role,omitempty"` // 预留：用户角色
	IsRead     bool       `json:"is_read"`
	ReadAt     *time.Time `json:"read_at"`
	ReceivedAt time.Time  `json:"received_at"`
}

// MessageStats 消息统计信息（用于高性能聚合查询）
type MessageStats struct {
	TotalSent   int64 `json:"total_sent"`   // 发送总数
	TotalRead   int64 `json:"total_read"`   // 已读数量
	TotalUnread int64 `json:"total_unread"` // 未读数量
}

// InternalMessageSummary 消息摘要（管理员查看全部消息时使用）
type InternalMessageSummary struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	NotifyType  string    `json:"notify_type"`
	ReceiveType string    `json:"receive_type"`
	SenderID    string    `json:"sender_id"`
	SenderRole  string    `json:"sender_role"`
	TotalSent   int64     `json:"total_sent"`   // 发送总数
	TotalRead   int64     `json:"total_read"`   // 已读数量
	TotalUnread int64     `json:"total_unread"` // 未读数量
	ExtraData   string    `json:"extra_data"`
	CreatedAt   time.Time `json:"created_at"`
}

// AllMessagesFilter 全部消息查询过滤条件（管理员使用）
type AllMessagesFilter struct {
	Title       string     `json:"title,omitempty"`
	NotifyType  string     `json:"notify_type,omitempty"`
	ReceiveType string     `json:"receive_type,omitempty"`
	SenderRole  string     `json:"sender_role,omitempty"`
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	Page        int32      `json:"page" binding:"min=1"`
	PageSize    int32      `json:"page_size" binding:"min=1,max=100"`
}
