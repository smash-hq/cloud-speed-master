package service

import (
	"context"

	"csm-common/enums"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
	"github.com/cloud-speed/csm-service-resource/internal/model"
	"gorm.io/gorm"
)

// DeployService 部署服务 - 统一入口
type DeployService struct {
	repository *model.DeploymentTaskRepo
	cdnRepo    *model.CDNDomainRepo
	db         *gorm.DB
}

// NewDeployService 创建部署服务
func NewDeployService(db *gorm.DB) *DeployService {
	return &DeployService{
		repository: model.NewDeploymentTaskRepo(db),
		cdnRepo:    model.NewCDNDomainRepo(db),
		db:         db,
	}
}

// GetTask 获取任务详情
func (s *DeployService) GetTask(ctx context.Context, taskID string) (*model.DeploymentTask, error) {
	return s.repository.GetByID(ctx, taskID)
}

// CreateTask 创建任务记录
func (s *DeployService) CreateTask(ctx context.Context, task *model.DeploymentTask) error {
	return s.repository.Create(ctx, task)
}

// StartTaskWorker 启动任务订阅工作器
func (s *DeployService) StartTaskWorker(ctx context.Context, consumer ...string) error {
	name := ""
	if len(consumer) > 0 {
		name = consumer[0]
	}
	worker := NewDeployWorker(s.db, name)
	return worker.Start(ctx)
}

// ============================================================================
// 资源创建（按 resourceType 分发到不同表）
// ============================================================================

// CreateResourceByType 根据明确的资源类型创建记录
func (s *DeployService) CreateResourceByType(ctx context.Context, resourceType enums.ResourceType, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	switch resourceType {
	case enums.ResourceTypeCDN:
		return s.createCDN(ctx, req)
	case enums.ResourceTypeDNS:
		return s.createDNS(ctx, req)
	case enums.ResourceTypeZone:
		return s.createZone(ctx, req)
	case enums.ResourceTypeCert:
		return s.createCert(ctx, req)
	default:
		return nil, nil // 无需创建资源记录的资源类型
	}
}

// createCDN 创建 CDN 资源记录
func (s *DeployService) createCDN(ctx context.Context, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	cdn := &model.CDNDomain{
		Domain: req.Domain,
		Status: enums.DeployStateTypeCreating,
		UserID: req.UserID,
		Vendor: req.Vendor,
	}
	if err := s.cdnRepo.Create(ctx, cdn); err != nil {
		return nil, err
	}
	return &dto.CreateResourceResponse{
		ResourceID:   cdn.ID.String(),
		ResourceType: string(enums.ResourceTypeCDN),
	}, nil
}

// createDNS 创建 DNS 记录
func (s *DeployService) createDNS(ctx context.Context, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	// TODO: 实现 DNS 记录创建
	return nil, nil
}

// createZone 创建 DNS 区域记录
func (s *DeployService) createZone(ctx context.Context, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	// TODO: 实现 Zone 创建
	return nil, nil
}

// createCert 创建证书记录（如果需要）
func (s *DeployService) createCert(ctx context.Context, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	// TODO: 实现证书记录创建
	return nil, nil
}

// UpdateResourceTaskID 更新资源的当前任务 ID（根据资源类型分发）
func (s *DeployService) UpdateResourceTaskID(ctx context.Context, resourceType enums.ResourceType, resourceID, taskID string) error {
	switch resourceType {
	case enums.ResourceTypeCDN:
		return s.cdnRepo.UpdateTaskID(ctx, resourceID, taskID)
	default:
		return nil
	}
}

// UpdateCDNOnSuccess 更新 CDN 部署成功状态
func (s *DeployService) UpdateCDNOnSuccess(ctx context.Context, id, externalID, cname, taskID string) error {
	return s.cdnRepo.UpdateOnSuccess(ctx, id, externalID, cname, taskID)
}

// UpdateCDNOnFailed 更新 CDN 部署失败状态
func (s *DeployService) UpdateCDNOnFailed(ctx context.Context, id, errorMsg, taskID string) error {
	return s.cdnRepo.UpdateOnFailed(ctx, id, errorMsg, taskID)
}

// ============================================================================
// 任务创建（通用）
// ============================================================================

// buildTask 构建任务模型（通用逻辑）
func (s *DeployService) buildTask(req *dto.CreateTaskRequest) *model.DeploymentTask {
	dbTask := &model.DeploymentTask{
		UserID:         req.UserID,
		TaskName:       req.Operation,
		PrimaryVendor:  req.Vendor,
		PrimaryAccount: req.AccountID,
		VendorType:     enums.CloudVendorType(req.Vendor),
		ResourceType:   enums.ResourceType(req.ResourceType),
		Status:         enums.DeployStateTypePending,
		TaskSource:     req.TaskSource,
		Context:        req.Context,
	}

	// 设置关联的内部资源记录 ID
	if req.ResourceID != "" {
		switch enums.ResourceType(req.ResourceType) {
		case enums.ResourceTypeCDN:
			dbTask.CDNID = req.ResourceID
			// 未来扩展其他资源类型
		}
	}

	return dbTask
}

// CreateTaskForOperation 创建任务记录（非事务）
func (s *DeployService) CreateTaskForOperation(ctx context.Context, req *dto.CreateTaskRequest) (*dto.CreateTaskResponse, error) {
	dbTask := s.buildTask(req)

	if err := s.repository.Create(ctx, dbTask); err != nil {
		return nil, err
	}
	return &dto.CreateTaskResponse{TaskID: dbTask.ID.String()}, nil
}

// ============================================================================
// 事务：资源 + 任务创建
// ============================================================================

// CreateResourceAndTaskInTransaction 在事务中创建资源记录和任务记录（保证数据一致性）
func (s *DeployService) CreateResourceAndTaskInTransaction(
	ctx context.Context,
	req *dto.CreateResourceAndTaskRequest,
) (*dto.CreateResourceAndTaskResponse, error) {
	var resp dto.CreateResourceAndTaskResponse

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 创建资源记录（如果需要）
		if req.Resource != nil {
			resourceType := enums.ResourceType(req.Task.ResourceType)
			resourceResp, err := s.createResourceInTx(ctx, tx, resourceType, req.Resource)
			if err != nil {
				return err
			}
			resp.Resource = resourceResp

			// 将资源 ID 传递给任务
			req.Task.ResourceID = resourceResp.ResourceID
		}

		// 2. 创建任务记录（关联资源 ID）
		var err error
		resp.Task, err = s.createTaskInTx(ctx, tx, req.Task)
		return err
	})
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// createResourceInTx 在事务中根据类型创建资源记录
func (s *DeployService) createResourceInTx(ctx context.Context, tx *gorm.DB, resourceType enums.ResourceType, req *dto.CreateResourceRequest) (*dto.CreateResourceResponse, error) {
	switch resourceType {
	case enums.ResourceTypeCDN:
		cdn := &model.CDNDomain{
			Domain: req.Domain,
			Status: enums.DeployStateTypeCreating,
			UserID: req.UserID,
			Vendor: req.Vendor,
		}
		if err := tx.Create(cdn).Error; err != nil {
			return nil, err
		}
		return &dto.CreateResourceResponse{
			ResourceID:   cdn.ID.String(),
			ResourceType: string(enums.ResourceTypeCDN),
		}, nil

	case enums.ResourceTypeZone:
		// TODO: 实现 Zone 创建
		return nil, nil

	case enums.ResourceTypeDNS:
		// TODO: 实现 DNS 创建
		return nil, nil

	default:
		return nil, nil
	}
}

// createTaskInTx 在事务中创建任务记录
func (s *DeployService) createTaskInTx(ctx context.Context, tx *gorm.DB, req *dto.CreateTaskRequest) (*dto.CreateTaskResponse, error) {
	dbTask := s.buildTask(req)

	if err := tx.Create(dbTask).Error; err != nil {
		return nil, err
	}
	return &dto.CreateTaskResponse{TaskID: dbTask.ID.String()}, nil
}
