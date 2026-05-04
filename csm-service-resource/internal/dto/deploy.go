package dto

import "github.com/cloud-speed/csm-service-resource/internal/model"

// CreateResourceRequest 创建资源记录的请求（通用，按 resourceType 分发到不同表）
type CreateResourceRequest struct {
	UserID     string        // 用户 ID
	Vendor     string        // 云厂商类型
	AccountID  string        // 云厂商账号 ID
	Domain     string        // 域名/区域名
	Name       string        // 资源名称（DNS 记录名等）
	ExternalID string        // 外部资源 ID（如果已有）
	Extra      model.JSONMap // 额外参数（根据不同资源类型灵活传递）
}

// CreateResourceResponse 创建资源记录的响应
type CreateResourceResponse struct {
	ResourceID   string // 内部资源记录 ID
	ResourceType string // 资源类型：cdn, dns, zone, cert
}

// CreateTaskRequest 创建任务的请求（通用，与资源类型无关）
type CreateTaskRequest struct {
	UserID       string        // 用户 ID
	Operation    string        // 操作类型
	Vendor       string        // 云厂商类型
	AccountID    string        // 云厂商账号 ID
	ResourceID   string        // 关联的内部资源记录 ID（可选）
	ResourceType string        // 资源类型
	TaskSource   model.JSONMap // 原始任务信息
	Context      model.JSONMap // 执行上下文
}

// CreateTaskResponse 创建任务的响应
type CreateTaskResponse struct {
	TaskID string
}

// CreateResourceAndTaskRequest 在事务中创建资源和任务的请求
type CreateResourceAndTaskRequest struct {
	Resource *CreateResourceRequest // 资源创建请求（可选，有些操作不需要创建资源记录）
	Task     *CreateTaskRequest     // 任务创建请求
}

// CreateResourceAndTaskResponse 在事务中创建资源和任务的响应
type CreateResourceAndTaskResponse struct {
	Resource *CreateResourceResponse // 资源创建响应（如果创建了资源）
	Task     *CreateTaskResponse     // 任务创建响应
}
