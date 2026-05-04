package service

import (
	"context"
	"csm-common/db_redis"
	"csm-common/enums"
	"csm-common/log"
	resourcetask "csm-common/task"
	"fmt"
	"time"

	"github.com/cloud-speed/csm-service-resource/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DeployWorker 任务订阅和处理工作器
//
// 处理流程:
//
//	订阅 Redis Stream -> 获取/创建 DB 记录 -> 更新状态为 Deploying
//	-> 构建 Task 对象 -> 逐步执行（每步更新 DB）
//	-> 异步轮询（如需要）-> 标记最终状态 + 推送结果
type DeployWorker struct {
	db       *gorm.DB
	repo     *model.DeploymentTaskRepo
	stepRepo *model.DeploymentTaskStepRepo
	cdnRepo  *model.CDNDomainRepo
	notify   *DeployNotifier
	consumer string
}

// NewDeployWorker 创建任务工作器
func NewDeployWorker(db *gorm.DB, consumer string) *DeployWorker {
	if consumer == "" {
		consumer = "resource-worker-1"
	}
	repo := model.NewDeploymentTaskRepo(db)
	stepRepo := model.NewDeploymentTaskStepRepo(db)
	cdnRepo := model.NewCDNDomainRepo(db)
	return &DeployWorker{
		db:       db,
		repo:     repo,
		stepRepo: stepRepo,
		cdnRepo:  cdnRepo,
		notify:   NewDeployNotifier(repo, cdnRepo),
		consumer: consumer,
	}
}

// Start 启动任务订阅和处理工作器（阻塞调用）
func (w *DeployWorker) Start(ctx context.Context) error {
	resourcetask.New(db_redis.GetRedis())

	taskChan, err := resourcetask.GetQueue().SubscribeTasks(ctx, w.consumer)
	if err != nil {
		return fmt.Errorf("subscribe tasks failed: %w", err)
	}

	log.GetLogger().InfoF("[DeployWorker] started, waiting for tasks...")

	for {
		select {
		case <-ctx.Done():
			log.GetLogger().InfoF("[DeployWorker] stopping")
			return ctx.Err()
		case queueTask := <-taskChan:
			if queueTask == nil {
				continue
			}
			go w.processTask(context.Background(), queueTask)
		}
	}
}

// processTask 处理单个任务
func (w *DeployWorker) processTask(ctx context.Context, qt *resourcetask.Task) {
	defer func() {
		if r := recover(); r != nil {
			log.GetLogger().ErrorF("[DeployWorker][%s] panic recovered: %v", qt.ID, r)
			// 尝试更新任务状态为失败
			w.notify.TaskFailed(ctx, qt.ID, fmt.Errorf("task panic: %v", r))
		}
	}()

	log.GetLogger().InfoF("[DeployWorker] processing task %s, operation: %s", qt.ID, qt.Operation)

	// 1. 查询数据库记录
	dbTask, err := w.repo.GetByID(ctx, qt.ID)
	if err != nil {
		log.GetLogger().ErrorF("[DeployWorker][%s] failed to get task record: %v", qt.ID, err)
		// 通知失败，避免任务永久卡在 Pending 状态
		w.notify.TaskFailed(ctx, qt.ID, fmt.Errorf("failed to get task record: %w", err))
		return
	}

	// 2. 更新状态为执行中（仅更新 DB）
	w.notify.StatusChanged(ctx, dbTask.ID.String(), enums.DeployStateTypeDeploying)

	// 3. 构建并执行任务
	if err := w.runTask(ctx, qt, dbTask); err != nil {
		log.GetLogger().ErrorF("[DeployWorker][%s] task failed: %v", dbTask.ID.String(), err)
		return
	}

	log.GetLogger().InfoF("[DeployWorker][%s] completed", dbTask.ID.String())
}

// runTask 构建 Task 对象并执行
func (w *DeployWorker) runTask(ctx context.Context, qt *resourcetask.Task, dbTask *model.DeploymentTask) error {
	execTask := w.buildTask(qt)
	if execTask == nil {
		log.GetLogger().ErrorF("[DeployWorker][%s] failed to build task", dbTask.ID.String())
		return fmt.Errorf("failed to build task")
	}

	taskID := dbTask.ID.String()
	log.GetLogger().InfoF("[DeployWorker][%s] building task: \n%s", taskID, execTask.String())

	// 序列化步骤计划（静态快照，任务结束时统一写入）
	stepsJSON := buildStepsJSON(execTask.Steps)
	defer func() {
		_ = w.repo.UpdateTaskSteps(ctx, taskID, model.JSONMap{"steps": stepsJSON})
	}()

	// 如果有内部 CDN 记录 ID，先解析为云厂商资源 ID
	if dbTask.CDNID != "" {
		cdn, err := w.cdnRepo.GetByID(ctx, dbTask.CDNID)
		if err != nil {
			log.GetLogger().Warn("failed to get CDN domain", zap.Error(err))
		} else if cdn != nil && cdn.ExternalID != "" {
			log.GetLogger().Info("resolved CDN external_id from database",
				zap.String("cdn_id", dbTask.CDNID),
				zap.String("external_id", cdn.ExternalID))
			(*execTask.Metadata)["site_id"] = cdn.ExternalID
		}
	}

	// 批量创建步骤记录
	stepRecords := make([]model.DeployStep, len(execTask.Steps))
	for i, s := range execTask.Steps {
		stepRecords[i] = model.DeployStep{
			Vendor:    s.Vendor,
			AccountID: s.AccountID,
			Operation: s.Operation,
			Resource: struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}{ID: s.Resource.ID, Name: s.Resource.Name},
			Data: s.Data,
		}
	}
	if err := w.stepRepo.CreateBatch(ctx, taskID, stepRecords); err != nil {
		log.GetLogger().Warn("failed to create step records, step tracking disabled", zap.Error(err))
	}

	// 提前获取所有步骤记录并建索引（避免 N+1 查询）
	stepDBRecords, _ := w.stepRepo.GetByTaskID(ctx, taskID)
	stepIndexMap := make(map[int]*model.DeploymentTaskStep, len(stepDBRecords))
	for _, s := range stepDBRecords {
		stepIndexMap[s.StepIndex] = s
	}

	// 逐步执行
	for i := range execTask.Steps {
		execTask.currentStepIndex = i
		execTask.Step = execTask.Steps[i]

		stepName := execTask.Step.Operation.String()
		currentStepRecord := stepIndexMap[i]

		// 更新当前步骤到 DB（用于追踪进度）
		_ = w.repo.UpdateCurrentStep(ctx, taskID, stepName)

		// 更新步骤状态为执行中
		if currentStepRecord != nil {
			_ = w.stepRepo.UpdateStatus(ctx, currentStepRecord.ID.String(), enums.DeployStateTypeDeploying)
		}

		// 执行步骤
		siteInfo, err := execTask.executeSingleStep(ctx)
		if err != nil {
			if currentStepRecord != nil {
				_ = w.stepRepo.UpdateOnFailed(ctx, currentStepRecord.ID.String(), err.Error())
			}
			w.notify.TaskFailed(ctx, taskID, err)
			w.rollbackTask(ctx, taskID, execTask)
			return fmt.Errorf("step %d (%s) failed: %w", i, stepName, err)
		}

		// 更新步骤状态为成功
		if currentStepRecord != nil {
			var resourceID, resourceName string
			output := model.JSONMap{}
			if siteInfo != nil {
				resourceID = siteInfo.ID
				resourceName = siteInfo.Domain
				output["site_id"] = siteInfo.ID
				output["cname"] = siteInfo.CNAME
			}
			_ = w.stepRepo.UpdateOnSuccess(ctx, currentStepRecord.ID.String(), resourceID, resourceName, output)
		}

		if siteInfo != nil {
			execTask.SiteInfo = siteInfo
			execTask.NeedPoll = true
		}
	}

	// 异步轮询（如 AWS CloudFront）
	if execTask.NeedPoll {
		timeout := int(dbTask.TimeoutSeconds)
		if timeout <= 0 {
			timeout = 1800
		}
		_ = w.repo.UpdateCurrentStep(ctx, taskID, "waiting_deployment")
		if _, err := execTask.WaitForComplete(ctx, timeout); err != nil {
			w.notify.TaskFailed(ctx, taskID, err)
			w.rollbackTask(ctx, taskID, execTask)
			return fmt.Errorf("wait for deployment failed: %w", err)
		}
	}

	w.notify.TaskCompleted(ctx, taskID, execTask.Metadata)
	return nil
}

// rollbackTask 回滚任务
func (w *DeployWorker) rollbackTask(ctx context.Context, taskID string, execTask *DeployTask) {
	log.GetLogger().InfoF("[DeployWorker] starting rollback for task %s", taskID)

	// 获取所有步骤记录并建索引
	stepRecords, err := w.stepRepo.GetByTaskID(ctx, taskID)
	if err != nil {
		log.GetLogger().Warn("failed to get steps for rollback", zap.Error(err))
	}
	stepIndexMap := make(map[int]*model.DeploymentTaskStep, len(stepRecords))
	for _, s := range stepRecords {
		stepIndexMap[s.StepIndex] = s
	}

	// 执行回滚，根据每个步骤的回滚结果独立更新状态
	for _, result := range execTask.Rollback(ctx) {
		stepRecord := stepIndexMap[result.StepIndex]
		if stepRecord == nil {
			continue
		}
		msg := "rollback completed"
		if !result.Success {
			msg = fmt.Sprintf("rollback failed: %v", result.Error)
		}
		_ = w.stepRepo.UpdateOnRolledBack(ctx, stepRecord.ID.String(), msg, result.Success)
	}
}

// DeployNotifier 任务状态通知器
type DeployNotifier struct {
	repo    *model.DeploymentTaskRepo
	cdnRepo *model.CDNDomainRepo
}

// NewDeployNotifier 创建通知器
func NewDeployNotifier(repo *model.DeploymentTaskRepo, cdnRepo *model.CDNDomainRepo) *DeployNotifier {
	return &DeployNotifier{repo: repo, cdnRepo: cdnRepo}
}

// TaskCompleted 任务执行成功 - 更新 DB 结果 + 推送通知 + 更新 CDN 状态
func (n *DeployNotifier) TaskCompleted(ctx context.Context, taskID string, metadata *map[string]string) {
	result := &model.DeploymentResult{
		FinalOutputs: metadataToJSONMap(metadata),
		CompletedBy:  "system",
	}
	if err := n.repo.UpdateStatus(ctx, taskID, enums.DeployStateTypeActivate, "", ""); err != nil {
		log.GetLogger().Error("failed to update task status to Activate", zap.Error(err), zap.String("task_id", taskID))
	}
	if err := n.repo.UpdateResult(ctx, taskID, result); err != nil {
		log.GetLogger().Error("failed to update task result", zap.Error(err), zap.String("task_id", taskID))
	}

	// 更新 CDN 资源状态
	n.updateCDNOnSuccess(ctx, taskID, metadata)

	n.publish(ctx, taskID, enums.DeployStateTypeActivate, "")
}

// updateCDNOnSuccess 更新 CDN 资源状态为成功
func (n *DeployNotifier) updateCDNOnSuccess(ctx context.Context, taskID string, metadata *map[string]string) {
	if metadata == nil {
		return
	}

	// 从 metadata 中获取云厂商返回的资源 ID
	externalID := (*metadata)["site_id"] // 云厂商返回的 CDN 资源 ID
	cname := (*metadata)["cname"]

	// 从任务记录中获取内部 CDN 记录 ID
	dbTask, err := n.repo.GetByID(ctx, taskID)
	if err != nil {
		log.GetLogger().Warn("failed to get task for CDN update", zap.Error(err))
		return
	}

	if dbTask.CDNID == "" {
		return
	}

	// 更新 CDN 记录：设置云厂商返回的 external_id、cname 等信息
	if err := n.cdnRepo.UpdateOnSuccess(ctx, dbTask.CDNID, externalID, cname, taskID); err != nil {
		log.GetLogger().Error("failed to update CDN on success", zap.Error(err), zap.String("cdn_id", dbTask.CDNID))
	} else {
		log.GetLogger().Info("CDN deployment completed",
			zap.String("cdn_id", dbTask.CDNID),    // 我们内部的 CDN 记录 ID
			zap.String("external_id", externalID)) // 云厂商返回的 CDN 资源 ID
	}
}

// TaskFailed 任务执行失败 - 更新 DB + 推送通知（含错误信息） + 更新 CDN 状态
func (n *DeployNotifier) TaskFailed(ctx context.Context, taskID string, execErr error) {
	errorMsg := execErr.Error()
	if err := n.repo.UpdateStatus(ctx, taskID, enums.DeployStateTypeFailed, errorMsg, ""); err != nil {
		log.GetLogger().Error("failed to update task status to Failed", zap.Error(err), zap.String("task_id", taskID))
	}

	// 更新 CDN 资源状态为失败
	n.updateCDNOnFailed(ctx, taskID, errorMsg)

	n.publish(ctx, taskID, enums.DeployStateTypeFailed, errorMsg)
}

// updateCDNOnFailed 更新 CDN 资源状态为失败
func (n *DeployNotifier) updateCDNOnFailed(ctx context.Context, taskID string, errorMsg string) {
	// 从任务记录中获取内部 CDN 记录 ID
	dbTask, err := n.repo.GetByID(ctx, taskID)
	if err != nil {
		log.GetLogger().Warn("failed to get task for CDN update", zap.Error(err))
		return
	}

	if dbTask.CDNID == "" {
		return
	}

	if err := n.cdnRepo.UpdateOnFailed(ctx, dbTask.CDNID, errorMsg, taskID); err != nil {
		log.GetLogger().Error("failed to update CDN on failed", zap.Error(err), zap.String("cdn_id", dbTask.CDNID))
	}
	log.GetLogger().Info("CDN deployment failed",
		zap.String("cdn_id", dbTask.CDNID),
		zap.String("error", errorMsg))
}

// StatusChanged 任务状态变更（仅更新 DB，不推送通知）
func (n *DeployNotifier) StatusChanged(ctx context.Context, taskID string, status enums.DeployStateType) {
	_ = n.repo.UpdateStatus(ctx, taskID, status, "", "")
}

// publish 推送结果到 Pub/Sub（只包含 id、status、error）
func (n *DeployNotifier) publish(ctx context.Context, id string, status enums.DeployStateType, errMsg string) {
	dbTask, err := n.repo.GetByID(ctx, id)
	if err != nil {
		return
	}

	result := resourcetask.Result{
		ID:       dbTask.ID.String(),
		UserID:   dbTask.UserID,
		Status:   status,
		Type:     enums.OperateMessage,
		Error:    errMsg,
		Datetime: time.Now().Format(time.DateTime),
	}

	_ = resourcetask.GetQueue().PublishResult(ctx, result)
}

func metadataToJSONMap(metadata *map[string]string) model.JSONMap {
	if metadata == nil {
		return nil
	}
	result := make(model.JSONMap, len(*metadata))
	for k, v := range *metadata {
		result[k] = v
	}
	return result
}

// buildStepsJSON 将步骤列表序列化为 JSON 快照（静态计划，任务结束时写入 DB）
func buildStepsJSON(steps []DeployStep) []map[string]interface{} {
	result := make([]map[string]interface{}, len(steps))
	for i, s := range steps {
		entry := map[string]interface{}{
			"vendor":    string(s.Vendor),
			"accountId": s.AccountID,
			"operation": string(s.Operation),
			"resource": map[string]interface{}{
				"id":   s.Resource.ID,
				"name": s.Resource.Name,
			},
		}
		if s.Data != nil {
			entry["data"] = *s.Data
		}
		result[i] = entry
	}
	return result
}
