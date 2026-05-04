package service

import (
	"context"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"gorm.io/gorm"
)

// CreateLoginLog 创建登录日志
func (s *UserService) CreateLoginLog(ctx context.Context, req *pb.CreateLoginLogRequest) (*pb.CreateLoginLogResponse, error) {
	logRecord := &model.UserLoginLog{
		UserID:       strPtr(req.UserId),
		Username:     strPtr(req.Username),
		UserType:     strPtr(req.UserType),
		TerminalType: defaultString(req.TerminalType, "member_console"),
		LoginType:    defaultString(req.LoginType, "username"),
		LoginStatus:  defaultString(req.LoginStatus, "failed"),
		FailReason:   strPtr(req.FailReason),
		RequestPath:  strPtr(req.RequestPath),
		IP:           strPtr(req.Ip),
		UserAgent:    strPtr(req.UserAgent),
		TraceID:      strPtr(req.TraceId),
		Extra:        bytesOrNil(req.Extra),
	}
	if err := s.db.WithContext(ctx).Create(logRecord).Error; err != nil {
		return nil, err
	}
	return &pb.CreateLoginLogResponse{}, nil
}

// CreateOperationLog 创建操作日志
func (s *UserService) CreateOperationLog(ctx context.Context, req *pb.CreateOperationLogRequest) (*pb.CreateOperationLogResponse, error) {
	logRecord := &model.UserOperationLog{
		UserID:          req.UserId,
		Username:        strPtr(req.Username),
		UserType:        strPtr(req.UserType),
		TerminalType:    defaultString(req.TerminalType, "member_console"),
		Module:          defaultString(req.Module, ""),
		Action:          defaultString(req.Action, ""),
		Description:     defaultString(req.Description, "操作日志"),
		RequestMethod:   defaultString(req.RequestMethod, "POST"),
		RequestPath:     defaultString(req.RequestPath, "/"),
		RoutePattern:    strPtr(req.RoutePattern),
		UserAgent:       strPtr(req.UserAgent),
		IP:              strPtr(req.Ip),
		RequestData:     bytesOrNil(req.RequestData),
		ResponseCode:    req.ResponseCode,
		ResultStatus:    defaultString(req.ResultStatus, "success"),
		TraceID:         strPtr(req.TraceId),
		VisibilityScope: defaultString(req.VisibilityScope, "both"),
		Extra:           bytesOrNil(req.Extra),
	}
	if err := s.db.WithContext(ctx).Create(logRecord).Error; err != nil {
		return nil, err
	}
	return &pb.CreateOperationLogResponse{}, nil
}

// ListLoginLogs 分页查询登录日志
func (s *UserService) ListLoginLogs(ctx context.Context, req *pb.ListLoginLogsRequest) (*pb.ListLoginLogsResponse, error) {
	page, pageSize := normalizePagination(req.Pagination)
	query := s.db.WithContext(ctx).Model(&model.UserLoginLog{})

	if req.UserId != "" {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.LoginStatus != "" {
		query = query.Where("login_status = ?", req.LoginStatus)
	}
	if req.LoginType != "" {
		query = query.Where("login_type = ?", req.LoginType)
	}
	if req.TerminalType != "" {
		query = query.Where("terminal_type = ?", req.TerminalType)
	}
	if req.Ip != "" {
		query = query.Where("ip = ?", req.Ip)
	}
	query = applyTimeRange(query, req.StartTime, req.EndTime)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []model.UserLoginLog
	if err := query.Order("created_at DESC").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&records).Error; err != nil {
		return nil, err
	}

	items := make([]*pb.LoginLog, 0, len(records))
	for i := range records {
		items = append(items, toPBLoginLog(&records[i]))
	}

	return &pb.ListLoginLogsResponse{
		Logs: items,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: calcTotalPages(total, pageSize),
		},
	}, nil
}

// ListOperationLogs 分页查询操作日志
func (s *UserService) ListOperationLogs(ctx context.Context, req *pb.ListOperationLogsRequest) (*pb.ListOperationLogsResponse, error) {
	page, pageSize := normalizePagination(req.Pagination)
	query := s.db.WithContext(ctx).Model(&model.UserOperationLog{})

	if req.UserId != "" {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.TargetUserId != "" {
		query = query.Where("target_user_id = ?", req.TargetUserId)
	}
	if req.Module != "" {
		query = query.Where("\"module\" = ?", req.Module)
	}
	if req.Action != "" {
		query = query.Where("action = ?", req.Action)
	}
	if req.TerminalType != "" {
		query = query.Where("terminal_type = ?", req.TerminalType)
	}
	if req.VisibilityScope != "" {
		query = query.Where("visibility_scope = ?", req.VisibilityScope)
	}
	query = applyTimeRange(query, req.StartTime, req.EndTime)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []model.UserOperationLog
	if err := query.Order("created_at DESC").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&records).Error; err != nil {
		return nil, err
	}

	items := make([]*pb.OperationLog, 0, len(records))
	for i := range records {
		items = append(items, toPBOperationLog(&records[i]))
	}

	return &pb.ListOperationLogsResponse{
		Logs: items,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: calcTotalPages(total, pageSize),
		},
	}, nil
}

// normalizePagination 规范化分页参数
func normalizePagination(p *pb.PaginationRequest) (int32, int32) {
	page := int32(1)
	pageSize := int32(10)
	if p != nil {
		if p.Page > 0 {
			page = p.Page
		}
		if p.PageSize > 0 {
			pageSize = p.PageSize
		}
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// calcTotalPages 计算总页数
func calcTotalPages(total int64, pageSize int32) int32 {
	if total == 0 || pageSize <= 0 {
		return 0
	}
	return int32((total + int64(pageSize) - 1) / int64(pageSize))
}

// applyTimeRange 为查询追加时间范围过滤
func applyTimeRange(query *gorm.DB, startTime, endTime int64) *gorm.DB {
	if startTime > 0 {
		query = query.Where("created_at >= ?", time.Unix(startTime, 0))
	}
	if endTime > 0 {
		query = query.Where("created_at <= ?", time.Unix(endTime, 0))
	}
	return query
}

// toPBLoginLog 将登录日志模型转换为 protobuf 结构
func toPBLoginLog(record *model.UserLoginLog) *pb.LoginLog {
	return &pb.LoginLog{
		Id:           record.ID.String(),
		CreatedAt:    record.CreatedAt.Format(time.DateTime),
		UserId:       deref(record.UserID),
		Username:     deref(record.Username),
		UserType:     deref(record.UserType),
		TerminalType: record.TerminalType,
		LoginType:    record.LoginType,
		LoginStatus:  record.LoginStatus,
		FailReason:   deref(record.FailReason),
		RequestPath:  deref(record.RequestPath),
		Ip:           deref(record.IP),
		UserAgent:    deref(record.UserAgent),
		TraceId:      deref(record.TraceID),
		Extra:        string(record.Extra),
	}
}

// toPBOperationLog 将操作日志模型转换为 protobuf 结构
func toPBOperationLog(record *model.UserOperationLog) *pb.OperationLog {
	return &pb.OperationLog{
		Id:              record.ID.String(),
		CreatedAt:       record.CreatedAt.Format(time.DateTime),
		UserId:          record.UserID,
		Username:        deref(record.Username),
		UserType:        deref(record.UserType),
		TerminalType:    record.TerminalType,
		Module:          record.Module,
		Action:          record.Action,
		Description:     record.Description,
		RequestMethod:   record.RequestMethod,
		RequestPath:     record.RequestPath,
		RoutePattern:    deref(record.RoutePattern),
		UserAgent:       deref(record.UserAgent),
		Ip:              deref(record.IP),
		RequestData:     string(record.RequestData),
		ResponseCode:    record.ResponseCode,
		ResultStatus:    record.ResultStatus,
		TraceId:         deref(record.TraceID),
		VisibilityScope: record.VisibilityScope,
		Extra:           string(record.Extra),
	}
}

// strPtr 将非空字符串转为指针
func strPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// deref 安全获取字符串指针值
func deref(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// defaultString 返回非空值，空字符串时使用默认值
func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// bytesOrNil 将非空字符串转为字节切片
func bytesOrNil(v string) []byte {
	if v == "" {
		return nil
	}
	return []byte(v)
}
