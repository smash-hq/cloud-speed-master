package handler

import (
	"context"
	"time"

	"csm-common/csm_ctx"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"csm-common/task"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-resource/internal/dto"
	"github.com/cloud-speed/csm-service-resource/internal/model"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/structpb"
)

// ExecuteResourceTask 通用资源操作入口
// 调用方只需传入 task 信息（operation + account_id + params），服务端负责入队异步执行，返回 task_id
func (h *ResourceHandler) ExecuteResourceTask(ctx context.Context, req *pb.ExecuteResourceTaskRequest) (*pb.ExecuteResourceTaskResponse, error) {
	logger := log.GetLogger().With(zap.Any("task", req.Task))
	logger.Info("ExecuteResourceTask called")

	if req.Task == nil {
		return nil, errorx.InvalidParam("task is required")
	}

	if req.Task.Operation == "" {
		return nil, errorx.InvalidParam("task.operation is required")
	}

	operation := enums.Operation(req.Task.Operation)
	userID := csm_ctx.GetUserID(ctx)

	// 解析参数获取域名（用于 CDN 创建场景）
	params := protoAnyToMap(req.Task.Params)
	domain := extractDomain(params)

	var resourceID, taskID string
	resourceType := operation.GetResourceType()

	// 对于需要创建资源记录的操作，使用事务创建资源 + Task
	if needsResourceRecord(operation) && domain != "" {
		req := &dto.CreateResourceAndTaskRequest{
			Resource: &dto.CreateResourceRequest{
				UserID:    userID,
				Vendor:    req.Task.Vendor,
				AccountID: req.Task.AccountId,
				Domain:    domain,
			},
			Task: &dto.CreateTaskRequest{
				UserID:       userID,
				Operation:    operation.String(),
				Vendor:       req.Task.Vendor,
				AccountID:    req.Task.AccountId,
				ResourceType: string(resourceType),
				TaskSource:   buildTaskSource(req.Task),
				Context:      buildContext(req.Task.Params),
			},
		}

		resp, err := h.deployService.CreateResourceAndTaskInTransaction(ctx, req)
		if err != nil {
			logger.Error("create resource and task failed", zap.Error(err))
			return nil, err
		}
		if resp.Resource != nil {
			resourceID = resp.Resource.ResourceID
		}
		taskID = resp.Task.TaskID
		logger = logger.With(zap.String("resource_id", resourceID), zap.String("task_id", taskID))
		logger.Info("resource and task created in transaction")
	} else {
		// 不需要创建资源记录的操作，直接创建任务
		resp, err := h.deployService.CreateTaskForOperation(ctx, &dto.CreateTaskRequest{
			UserID:       userID,
			Operation:    operation.String(),
			Vendor:       req.Task.Vendor,
			AccountID:    req.Task.AccountId,
			ResourceType: string(resourceType),
			TaskSource:   buildTaskSource(req.Task),
			Context:      buildContext(req.Task.Params),
		})
		if err != nil {
			logger.Error("create task record failed", zap.Error(err))
			return nil, err
		}
		taskID = resp.TaskID
		logger = logger.With(zap.String("task_id", taskID))
	}

	// 构建队列任务并入队
	queue := task.GetQueue()
	t := task.Task{
		ID:        taskID,
		UserID:    userID,
		Vendor:    enums.CloudVendorType(req.Task.Vendor),
		Operation: operation,
		AccountID: req.Task.AccountId,
		Params:    buildTaskParams(req.Task.Params),
		CreatedAt: time.Now(),
	}

	// 如果有内部资源记录 ID，加入任务参数供 worker 使用
	if resourceID != "" {
		t.Params["resource_id"] = resourceID
		t.Params["resource_type"] = string(resourceType)
	}

	if err := queue.EnqueueTask(ctx, t); err != nil {
		logger.Error("enqueue ExecuteResourceTask failed", zap.Error(err))
		return nil, errorx.New(errorx.CodeInternalError, err.Error())
	}

	// 发布 Pending 状态（此时已有数据库 ID）
	if err := queue.PublishResult(ctx, task.Result{
		Type:     enums.OperateMessage,
		ID:       taskID,
		UserID:   userID,
		Status:   enums.DeployStateTypePending,
		Data:     nil,
		Datetime: time.Now().Format("2006-01-02 15:04:05"),
	}); err != nil {
		logger.Error("publish ExecuteResourceTask result failed", zap.Error(err))
	}

	logger.Info("ExecuteResourceTask enqueued")

	return &pb.ExecuteResourceTaskResponse{
		Header: newHeader(ctx),
		TaskId: taskID,
		Status: string(enums.DeployStateTypePending),
	}, nil
}

// extractDomain 从参数中提取域名
func extractDomain(params model.JSONMap) string {
	if params == nil {
		return ""
	}
	// 尝试多个可能的域名字段名
	for _, key := range []string{"domain", "Domain", "name", "Name"} {
		if v, ok := params[key]; ok {
			if domain, ok := v.(string); ok && domain != "" {
				return domain
			}
		}
	}
	return ""
}

// buildTaskSource 构建任务源数据
func buildTaskSource(reqTask *pb.ResourceTask) model.JSONMap {
	source := model.JSONMap{
		"operation":  reqTask.Operation,
		"vendor":     reqTask.Vendor,
		"account_id": reqTask.AccountId,
	}
	if reqTask.Params != nil {
		source["params"] = protoAnyToMap(reqTask.Params)
	}
	return source
}

// buildContext 构建执行上下文
func buildContext(anyParams *anypb.Any) model.JSONMap {
	if anyParams == nil {
		return nil
	}
	return protoAnyToMap(anyParams)
}

// buildTaskParams 构建队列任务参数
func buildTaskParams(anyParams *anypb.Any) map[string]any {
	if anyParams == nil {
		return nil
	}
	result := protoAnyToMap(anyParams)
	if result == nil {
		return nil
	}
	// 确保返回 map[string]any 类型
	params := make(map[string]any, len(result))
	for k, v := range result {
		params[k] = v
	}
	return params
}

// protoAnyToMap 将 google.protobuf.Any 转换为 map[string]interface{}
func protoAnyToMap(a *anypb.Any) model.JSONMap {
	if a == nil {
		return nil
	}
	// 尝试解包为 structpb.Struct
	var s structpb.Struct
	if err := a.UnmarshalTo(&s); err != nil {
		log.GetLogger().Error("unmarshal proto.Any to struct failed", zap.Error(err))
		return nil
	}
	return s.AsMap()
}

// needsResourceRecord 判断该操作是否需要先创建资源记录
func needsResourceRecord(op enums.Operation) bool {
	switch op {
	case enums.OpCDNCreate:
		return true
	// 未来扩展其他资源类型
	default:
		return false
	}
}
