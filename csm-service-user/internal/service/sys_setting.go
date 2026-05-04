package service

import (
	"context"
	"errors"
	"time"

	"csm-common/errorx"
	"csm-common/global"
	"csm-common/log"
	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type SysSettingService struct {
	pb.UnimplementedSysSettingServiceServer
	db     *gorm.DB
	logger *log.Logger
}

func NewSysSettingService() *SysSettingService {
	return &SysSettingService{
		db:     global.CSMDB,
		logger: log.GetLogger(),
	}
}

// GetSysSettingList 获取系统设置列表
func (s *SysSettingService) GetSysSettingList(ctx context.Context, req *pb.GetSysSettingListRequest) (*pb.GetSysSettingListResponse, error) {
	page := int32(1)
	pageSize := int32(10)
	if req.Pagination != nil {
		if req.Pagination.Page > 0 {
			page = req.Pagination.Page
		}
		if req.Pagination.PageSize > 0 {
			pageSize = req.Pagination.PageSize
		}
	}

	query := s.db.WithContext(ctx).Model(&model.SystemSetting{})
	if req.SettingKey != "" {
		query = query.Where("setting_key LIKE ?", "%"+req.SettingKey+"%")
	}
	if req.SettingTitle != "" {
		query = query.Where("setting_title LIKE ?", "%"+req.SettingTitle+"%")
	}
	if req.GroupName != "" {
		query = query.Where("group_name = ?", req.GroupName)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		s.logger.WithTraceID(ctx).Error("[系统设置] 查询总数失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询系统设置失败")
	}

	var rows []model.SystemSetting
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&rows).Error
	if err != nil {
		s.logger.WithTraceID(ctx).Error("[系统设置] 查询列表失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询系统设置失败")
	}

	items := make([]*pb.SysSetting, 0, len(rows))
	for i := range rows {
		items = append(items, modelSysSettingToPb(&rows[i]))
	}

	return &pb.GetSysSettingListResponse{
		SysSettingIst: items,
		Pagination: &pb.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: int32((total + int64(pageSize) - 1) / int64(pageSize)),
		},
	}, nil
}

// GetSysSetting 通过 id 或 setting_key 查询单个
func (s *SysSettingService) GetSysSetting(ctx context.Context, req *pb.GetSysSettingRequest) (*pb.GetSysSettingResponse, error) {
	if req.Id == "" && req.SettingKey == "" {
		return nil, errorx.New(10000, "id和setting_key不能同时为空")
	}

	query := s.db.WithContext(ctx).Model(&model.SystemSetting{})
	if req.Id != "" {
		query = query.Where("id = ?", req.Id)
	}
	if req.SettingKey != "" {
		query = query.Where("setting_key = ?", req.SettingKey)
	}

	var row model.SystemSetting
	err := query.First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.New(10013, "系统设置不存在")
		}
		s.logger.WithTraceID(ctx).Error("[系统设置] 查询详情失败", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, "查询系统设置失败")
	}

	return &pb.GetSysSettingResponse{SysSetting: modelSysSettingToPb(&row)}, nil
}

// UpdateSysSetting 更新系统设置
func (s *SysSettingService) UpdateSysSetting(ctx context.Context, req *pb.UpdateSysSettingRequest) (*pb.UpdateSysSettingResponse, error) {
	if req.Id == "" {
		return nil, errorx.New(10000, "id不能为空")
	}
	if req.SettingValue == "" {
		return nil, errorx.New(10000, "setting_value不能为空")
	}

	updates := map[string]interface{}{
		"setting_value": req.SettingValue,
		"remark":        req.Remark,
	}

	res := s.db.WithContext(ctx).Model(&model.SystemSetting{}).Where("id = ?", req.Id).Updates(updates)
	if res.Error != nil {
		s.logger.WithTraceID(ctx).Error("[系统设置] 更新失败", zap.Error(res.Error))
		return nil, errorx.New(errorx.CodeInternalError, "更新系统设置失败")
	}
	if res.RowsAffected == 0 {
		return nil, errorx.New(10013, "系统设置不存在")
	}

	return &pb.UpdateSysSettingResponse{}, nil
}

func modelSysSettingToPb(m *model.SystemSetting) *pb.SysSetting {
	if m == nil {
		return nil
	}
	return &pb.SysSetting{
		Id:           m.ID.String(),
		CreatedAt:    m.CreatedAt.Format(time.DateTime),
		UpdatedAt:    m.UpdatedAt.Format(time.DateTime),
		SettingTitle: m.SettingTitle,
		SettingKey:   m.SettingKey,
		SettingValue: m.SettingValue,
		GroupName:    m.GroupName,
		Description:  m.Description,
		Remark:       m.Remark,
	}
}
