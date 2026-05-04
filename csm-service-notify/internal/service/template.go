package service

import (
	"context"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"csm-protocol/pb"
	"fmt"

	"github.com/cloud-speed/csm-service-notify/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Template 通知模板管理服务
type Template struct {
	repo     model.TemplateRepository
	renderer EmailRenderer
}

// NewTemplateService 创建通知模板管理服务
func NewTemplateService(repo model.TemplateRepository) *Template {
	return &Template{repo: repo}
}

// CreateTemplate 创建通知模板
func (s *Template) CreateTemplate(ctx context.Context, req *pb.CreateTemplateRequest) (*pb.TemplateDetail, error) {
	form := &model.TemplateForm{
		Name:        req.Name,
		Type:        enums.TemplateType(req.Type),
		Channel:     enums.NotifyType(req.Channel),
		Title:       req.Title,
		Content:     req.Content,
		Lang:        req.Lang,
		Description: req.Description,
		ExtraData:   convertMapToString(req.ExtraData),
	}
	if req.Enabled {
		enabled := true
		form.Enabled = &enabled
	}

	tpl, err := s.repo.Create(ctx, form)
	if err != nil {
		log.GetLogger().Error("failed to create template", zap.Error(err))
		return nil, errorx.InternalError("failed to create template")
	}

	return s.toPBTemplateDetail(tpl), nil
}

// UpdateTemplate 更新通知模板
func (s *Template) UpdateTemplate(ctx context.Context, req *pb.UpdateTemplateRequest) (*pb.TemplateDetail, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.InvalidParam("invalid template id format")
	}

	form := &model.TemplateForm{
		ID:          id,
		Name:        req.Name,
		Type:        enums.TemplateType(req.Type),
		Channel:     enums.NotifyType(req.Channel),
		Title:       req.Title,
		Content:     req.Content,
		Lang:        req.Lang,
		Description: req.Description,
		ExtraData:   convertMapToString(req.ExtraData),
	}
	if req.Enabled != nil {
		form.Enabled = req.Enabled
	}

	tpl, err := s.repo.Update(ctx, form)
	if err != nil {
		log.GetLogger().Error("failed to update template", zap.Error(err))
		return nil, errorx.InternalError("failed to update template")
	}

	return s.toPBTemplateDetail(tpl), nil
}

// DeleteTemplate 删除通知模板
func (s *Template) DeleteTemplate(ctx context.Context, req *pb.DeleteTemplateRequest) error {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return errorx.InvalidParam("invalid template id format")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	return nil
}

// GetTemplate 获取通知模板详情
func (s *Template) GetTemplate(ctx context.Context, req *pb.GetTemplateRequest) (*pb.TemplateDetail, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.InvalidParam("invalid template id format")
	}

	tpl, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("template", req.Id)
	}

	return s.toPBTemplateDetail(tpl), nil
}

// ListTemplates 查询通知模板列表
func (s *Template) ListTemplates(ctx context.Context, req *pb.ListTemplatesRequest) ([]*pb.Template, int64, error) {
	filter := model.TemplateFilter{
		ID:       req.Id,
		Type:     enums.TemplateType(req.Type),
		Channel:  enums.NotifyType(req.Channel),
		Lang:     req.Lang,
		Name:     req.Name,
		Page:     req.Pagination.Page,
		PageSize: req.Pagination.PageSize,
	}

	if req.Enabled != nil {
		filter.Enabled = req.Enabled
	}

	templates, total, err := s.repo.List(ctx, filter)
	if err != nil {
		log.GetLogger().Error("failed to list templates", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list templates")
	}

	result := make([]*pb.Template, 0, len(templates))
	for _, t := range templates {
		result = append(result, s.toPBTemplate(t))
	}

	return result, total, nil
}

// SetTemplateStatus 设置通知模板状态
func (s *Template) SetTemplateStatus(ctx context.Context, req *pb.SetTemplateStatusRequest) (bool, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return false, errorx.InvalidParam("invalid template id format")
	}

	if err := s.repo.SetStatus(ctx, id, req.Enabled); err != nil {
		log.GetLogger().Error("failed to set template status", zap.Error(err))
		return false, errorx.InternalError("failed to set template status")
	}

	return req.Enabled, nil
}

// ToggleTemplateStatus 切换通知模板状态
func (s *Template) ToggleTemplateStatus(ctx context.Context, req *pb.ToggleTemplateStatusRequest) (bool, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return false, errorx.InvalidParam("invalid template id format")
	}

	enabled, err := s.repo.ToggleStatus(ctx, id)
	if err != nil {
		log.GetLogger().Error("failed to toggle template status", zap.Error(err))
		return false, errorx.InternalError("failed to toggle template status")
	}

	return enabled, nil
}

// GetTemplateByTypeAndChannel 根据类型和渠道获取模板
func (s *Template) GetTemplateByTypeAndChannel(ctx context.Context, req *pb.GetTemplateByTypeAndChannelRequest) (*pb.TemplateDetail, error) {
	var tpl *model.Template
	var err error

	if req.Lang != "" {
		tpl, err = s.repo.GetByTypeChannelLang(ctx, enums.TemplateType(req.Type), enums.NotifyType(req.Channel), req.Lang)
	} else {
		tpl, err = s.repo.GetByTypeAndChannel(ctx, enums.TemplateType(req.Type), enums.NotifyType(req.Channel))
	}

	if err != nil {
		log.GetLogger().Error("failed to get template", zap.Error(err))
		return nil, errorx.InternalError("failed to get template")
	}
	if tpl == nil {
		return nil, errorx.NotFound("template", fmt.Sprintf("type=%s channel=%s lang=%s", req.Type, req.Channel, req.Lang))
	}

	return s.toPBTemplateDetail(tpl), nil
}

func (s *Template) RenderTemplate(ctx context.Context, req *pb.RenderTemplateRequest) (string, string, error) {
	var tpl *model.Template
	var err error

	id, parseErr := uuid.Parse(req.Id)
	if parseErr != nil {
		return "", "", errorx.InvalidParam("invalid template id format")
	}
	tpl, err = s.repo.GetByID(ctx, id)

	if err != nil {
		return "", "", errorx.NotFound("template", req.Id)
	}
	if tpl == nil {
		return "", "", errorx.NotFound("template", "")
	}

	// 构建变量映射
	vars := make(map[string]string, len(req.Variables))
	for k, v := range req.Variables {
		vars[k] = v
	}

	content, err := s.renderer.Render(req.Id, tpl.Content, req.Variables)
	return content, tpl.Name, nil
}

// toPBTemplate 将 model.Template 转换为 pb.Template
func (s *Template) toPBTemplate(t *model.Template) *pb.Template {
	if t == nil {
		return nil
	}

	return &pb.Template{
		Id:          t.ID.String(),
		Name:        t.Name,
		Type:        string(t.Type),
		Channel:     string(t.Channel),
		Title:       t.Title,
		Enabled:     t.Enabled,
		Lang:        t.Lang,
		Version:     t.Version,
		Description: t.Description,
		CreatedAt:   t.CreatedAt.Unix(),
		UpdatedAt:   t.UpdatedAt.Unix(),
	}
}

// toPBTemplateDetail 将 model.Template 转换为 pb.TemplateDetail
func (s *Template) toPBTemplateDetail(t *model.Template) *pb.TemplateDetail {
	if t == nil {
		return nil
	}

	return &pb.TemplateDetail{
		Id:          t.ID.String(),
		Name:        t.Name,
		Type:        string(t.Type),
		Channel:     string(t.Channel),
		Title:       t.Title,
		Content:     t.Content,
		Enabled:     t.Enabled,
		Lang:        t.Lang,
		Version:     t.Version,
		Description: t.Description,
		ExtraData:   convertStringToMap(t.ExtraData),
		CreatedAt:   t.CreatedAt.Unix(),
		UpdatedAt:   t.UpdatedAt.Unix(),
	}
}
