package model

import (
	"csm-common/db"
	"csm-common/enums"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// CustomerService 客服地址表
// 索引说明：
//   - idx_status: 按客服状态筛选（List 接口）
//   - idx_type: 按客服类型筛选
//   - idx_created: 按创建时间排序
//   - idx_type_unique: 系统机器人唯一索引
type CustomerService struct {
	db.CommonModel
	ID          uuid.UUID                   `gorm:"column:id;primary_key;type:uuid;default:gen_random_uuid()"`
	Name        string                      `gorm:"column:name;size:128;not null;comment:客服名称/昵称"`
	Type        enums.TelegramType          `gorm:"column:type;type:varchar(20);not null;default:'customer';index:idx_type;comment:客服类型：system/customer"`
	TelegramURL string                      `gorm:"column:telegram_url;size:512;comment:Telegram 连接地址（客户机器人必填）"`
	Description string                      `gorm:"column:description;size:512;comment:客服描述"`
	Status      enums.CustomerServiceStatus `gorm:"column:status;type:varchar(20);default:'available';index:idx_status;comment:客服状态：available/busy/offline/disabled"`
	MetaData    map[string]interface{}      `gorm:"column:meta_data;type:jsonb;serializer:json;comment:扩展元数据"`
	CreatedAt   time.Time                   `gorm:"column:created_at;autoCreateTime;index:idx_created"`
	UpdatedAt   time.Time                   `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName 表名
func (CustomerService) TableName() string {
	return "customer_service"
}

// GetBotTokenAndChatID 从 MetaData 中获取 Bot Token 和 Chat ID
func (s *CustomerService) GetBotTokenAndChatID() (string, int64, error) {
	if s.MetaData == nil {
		return "", 0, nil
	}

	token, _ := s.MetaData[enums.MetaKeyBotToken].(string)
	if token == "" {
		return "", 0, nil
	}

	chatIDStr, _ := s.MetaData[enums.MetaKeyChatID].(string)
	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		return token, 0, nil
	}

	return token, chatID, nil
}
