package model

import "csm-common/db"

// UserLoginLog 用户登录日志
type UserLoginLog struct {
	db.CommonModel
	UserID       *string `gorm:"type:uuid;index:idx_user_login_logs_user_created,priority:1" json:"userId"`
	Username     *string `gorm:"type:varchar(128)" json:"username"`
	UserType     *string `gorm:"type:varchar(32)" json:"userType"`
	TerminalType string  `gorm:"type:varchar(32);not null;index:idx_user_login_logs_terminal_created,priority:1" json:"terminalType"`
	LoginType    string  `gorm:"type:varchar(32);not null" json:"loginType"`
	LoginStatus  string  `gorm:"type:varchar(32);not null;index:idx_user_login_logs_status_created,priority:1" json:"loginStatus"`
	FailReason   *string `gorm:"type:varchar(255)" json:"failReason"`
	RequestPath  *string `gorm:"type:varchar(255)" json:"requestPath"`
	IP           *string `gorm:"type:varchar(64);index:idx_user_login_logs_ip_created,priority:1" json:"ip"`
	UserAgent    *string `gorm:"type:varchar(512)" json:"userAgent"`
	TraceID      *string `gorm:"type:varchar(64)" json:"traceId"`
	Extra        []byte  `gorm:"type:jsonb" json:"extra"`
}

// TableName 返回用户登录日志表名
func (UserLoginLog) TableName() string {
	return "user_login_logs"
}
