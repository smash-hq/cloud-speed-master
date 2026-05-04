package model

import (
	"context"
	"csm-common/db"
	"csm-common/enums"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// JSONMap 通用 JSON 对象类型
type JSONMap map[string]interface{}

// Value 实现 driver.Valuer 接口，用于数据库写入
func (j JSONMap) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现 sql.Scanner 接口，用于数据库读取
func (j *JSONMap) Scan(value any) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok || len(bytes) == 0 {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

type Accounts struct {
	VendorType enums.CloudVendorType `gorm:"column:vendor_type;size:50;comment:云厂商类型"`
	AccountID  string                `gorm:"column:account_id;size:36;index;not null;comment:云厂商账号 ID"`
}

// Value 实现 driver.Valuer 接口，用于数据库写入
func (a Accounts) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan 实现 sql.Scanner 接口，用于数据库读取
func (a *Accounts) Scan(value any) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok || len(bytes) == 0 {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// DeploymentTask 部署任务
type DeploymentTask struct {
	db.CommonModel

	// 基本信息
	UserID   string `gorm:"column:user_id;size:36;index;not null;comment:用户 ID"`
	TaskName string `gorm:"column:task_name;size:200;comment:任务名称"`

	// 任务源数据（完整保存原始 Task 信息，用于 worker 执行时解析）
	TaskSource JSONMap `gorm:"column:task_source;type:jsonb;not null;comment:原始任务信息"`

	// 关联的内部资源记录 ID（我们平台自己的 CDN 域名记录 ID）
	CDNID string `gorm:"column:cdn_id;size:36;index;comment:关联的内部 CDN 域名记录 ID"`

	// 是否需要轮询通知, 目前云厂商为 AWS 的 CDN 网站部署需要轮询通知
	Notify bool `gorm:"column:notify;default:false;comment:是否需要轮询通知"`

	PrimaryVendor  string                `gorm:"column:primary_vendor;size:50;comment:主云厂商类型"`
	PrimaryAccount string                `gorm:"column:primary_account;size:36;comment:主云厂商账号 ID"`
	VendorType     enums.CloudVendorType `gorm:"column:vendor_type;size:50;comment:云厂商类型"`
	VendorRegion   string                `gorm:"column:vendor_region;size:100;comment:区域"`
	ResourceType   enums.ResourceType    `gorm:"column:resource_type;size:50;index;not null;comment:资源类型"`

	// 多账号信息（JSON 存储）
	Accounts Accounts `gorm:"column:accounts;type:jsonb;comment:涉及的云厂商账号ID"`

	// 状态管理
	Status      enums.DeployStateType `gorm:"column:status;size:20;default:'Pending';index;comment:任务状态"`
	CurrentStep string                `gorm:"column:current_step;size:100;comment:当前步骤代码"`

	// 上下文
	Context JSONMap `gorm:"column:context;type:jsonb;not null;comment:执行上下文"`

	// 构建后的任务步骤详情（任务执行结束时填充，记录实际执行的步骤信息）
	TaskSteps JSONMap `gorm:"column:task_steps;type:jsonb;comment:构建后的任务步骤详情"`

	// 终态信息
	DeploymentResult

	// 时间
	StartedAt      *time.Time `gorm:"column:started_at;comment:开始时间"`
	CompletedAt    *time.Time `gorm:"column:completed_at;comment:完成时间"`
	TimeoutSeconds int32      `gorm:"column:timeout_seconds;default:1800;comment:超时时间"`
}

// DeploymentResult 部署结果
type DeploymentResult struct {
	ErrorMessage string  `gorm:"column:error_message;type:text;comment:错误信息"`
	ErrorStep    string  `gorm:"column:error_step;size:100;comment:出错步骤"`
	FinalOutputs JSONMap `gorm:"column:final_outputs;type:jsonb;comment:最终输出"`
	CompletedBy  string  `gorm:"column:completed_by;size:36;comment:完成者"`
}

func (DeploymentTask) TableName() string {
	return "deployment_task"
}

// ============================================================================
// DeploymentTaskRepo 部署任务仓储
// ============================================================================

// DeploymentTaskRepo 部署任务数据访问层
type DeploymentTaskRepo struct {
	db *gorm.DB
}

// NewDeploymentTaskRepo 创建部署任务数据访问实例
func NewDeploymentTaskRepo(db *gorm.DB) *DeploymentTaskRepo {
	return &DeploymentTaskRepo{db: db}
}

// Repo 任务仓储接口
type Repo interface {
	// Create 创建部署任务
	Create(ctx context.Context, task *DeploymentTask) error

	// GetByID 根据主键 UUID 获取部署任务
	GetByID(ctx context.Context, id string) (*DeploymentTask, error)

	// UpdateStatus 更新任务状态
	UpdateStatus(ctx context.Context, id string, status enums.DeployStateType, errorMessage, errorStep string) error

	// UpdateResult 更新任务结果
	UpdateResult(ctx context.Context, id string, result *DeploymentResult) error

	// UpdateCurrentStep 更新当前执行步骤
	UpdateCurrentStep(ctx context.Context, id string, step string) error
}

// Create 创建部署任务
func (r *DeploymentTaskRepo) Create(ctx context.Context, task *DeploymentTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID 根据主键 UUID 获取部署任务
func (r *DeploymentTaskRepo) GetByID(ctx context.Context, id string) (*DeploymentTask, error) {
	var task DeploymentTask
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("deployment task not found")
		}
		return nil, err
	}
	return &task, nil
}

// UpdateStatus 更新任务状态
func (r *DeploymentTaskRepo) UpdateStatus(ctx context.Context, id string, status enums.DeployStateType, errorMessage, errorStep string) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	// 状态为 Deploying 时记录开始时间
	if status == enums.DeployStateTypeDeploying {
		updates["started_at"] = time.Now()
	}

	// 终态时记录完成时间
	if status == enums.DeployStateTypeActivate || status == enums.DeployStateTypeFailed {
		updates["completed_at"] = time.Now()
	}

	// 记录错误信息
	if errorMessage != "" {
		updates["error_message"] = errorMessage
	}
	if errorStep != "" {
		updates["error_step"] = errorStep
	}

	return r.db.WithContext(ctx).Model(&DeploymentTask{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateResult 更新任务结果
func (r *DeploymentTaskRepo) UpdateResult(ctx context.Context, id string, result *DeploymentResult) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}

	if result.ErrorMessage != "" {
		updates["error_message"] = result.ErrorMessage
	}
	if result.ErrorStep != "" {
		updates["error_step"] = result.ErrorStep
	}
	if result.FinalOutputs != nil {
		updates["final_outputs"] = result.FinalOutputs
	}
	if result.CompletedBy != "" {
		updates["completed_by"] = result.CompletedBy
	}

	return r.db.WithContext(ctx).Model(&DeploymentTask{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateCurrentStep 更新当前执行步骤
func (r *DeploymentTaskRepo) UpdateCurrentStep(ctx context.Context, id string, step string) error {
	return r.db.WithContext(ctx).Model(&DeploymentTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"current_step": step,
			"updated_at":   time.Now(),
		}).Error
}

// UpdateTaskSteps 更新任务步骤详情（任务执行结束时调用）
func (r *DeploymentTaskRepo) UpdateTaskSteps(ctx context.Context, id string, steps JSONMap) error {
	return r.db.WithContext(ctx).Model(&DeploymentTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"task_steps": steps,
			"updated_at": time.Now(),
		}).Error
}

// Delete 删除部署任务（软删除）
func (r *DeploymentTaskRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&DeploymentTask{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("deployment task not found")
	}
	return nil
}

// List 查询部署任务列表（支持分页和筛选）
func (r *DeploymentTaskRepo) List(ctx context.Context, userID string, status enums.DeployStateType, resourceType enums.ResourceType, page, pageSize int32) ([]*DeploymentTask, int64, error) {
	query := r.db.WithContext(ctx).Model(&DeploymentTask{})

	// 用户筛选
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	// 状态筛选
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 资源类型筛选
	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页参数校验
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 分页查询
	var result []*DeploymentTask
	offset := (page - 1) * pageSize
	err := query.Offset(int(offset)).Limit(int(pageSize)).Order("created_at DESC").Find(&result).Error
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}
