package dto

import (
	"csm-common/utils"
	"time"

	"csm-protocol/pb"
)

// ListLoginLogsRequest 登录日志查询请求
type ListLoginLogsRequest struct {
	UserId       string `json:"userId" form:"userId"`
	LoginStatus  string `json:"loginStatus" form:"loginStatus"`
	LoginType    string `json:"loginType" form:"loginType"`
	TerminalType string `json:"terminalType" form:"terminalType"`
	Ip           string `json:"ip" form:"ip"`
	StartTime    string `json:"startTime" form:"startTime"`
	EndTime      string `json:"endTime" form:"endTime"`
	Page         int32  `json:"page" form:"page"`
	PageSize     int32  `json:"pageSize" form:"pageSize"`
}

// ListOperationLogsRequest 操作日志查询请求
type ListOperationLogsRequest struct {
	UserId          string `json:"userId" form:"userId"`
	TargetUserId    string `json:"targetUserId" form:"targetUserId"`
	Module          string `json:"module" form:"module"`
	Action          string `json:"action" form:"action"`
	TerminalType    string `json:"terminalType" form:"terminalType"`
	VisibilityScope string `json:"visibilityScope" form:"visibilityScope"`
	StartTime       string `json:"startTime" form:"startTime"`
	EndTime         string `json:"endTime" form:"endTime"`
	Page            int32  `json:"page" form:"page"`
	PageSize        int32  `json:"pageSize" form:"pageSize"`
}

// LoginLogVO 登录日志视图对象
type LoginLogVO struct {
	Id           string `json:"id"`
	CreatedAt    string `json:"createdAt"`
	UserId       string `json:"userId"`
	Username     string `json:"username"`
	UserType     string `json:"userType"`
	TerminalType string `json:"terminalType"`
	LoginType    string `json:"loginType"`
	LoginStatus  string `json:"loginStatus"`
	FailReason   string `json:"failReason"`
	RequestPath  string `json:"requestPath"`
	Ip           string `json:"ip"`
	UserAgent    string `json:"userAgent"`
	TraceId      string `json:"traceId"`
	Extra        string `json:"extra"`
}

// OperationLogVO 操作日志视图对象
type OperationLogVO struct {
	Id              string `json:"id"`
	CreatedAt       string `json:"createdAt"`
	UserId          string `json:"userId"`
	Username        string `json:"username"`
	UserType        string `json:"userType"`
	TerminalType    string `json:"terminalType"`
	Module          string `json:"module"`
	Action          string `json:"action"`
	Description     string `json:"description"`
	RequestMethod   string `json:"requestMethod"`
	RequestPath     string `json:"requestPath"`
	RoutePattern    string `json:"routePattern"`
	UserAgent       string `json:"userAgent"`
	RequestData     string `json:"requestData"`
	ResponseCode    int32  `json:"responseCode"`
	ResultStatus    string `json:"resultStatus"`
	TraceId         string `json:"traceId"`
	VisibilityScope string `json:"visibilityScope"`
	Extra           string `json:"extra"`
}

// Normalize 规范化登录日志分页参数
func (r *ListLoginLogsRequest) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 10
	}
}

// Normalize 规范化操作日志分页参数
func (r *ListOperationLogsRequest) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 10
	}
}

// GetStartTimeUnix 获取登录日志查询开始时间戳
func (r *ListLoginLogsRequest) GetStartTimeUnix() (int64, error) {
	return parseLocalTime(r.StartTime)
}

// GetEndTimeUnix 获取登录日志查询结束时间戳
func (r *ListLoginLogsRequest) GetEndTimeUnix() (int64, error) {
	return parseLocalTime(r.EndTime)
}

// GetStartTimeUnix 获取操作日志查询开始时间戳
func (r *ListOperationLogsRequest) GetStartTimeUnix() (int64, error) {
	return parseLocalTime(r.StartTime)
}

// GetEndTimeUnix 获取操作日志查询结束时间戳
func (r *ListOperationLogsRequest) GetEndTimeUnix() (int64, error) {
	return parseLocalTime(r.EndTime)
}

// parseLocalTime 将 "2006-01-02 15:04:05" 格式的时间字符串按上海时区（UTC+8）解析为 Unix 时间戳
func parseLocalTime(s string) (int64, error) {
	if s == "" {
		return time.Time{}.Unix(), nil
	}

	t := utils.ParseTime(&s, time.Time{})

	return t.Unix(), nil
}

// ToLoginLogVO 将 protobuf 登录日志转换为视图对象
func ToLoginLogVO(item *pb.LoginLog) *LoginLogVO {
	if item == nil {
		return nil
	}
	return &LoginLogVO{
		Id:           item.Id,
		CreatedAt:    item.CreatedAt,
		UserId:       item.UserId,
		Username:     item.Username,
		UserType:     item.UserType,
		TerminalType: item.TerminalType,
		LoginType:    item.LoginType,
		LoginStatus:  item.LoginStatus,
		FailReason:   item.FailReason,
		RequestPath:  item.RequestPath,
		Ip:           item.Ip,
		UserAgent:    item.UserAgent,
		TraceId:      item.TraceId,
		Extra:        item.Extra,
	}
}

// ToOperationLogVO 将 protobuf 操作日志转换为视图对象
func ToOperationLogVO(item *pb.OperationLog) *OperationLogVO {
	if item == nil {
		return nil
	}
	return &OperationLogVO{
		Id:              item.Id,
		CreatedAt:       item.CreatedAt,
		UserId:          item.UserId,
		Username:        item.Username,
		UserType:        item.UserType,
		TerminalType:    item.TerminalType,
		Module:          item.Module,
		Action:          item.Action,
		Description:     item.Description,
		RequestMethod:   item.RequestMethod,
		RequestPath:     item.RequestPath,
		RoutePattern:    item.RoutePattern,
		UserAgent:       item.UserAgent,
		RequestData:     item.RequestData,
		ResponseCode:    item.ResponseCode,
		ResultStatus:    item.ResultStatus,
		TraceId:         item.TraceId,
		VisibilityScope: item.VisibilityScope,
		Extra:           item.Extra,
	}
}
