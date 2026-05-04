package model

import "csm-common/db"

// UserOperationLog 用户操作日志
type UserOperationLog struct {
	db.CommonModel
	UserID          string  `gorm:"type:uuid;not null;index:idx_user_operation_logs_user_created,priority:1" json:"userId"`
	Username        *string `gorm:"type:varchar(128)" json:"username"`
	UserType        *string `gorm:"type:varchar(32)" json:"userType"`
	TerminalType    string  `gorm:"type:varchar(32);not null;index:idx_user_operation_logs_terminal_created,priority:1" json:"terminalType"`
	Module          string  `gorm:"type:varchar(64);not null;index:idx_user_operation_logs_module_action_created,priority:1" json:"module"`
	Action          string  `gorm:"type:varchar(64);not null;index:idx_user_operation_logs_module_action_created,priority:2" json:"action"`
	Description     string  `gorm:"type:varchar(255);not null" json:"description"`
	RequestMethod   string  `gorm:"type:varchar(16);not null" json:"requestMethod"`
	RequestPath     string  `gorm:"type:varchar(255);not null" json:"requestPath"`
	RoutePattern    *string `gorm:"type:varchar(255)" json:"routePattern"`
	UserAgent       *string `gorm:"type:varchar(512)" json:"userAgent"`
	IP              *string `gorm:"type:varchar(64);index:idx_user_login_logs_ip_created,priority:1" json:"ip"`
	RequestData     []byte  `gorm:"type:jsonb" json:"requestData"`
	ResponseCode    int32   `gorm:"not null" json:"responseCode"`
	ResultStatus    string  `gorm:"type:varchar(32);not null" json:"resultStatus"`
	TraceID         *string `gorm:"type:varchar(64)" json:"traceId"`
	VisibilityScope string  `gorm:"type:varchar(32);not null;default:'all';index:idx_user_operation_logs_visibility_created,priority:1" json:"visibilityScope"`
	Extra           []byte  `gorm:"type:jsonb" json:"extra"`
}

// TableName 返回用户操作日志表名
func (UserOperationLog) TableName() string {
	return "user_operation_logs"
}
