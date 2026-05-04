package handler

import (
	"context"

	"csm-protocol/pb"
)

// CreateTemplate 创建通知模板
func (s *Notify) CreateTemplate(ctx context.Context, req *pb.CreateTemplateRequest) (*pb.CreateTemplateResponse, error) {
	tpl, err := s.templateService.CreateTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.CreateTemplateResponse{
		Header:   newHeader(ctx),
		Template: tpl,
	}, nil
}

// UpdateTemplate 更新通知模板
func (s *Notify) UpdateTemplate(ctx context.Context, req *pb.UpdateTemplateRequest) (*pb.UpdateTemplateResponse, error) {
	tpl, err := s.templateService.UpdateTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateTemplateResponse{
		Header:   newHeader(ctx),
		Template: tpl,
	}, nil
}

// DeleteTemplate 删除通知模板
func (s *Notify) DeleteTemplate(ctx context.Context, req *pb.DeleteTemplateRequest) (*pb.DeleteTemplateResponse, error) {
	err := s.templateService.DeleteTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.DeleteTemplateResponse{
		Header: newHeader(ctx),
	}, nil
}

// GetTemplate 获取通知模板详情
func (s *Notify) GetTemplate(ctx context.Context, req *pb.GetTemplateRequest) (*pb.GetTemplateResponse, error) {
	tpl, err := s.templateService.GetTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.GetTemplateResponse{
		Header:   newHeader(ctx),
		Template: tpl,
	}, nil
}

// ListTemplates 查询通知模板列表
func (s *Notify) ListTemplates(ctx context.Context, req *pb.ListTemplatesRequest) (*pb.ListTemplatesResponse, error) {
	templates, total, err := s.templateService.ListTemplates(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListTemplatesResponse{
		Header:    newHeader(ctx),
		Templates: templates,
		Pagination: &pb.PaginationResponse{
			Total:      total,
			Page:       req.Pagination.Page,
			PageSize:   req.Pagination.PageSize,
			TotalPages: int32((total + int64(req.Pagination.PageSize) - 1) / int64(req.Pagination.PageSize)),
		},
	}, nil
}

// SetTemplateStatus 设置通知模板状态
func (s *Notify) SetTemplateStatus(ctx context.Context, req *pb.SetTemplateStatusRequest) (*pb.SetTemplateStatusResponse, error) {
	enabled, err := s.templateService.SetTemplateStatus(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.SetTemplateStatusResponse{
		Header:  newHeader(ctx),
		Enabled: enabled,
	}, nil
}

// ToggleTemplateStatus 切换通知模板状态
func (s *Notify) ToggleTemplateStatus(ctx context.Context, req *pb.ToggleTemplateStatusRequest) (*pb.ToggleTemplateStatusResponse, error) {
	enabled, err := s.templateService.ToggleTemplateStatus(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ToggleTemplateStatusResponse{
		Header:  newHeader(ctx),
		Enabled: enabled,
	}, nil
}

// GetTemplateByTypeAndChannel 根据类型和渠道获取模板
func (s *Notify) GetTemplateByTypeAndChannel(ctx context.Context, req *pb.GetTemplateByTypeAndChannelRequest) (*pb.GetTemplateByTypeAndChannelResponse, error) {
	tpl, err := s.templateService.GetTemplateByTypeAndChannel(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.GetTemplateByTypeAndChannelResponse{
		Header:   newHeader(ctx),
		Template: tpl,
	}, nil
}

// RenderTemplate 渲染模板
func (s *Notify) RenderTemplate(ctx context.Context, req *pb.RenderTemplateRequest) (*pb.RenderTemplateResponse, error) {
	content, title, err := s.templateService.RenderTemplate(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.RenderTemplateResponse{
		Header:  newHeader(ctx),
		Title:   title,
		Content: content,
	}, nil
}
