package service

import (
	"context"
	"csm-common/errorx"
	"csm-common/log"
	"encoding/json"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-notify/internal/model"
	"go.uber.org/zap"
)

// Bulletin 公告管理服务
type Bulletin struct {
	repo model.BulletinRepository
}

// NewBulletinService 创建公告管理服务
func NewBulletinService(repo model.BulletinRepository) *Bulletin {
	return &Bulletin{
		repo: repo,
	}
}

// CreateBulletin 创建公告
func (s *Bulletin) CreateBulletin(ctx context.Context, req *pb.CreateBulletinRequest) (*pb.BulletinDetail, error) {
	// 构建创建参数
	data := &model.BulletinCreate{
		Title:       req.Title,
		Content:     req.Content,
		Summary:     req.Summary,
		CoverImage:  req.CoverImage,
		IsPublished: req.IsPublished,
		IsPopup:     req.IsPopup,
		Priority:    req.Priority,
		Author:      req.Author,
		TargetType:  req.TargetType,
		ExtraData:   convertMapToString(req.ExtraData),
	}

	// 处理时间字段
	if req.StartAt > 0 {
		data.StartAt = new(time.Unix(req.StartAt, 0))
	}
	if req.EndAt > 0 {
		data.EndAt = new(time.Unix(req.EndAt, 0))
	}

	// 创建公告
	bulletin, err := s.repo.Create(data)
	if err != nil {
		log.GetLogger().Error("failed to create bulletin", zap.Error(err))
		return nil, errorx.InternalError("failed to create bulletin")
	}

	return toPBBulletinDetail(bulletin), nil
}

// UpdateBulletin 更新公告
func (s *Bulletin) UpdateBulletin(ctx context.Context, req *pb.UpdateBulletinRequest) (*pb.BulletinDetail, error) {
	// 构建更新参数
	data := &model.BulletinUpdate{
		ID:         req.Id,
		Title:      req.Title,
		Content:    req.Content,
		Summary:    req.Summary,
		CoverImage: req.CoverImage,
		Author:     req.Author,
		TargetType: req.TargetType,
		ExtraData:  convertMapToString(req.ExtraData),
	}

	// 处理可选字段
	if req.IsPublished != nil {
		data.IsPublished = req.IsPublished
	}
	if req.IsPopup != nil {
		data.IsPopup = req.IsPopup
	}
	if req.Priority != nil {
		data.Priority = req.Priority
	}

	// 处理时间字段
	if req.StartAt > 0 {
		data.StartAt = new(time.Unix(req.StartAt, 0))
	}
	if req.EndAt > 0 {
		data.EndAt = new(time.Unix(req.EndAt, 0))
	}

	// 更新公告
	bulletin, err := s.repo.Update(data)
	if err != nil {
		log.GetLogger().Error("failed to update bulletin", zap.Error(err))
		return nil, errorx.InternalError("failed to update bulletin")
	}

	return toPBBulletinDetail(bulletin), nil
}

// DeleteBulletin 删除公告
func (s *Bulletin) DeleteBulletin(ctx context.Context, req *pb.DeleteBulletinRequest) error {
	err := s.repo.Delete(req.Id)
	if err != nil {
		log.GetLogger().Error("failed to delete bulletin", zap.Error(err))
		return errorx.InternalError("failed to delete bulletin")
	}
	return nil
}

// GetBulletin 获取公告详情
func (s *Bulletin) GetBulletin(ctx context.Context, req *pb.GetBulletinRequest) (*pb.BulletinDetail, error) {
	bulletin, err := s.repo.GetByID(req.Id)
	if err != nil {
		return nil, errorx.NotFound("bulletin", req.Id)
	}

	// 增加浏览次数
	_ = s.repo.IncrementViewCount(req.Id)

	return toPBBulletinDetail(bulletin), nil
}

// ListBulletins 查询公告列表
func (s *Bulletin) ListBulletins(ctx context.Context, req *pb.ListBulletinsRequest) ([]*pb.Bulletin, int64, error) {
	filter := model.BulletinFilter{
		ID:         req.Id,
		Page:       req.Pagination.Page,
		PageSize:   req.Pagination.PageSize,
		TargetType: req.TargetType,
	}

	// 处理可选过滤条件
	if req.IsPublished != nil {
		filter.IsPublished = req.IsPublished
	}
	if req.IsPopup != nil {
		filter.IsPopup = req.IsPopup
	}
	if req.StartTime > 0 {
		filter.StartAt = new(time.Unix(req.StartTime, 0))
	}
	if req.EndTime > 0 {
		filter.EndAt = new(time.Unix(req.EndTime, 0))
	}
	if req.Title != "" {
		filter.Title = req.Title
	}

	bulletins, total, err := s.repo.List(filter)
	if err != nil {
		log.GetLogger().Error("failed to list bulletins", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list bulletins")
	}

	result := make([]*pb.Bulletin, 0, len(bulletins))
	for _, b := range bulletins {
		result = append(result, toPBBulletin(b))
	}

	return result, total, nil
}

// GetPopupBulletin 获取弹窗公告
func (s *Bulletin) GetPopupBulletin(ctx context.Context, req *pb.GetPopupBulletinRequest) (*pb.BulletinDetail, error) {
	bulletin, err := s.repo.GetPopupBulletin()
	if err != nil {
		return nil, errorx.NotFound("popup bulletin", "")
	}

	return toPBBulletinDetail(bulletin), nil
}

// ListPublishedBulletins 查询已发布的公告列表（用户端接口）
func (s *Bulletin) ListPublishedBulletins(ctx context.Context, req *pb.ListPublishedBulletinsRequest) ([]*pb.Bulletin, int64, error) {
	filter := model.BulletinFilter{
		Page:       req.Pagination.Page,
		PageSize:   req.Pagination.PageSize,
		TargetType: req.TargetType,
	}
	if req.Title != "" {
		filter.Title = req.Title
	}

	// 处理时间范围筛选
	if req.StartTime > 0 {
		filter.StartAt = new(time.Unix(req.StartTime, 0))
	}
	if req.EndTime > 0 {
		filter.EndAt = new(time.Unix(req.EndTime, 0))
	}

	// 按弹窗状态筛选
	if req.IsPopup != nil {
		filter.IsPopup = req.IsPopup
	}

	bulletins, total, err := s.repo.ListPublished(filter)
	if err != nil {
		log.GetLogger().Error("failed to list published bulletins", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list published bulletins")
	}

	result := make([]*pb.Bulletin, 0, len(bulletins))
	for _, b := range bulletins {
		result = append(result, toPBBulletin(b))
	}

	return result, total, nil
}

// toPBBulletin 将 model.Bulletin 转换为 pb.Bulletin
func toPBBulletin(b *model.Bulletin) *pb.Bulletin {
	if b == nil {
		return nil
	}

	resp := &pb.Bulletin{
		Id:          b.ID.String(),
		Title:       b.Title,
		Summary:     b.Summary,
		CoverImage:  b.CoverImage,
		IsPublished: b.IsPublished,
		IsPopup:     b.IsPopup,
		Priority:    b.Priority,
		ViewCount:   b.ViewCount,
		Author:      b.Author,
		TargetType:  b.TargetType,
		CreatedAt:   b.CreatedAt.Unix(),
		UpdatedAt:   b.UpdatedAt.Unix(),
	}

	if b.PublishedAt != nil {
		resp.PublishedAt = b.PublishedAt.Unix()
	}
	if b.StartAt != nil {
		resp.StartAt = b.StartAt.Unix()
	}
	if b.EndAt != nil {
		resp.EndAt = b.EndAt.Unix()
	}

	return resp
}

// toPBBulletinDetail 将 model.Bulletin 转换为 pb.BulletinDetail
func toPBBulletinDetail(b *model.Bulletin) *pb.BulletinDetail {
	if b == nil {
		return nil
	}

	resp := &pb.BulletinDetail{
		Id:          b.ID.String(),
		Title:       b.Title,
		Content:     b.Content,
		Summary:     b.Summary,
		CoverImage:  b.CoverImage,
		IsPublished: b.IsPublished,
		IsPopup:     b.IsPopup,
		Priority:    b.Priority,
		ViewCount:   b.ViewCount,
		Author:      b.Author,
		TargetType:  b.TargetType,
		ExtraData:   convertStringToMap(b.ExtraData),
		CreatedAt:   b.CreatedAt.Unix(),
		UpdatedAt:   b.UpdatedAt.Unix(),
	}

	if b.PublishedAt != nil {
		resp.PublishedAt = b.PublishedAt.Unix()
	}
	if b.StartAt != nil {
		resp.StartAt = b.StartAt.Unix()
	}
	if b.EndAt != nil {
		resp.EndAt = b.EndAt.Unix()
	}

	return resp
}

// convertMapToString 将 map[string]string 转换为 JSON 字符串
func convertMapToString(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	jsonBytes, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(jsonBytes)
}

// convertStringToMap 将 JSON 字符串转换为 map[string]string
func convertStringToMap(s string) map[string]string {
	if s == "" {
		return make(map[string]string)
	}
	var m map[string]string
	err := json.Unmarshal([]byte(s), &m)
	if err != nil {
		return make(map[string]string)
	}
	return m
}
