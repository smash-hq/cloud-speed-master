package model

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"csm-common/db"
	"csm-common/enums"

	"gorm.io/gorm"
)

// DeployStep 部署步骤（与服务层 service.DeployStep 结构一致）
type DeployStep struct {
	Vendor    enums.CloudVendorType `json:"vendor"`
	AccountID string                `json:"accountId"`
	Operation enums.Operation       `json:"operation"`
	Resource  struct {
		ID   string `json:"id"`   // 资源 ID（如 zone_id, site_id, cert_id）
		Name string `json:"name"` // 资源名称（如 domain）
	} `json:"resource"`
	Data *string `json:"data,omitempty"`
}

// DeploymentTaskStep 部署任务步骤
type DeploymentTaskStep struct {
	db.CommonModel

	// 关联的任务
	TaskID string `gorm:"column:task_id;size:36;index;not null;comment:关联的部署任务ID"`

	// 步骤基本信息
	StepIndex int                   `gorm:"column:step_index;not null;comment:步骤顺序"`
	Vendor    enums.CloudVendorType `gorm:"column:vendor;size:50;comment:云厂商"`
	Operation enums.Operation       `gorm:"column:operation;size:100;comment:操作类型"`

	// 资源信息（执行后填充）
	ResourceID   string `gorm:"column:resource_id;size:255;comment:云厂商返回的资源ID"`
	ResourceName string `gorm:"column:resource_name;size:255;comment:资源名称"`

	// 执行配置
	Data JSONMap `gorm:"column:data;type:jsonb;comment:执行配置数据"`

	// 执行状态
	Status      enums.DeployStateType `gorm:"column:status;size:20;default:'Pending';comment:步骤状态"`
	ErrorMsg    string                `gorm:"column:error_msg;type:text;comment:错误信息"`
	StartedAt   *time.Time            `gorm:"column:started_at;comment:开始时间"`
	CompletedAt *time.Time            `gorm:"column:completed_at;comment:完成时间"`

	// 输出信息（执行后填充，如云厂商返回的详细信息）
	Output JSONMap `gorm:"column:output;type:jsonb;comment:执行输出信息"`

	// 回滚信息
	IsRolledBack bool       `gorm:"column:is_rolled_back;default:false;comment:是否已回滚"`
	RollbackMsg  string     `gorm:"column:rollback_msg;type:text;comment:回滚结果信息"`
	RollbackAt   *time.Time `gorm:"column:rollback_at;comment:回滚时间"`
}

// TableName 指定表名
func (DeploymentTaskStep) TableName() string {
	return "deployment_task_step"
}

// ============================================================================
// DeploymentTaskStepRepo 部署任务步骤仓储
// ============================================================================

// DeploymentTaskStepRepo 部署任务步骤数据访问层
type DeploymentTaskStepRepo struct {
	db *gorm.DB
}

// NewDeploymentTaskStepRepo 创建部署任务步骤仓储实例
func NewDeploymentTaskStepRepo(db *gorm.DB) *DeploymentTaskStepRepo {
	return &DeploymentTaskStepRepo{db: db}
}

// CreateBatch 批量创建步骤记录
func (r *DeploymentTaskStepRepo) CreateBatch(ctx context.Context, taskID string, steps []DeployStep) error {
	if len(steps) == 0 {
		return nil
	}

	records := make([]DeploymentTaskStep, 0, len(steps))
	for i, step := range steps {
		data, _ := json.Marshal(step.Data)
		var dataMap JSONMap
		if len(data) > 0 {
			_ = json.Unmarshal(data, &dataMap)
		}

		record := DeploymentTaskStep{
			TaskID:       taskID,
			StepIndex:    i,
			Vendor:       step.Vendor,
			Operation:    step.Operation,
			ResourceID:   step.Resource.ID,
			ResourceName: step.Resource.Name,
			Data:         dataMap,
			Status:       enums.DeployStateTypePending,
		}
		records = append(records, record)
	}

	return r.db.WithContext(ctx).Create(&records).Error
}

// GetByID 根据 ID 获取步骤记录
func (r *DeploymentTaskStepRepo) GetByID(ctx context.Context, id string) (*DeploymentTaskStep, error) {
	var step DeploymentTaskStep
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&step).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("task step not found")
		}
		return nil, err
	}
	return &step, nil
}

// GetByTaskID 获取任务的所有步骤
func (r *DeploymentTaskStepRepo) GetByTaskID(ctx context.Context, taskID string) ([]*DeploymentTaskStep, error) {
	var steps []*DeploymentTaskStep
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("step_index ASC").Find(&steps).Error
	return steps, err
}

// UpdateStatus 更新步骤状态
func (r *DeploymentTaskStepRepo) UpdateStatus(ctx context.Context, id string, status enums.DeployStateType) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	// 设置开始时间
	if status == enums.DeployStateTypeDeploying {
		now := time.Now()
		updates["started_at"] = now
	}

	// 设置完成时间
	if status == enums.DeployStateTypeActivate || status == enums.DeployStateTypeFailed {
		now := time.Now()
		updates["completed_at"] = now
	}

	return r.db.WithContext(ctx).Model(&DeploymentTaskStep{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateOnSuccess 更新步骤执行成功
func (r *DeploymentTaskStepRepo) UpdateOnSuccess(ctx context.Context, id, resourceID, resourceName string, output JSONMap) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":        enums.DeployStateTypeActivate,
		"resource_id":   resourceID,
		"resource_name": resourceName,
		"output":        output,
		"completed_at":  now,
		"updated_at":    now,
	}
	return r.db.WithContext(ctx).Model(&DeploymentTaskStep{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateOnFailed 更新步骤执行失败
func (r *DeploymentTaskStepRepo) UpdateOnFailed(ctx context.Context, id, errorMsg string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&DeploymentTaskStep{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       enums.DeployStateTypeFailed,
			"error_msg":    errorMsg,
			"started_at":   now,
			"completed_at": now,
			"updated_at":   now,
		}).Error
}

// UpdateOnRolledBack 更新步骤回滚状态
func (r *DeploymentTaskStepRepo) UpdateOnRolledBack(ctx context.Context, id, rollbackMsg string, success bool) error {
	now := time.Now()
	updates := map[string]interface{}{
		"is_rolled_back": true,
		"rollback_msg":   rollbackMsg,
		"rollback_at":    now,
		"updated_at":     now,
	}
	return r.db.WithContext(ctx).Model(&DeploymentTaskStep{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// DeleteByTaskID 删除任务的所有步骤
func (r *DeploymentTaskStepRepo) DeleteByTaskID(ctx context.Context, taskID string) error {
	return r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&DeploymentTaskStep{}).Error
}
