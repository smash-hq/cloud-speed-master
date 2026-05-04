package service

import (
	"context"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"fmt"
	"sync"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-notify/internal/model"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// CustomerService 客服管理服务
type CustomerService struct {
	repo         *model.CustomerServiceRepo
	templateRepo model.TemplateRepository
	renderer     *EmailRenderer

	// Bot API 实例缓存（复用连接）
	botAPI   *tgbotapi.BotAPI
	botToken string
	botAPIMu sync.RWMutex

	// 异步发送相关
	taskQueue chan *telegramTask // 任务队列
	workerNum int                // 工作协程数
	stopCh    chan struct{}      // 停止信号
	wg        sync.WaitGroup     // 等待工作协程结束
}

// telegramTask Telegram 发送异步任务
type telegramTask struct {
	req      *pb.SendSystemMsgRequest
	taskID   string
	botToken string
	chatID   int64
	template *model.Template
}

// NewCustomerServiceService 创建客服管理服务
func NewCustomerServiceService(repo *model.CustomerServiceRepo, templateRepo model.TemplateRepository) *CustomerService {
	s := &CustomerService{
		repo:         repo,
		templateRepo: templateRepo,
		renderer:     NewEmailRenderer(),
		taskQueue:    make(chan *telegramTask, 1000), // 任务队列缓冲 1000
		workerNum:    3,                              // 3 个工作协程
		stopCh:       make(chan struct{}),
	}
	s.startWorkers()
	return s
}

// startWorkers 启动工作协程
func (s *CustomerService) startWorkers() {
	for i := 0; i < s.workerNum; i++ {
		s.wg.Add(1)
		go func(workerID int) {
			defer s.wg.Done()
			s.workerLoop(workerID)
		}(i)
	}
	log.GetLogger().Info("Telegram workers started", zap.Int("worker_count", s.workerNum))
}

// workerLoop 工作协程主循环
func (s *CustomerService) workerLoop(workerID int) {
	for {
		select {
		case <-s.stopCh:
			log.GetLogger().Info("Telegram worker stopped", zap.Int("worker_id", workerID))
			return
		case task, ok := <-s.taskQueue:
			if !ok {
				log.GetLogger().Info("Telegram task queue closed", zap.Int("worker_id", workerID))
				return
			}
			s.executeTask(workerID, task)
		}
	}
}

// executeTask 执行单个 Telegram 发送任务
func (s *CustomerService) executeTask(workerID int, task *telegramTask) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.GetLogger().Info("Worker processing telegram task",
		zap.Int("worker_id", workerID),
		zap.String("task_id", task.taskID),
		zap.Int64("chat_id", task.chatID))

	if err := s.sendTelegramSync(ctx, task); err != nil {
		log.GetLogger().Error("Failed to send telegram in worker",
			zap.Int("worker_id", workerID),
			zap.String("task_id", task.taskID),
			zap.Error(err))
	}
}

// CreateCustomer 创建客服地址
func (s *CustomerService) CreateCustomer(ctx context.Context, req *pb.CreateCustomerServiceRequest) (*pb.CustomerService, error) {
	if req.Type == "" {
		req.Type = enums.TelegramCustomerType.String()
	}
	csType := enums.TelegramType(req.Type)

	if csType == enums.TelegramSystemType {
		if req.MetaData == nil {
			return nil, errorx.InvalidParam("meta_data is required for system bot")
		}
		if req.MetaData[enums.MetaKeyChatID] == "" {
			return nil, errorx.InvalidParam("meta_data.chat_id is required for system bot")
		}
		if req.MetaData[enums.MetaKeyBotToken] == "" {
			return nil, errorx.InvalidParam("meta_data.bot_token is required for system bot")
		}
	} else {
		// 客户机器人校验：Telegram URL 不能重复
		if req.TelegramUrl != "" {
			existing, err := s.repo.GetByTypeAndTelegramURL(ctx, enums.TelegramCustomerType, req.TelegramUrl)
			if err != nil {
				log.GetLogger().Error("failed to check duplicate telegram url", zap.Error(err))
				return nil, errorx.InternalError("failed to validate telegram url")
			}
			if existing != nil {
				return nil, errorx.AlreadyExists("customer service", "telegram_url", req.TelegramUrl)
			}
		}
	}

	// 创建客服记录
	cs := &model.CustomerService{
		ID:          uuid.New(),
		Name:        req.Name,
		Type:        csType,
		TelegramURL: req.TelegramUrl,
		Description: req.Description,
		Status:      enums.CustomerServiceStatus(req.Status),
		MetaData:    convertMetaDataToMap(req.MetaData),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 默认状态为可用
	if cs.Status == "" {
		cs.Status = enums.CustomerServiceStatusAvailable
	}

	if err := s.repo.Create(ctx, cs); err != nil {
		log.GetLogger().Error("failed to create customer service", zap.Error(err))
		return nil, errorx.InternalError("failed to create customer service")
	}

	return toPBCustomerService(cs), nil
}

// UpdateCustomer 更新客服地址
func (s *CustomerService) UpdateCustomer(ctx context.Context, req *pb.UpdateCustomerServiceRequest) (*pb.CustomerService, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.InvalidParam("invalid customer id")
	}

	// 获取现有记录
	cs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("customer service", req.Id)
	}

	// 更新字段（只更新非空值）
	if req.Name != "" {
		cs.Name = req.Name
	}

	// 更新 Telegram URL（仅客户机器人允许）
	if req.TelegramUrl != "" && cs.Type == enums.TelegramCustomerType {
		// 检查新的 Telegram URL 是否已被其他客服使用
		existing, err := s.repo.GetByTypeAndTelegramURL(ctx, enums.TelegramCustomerType, req.TelegramUrl)
		if err != nil {
			log.GetLogger().Error("failed to check duplicate telegram url", zap.Error(err))
			return nil, errorx.InternalError("failed to validate telegram url")
		}
		if existing != nil && existing.ID != id {
			return nil, errorx.AlreadyExists("customer service", "telegram_url", req.TelegramUrl)
		}
		cs.TelegramURL = req.TelegramUrl
	}

	if req.Description != "" {
		cs.Description = req.Description
	}
	if len(req.MetaData) > 0 {
		cs.MetaData = convertMetaDataToMap(req.MetaData)
	}

	cs.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, cs); err != nil {
		log.GetLogger().Error("failed to update customer service", zap.Error(err))
		return nil, errorx.InternalError("failed to update customer service")
	}

	return toPBCustomerService(cs), nil
}

// DeleteCustomer 删除客服地址
func (s *CustomerService) DeleteCustomer(ctx context.Context, req *pb.DeleteCustomerServiceRequest) error {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return errorx.InvalidParam("invalid customer id")
	}

	// 获取记录以检查类型
	cs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errorx.NotFound("customer service", req.Id)
	}

	// 不允许删除系统机器人
	if cs.Type == enums.TelegramSystemType {
		return errorx.PermissionDenied("system bot cannot be deleted")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		log.GetLogger().Error("failed to delete customer service", zap.Error(err))
		return errorx.InternalError("failed to delete customer service")
	}

	return nil
}

// GetCustomer 获取客服地址
func (s *CustomerService) GetCustomer(ctx context.Context, req *pb.GetCustomerServiceRequest) (*pb.CustomerService, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.InvalidParam("invalid customer id")
	}

	cs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("customer service", req.Id)
	}

	return toPBCustomerService(cs), nil
}

// ListCustomer 查询客服列表
func (s *CustomerService) ListCustomer(ctx context.Context, req *pb.ListCustomerServicesRequest) ([]*pb.CustomerService, int64, error) {
	csType := enums.TelegramType(req.Type)
	status := enums.CustomerServiceStatus(req.Status)

	css, total, err := s.repo.List(ctx, csType, status, req.Name, req.Pagination.Page, req.Pagination.PageSize)
	if err != nil {
		log.GetLogger().Error("failed to list customer services", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list customer services")
	}

	result := make([]*pb.CustomerService, 0, len(css))
	for _, cs := range css {
		result = append(result, toPBCustomerService(cs))
	}

	return result, total, nil
}

// UpdateCustomerStatus 更新客服状态
func (s *CustomerService) UpdateCustomerStatus(ctx context.Context, req *pb.UpdateCustomerServiceStatusRequest) (*pb.CustomerService, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.InvalidParam("invalid customer id")
	}

	// 获取现有记录
	cs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("customer service", req.Id)
	}

	// 更新状态
	if err := s.repo.UpdateStatus(ctx, id, enums.CustomerServiceStatus(req.Status)); err != nil {
		log.GetLogger().Error("failed to update customer service status", zap.Error(err))
		return nil, errorx.InternalError("failed to update customer service status")
	}

	// 重新获取最新数据
	cs, err = s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("customer service", req.Id)
	}

	return toPBCustomerService(cs), nil
}

// GetRandomAvailableService 随机获取可用客户机器人（供用户沟通使用）
func (s *CustomerService) GetRandomAvailableService(ctx context.Context) (*pb.CustomerService, error) {
	cs, err := s.repo.GetRandomAvailableCustomer(ctx)
	if err != nil {
		return nil, errorx.NotFound("available customer service", "")
	}

	return toPBCustomerService(cs), nil
}

// GetRandomAvailableSystemBot 随机获取可用系统机器人（供系统消息发送使用）
func (s *CustomerService) GetRandomAvailableSystemBot(ctx context.Context) (*pb.CustomerService, error) {
	cs, err := s.repo.GetRandomAvailableSystemBot(ctx)
	if err != nil {
		return nil, errorx.NotFound("available system bot", "")
	}

	return toPBCustomerService(cs), nil
}

// SendSystemMsgRequest 发送系统消息请求
type SendSystemMsgRequest struct {
	Message      string            // 要发送的系统消息内容（直接发送时使用）
	TemplateType string            // 模板类型（使用模板发送时使用）
	Variables    map[string]string // 模板变量（用于替换占位符）
	Type         string            // 消息类型：system(系统机器人)/customer(客服机器人)
}

// SendSystemMsg 发送系统消息（异步，立即返回）
func (s *CustomerService) SendSystemMsg(ctx context.Context, req *pb.SendSystemMsgRequest) (string, error) {
	msgType := enums.TelegramType(req.Type)

	// 根据类型获取对应的机器人和配置
	cs, err := s.getCustomerServiceByType(ctx, msgType, req.BotId)
	if err != nil {
		return "", err
	}

	// 获取 Bot Token 和 Chat ID
	token, chatID, err := cs.GetBotTokenAndChatID()
	if err != nil {
		log.GetLogger().Error("failed to parse bot credentials", zap.Error(err))
		return "", errorx.InternalError("invalid bot configuration")
	}
	if token == "" || chatID == 0 {
		return "", errorx.InternalError("bot token or chat_id not configured")
	}

	// 获取模板（如果有）
	var tpl *model.Template
	if req.TemplateType != "" {
		tpl, err = s.templateRepo.GetByTypeAndChannel(ctx, enums.TemplateType(req.TemplateType), enums.NotifyTypeTelegram)
		if err != nil {
			log.GetLogger().Error("failed to get telegram template", zap.Error(err))
			return "", errorx.InternalError("failed to load message template")
		}
		if tpl == nil {
			return "", errorx.NotFound("template", fmt.Sprintf("type=%s channel=telegram", req.TemplateType))
		}
	}

	// 创建任务 ID
	taskID := fmt.Sprintf("tg_task_%s_%d", cs.ID.String(), time.Now().Unix())

	// 投递任务到队列
	task := &telegramTask{
		req:      req,
		taskID:   taskID,
		botToken: token,
		chatID:   chatID,
		template: tpl,
	}

	select {
	case s.taskQueue <- task:
		log.GetLogger().Info("Telegram task queued",
			zap.String("task_id", taskID),
			zap.Int64("chat_id", chatID),
			zap.String("type", req.Type))
		return taskID, nil
	default:
		log.GetLogger().Error("Telegram task queue is full",
			zap.String("task_id", taskID))
		return "", errorx.InternalError("telegram task queue is full, please try again later")
	}
}

// getCustomerServiceByType 根据类型获取客服记录
func (s *CustomerService) getCustomerServiceByType(ctx context.Context, msgType enums.TelegramType, botID string) (*model.CustomerService, error) {
	var cs *model.CustomerService
	var err error

	switch msgType {
	case enums.TelegramSystemType:
		cs, err = s.repo.GetSystemBot(ctx, botID)
		if err != nil {
			log.GetLogger().Error("failed to get system bot", zap.Error(err))
			return nil, errorx.InternalError("failed to get system bot")
		}
		if cs == nil {
			return nil, errorx.NotFound("system bot", "")
		}
	case enums.TelegramCustomerType:
		cs, err = s.repo.GetRandomAvailableCustomer(ctx)
		if err != nil {
			return nil, errorx.NotFound("available customer service", "")
		}
	default:
		// 默认使用系统机器人
		cs, err = s.repo.GetSystemBot(ctx, botID)
		if err != nil {
			log.GetLogger().Error("failed to get system bot", zap.Error(err))
			return nil, errorx.InternalError("failed to get system bot")
		}
		if cs == nil {
			return nil, errorx.NotFound("system bot", "")
		}
	}

	return cs, nil
}

// sendTelegramSync 同步发送 Telegram 消息（供 worker 调用）
func (s *CustomerService) sendTelegramSync(ctx context.Context, task *telegramTask) error {
	// 1. 获取或创建 Bot API 实例
	bot, err := s.getOrCreateBotAPI(task.botToken)
	if err != nil {
		log.GetLogger().Error("failed to init bot", zap.Error(err))
		return errorx.InternalError("failed to initialize telegram bot")
	}

	// 2. 渲染消息内容
	var renderedMessage string
	if task.template != nil {
		// 使用模板渲染
		vars := make(map[string]string, len(task.req.Variables))
		for k, v := range task.req.Variables {
			vars[k] = v
		}
		renderedMessage, err = s.renderer.Render(task.template.ID.String(), task.template.Content, vars)
		if err != nil {
			log.GetLogger().Error("failed to render template", zap.Error(err))
			return errorx.InternalError("failed to render message template")
		}
	} else {
		// 直接使用传入的消息
		renderedMessage = task.req.Message
	}

	// 3. 构造并发送消息
	msg := tgbotapi.NewMessage(task.chatID, renderedMessage)
	_, err = bot.Send(msg)
	if err != nil {
		log.GetLogger().Error("failed to send telegram message",
			zap.Int64("chat_id", task.chatID),
			zap.Error(err))
		return errorx.InternalError("failed to send telegram message")
	}

	log.GetLogger().Info("Telegram message sent successfully",
		zap.String("task_id", task.taskID),
		zap.Int64("chat_id", task.chatID))
	return nil
}

// getOrCreateBotAPI 获取或创建 Bot API 实例（带缓存）
func (s *CustomerService) getOrCreateBotAPI(token string) (*tgbotapi.BotAPI, error) {
	s.botAPIMu.RLock()
	// 检查缓存的 Bot 是否可用
	if s.botAPI != nil && s.botToken == token {
		s.botAPIMu.RUnlock()
		return s.botAPI, nil
	}
	s.botAPIMu.RUnlock()

	// 需要创建新的 Bot
	s.botAPIMu.Lock()
	defer s.botAPIMu.Unlock()

	// 双重检查（可能有其他协程已创建）
	if s.botAPI != nil && s.botToken == token {
		return s.botAPI, nil
	}

	// 创建新实例
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		// 创建失败，清空缓存
		s.botAPI = nil
		s.botToken = ""
		return nil, err
	}

	bot.Debug = false
	s.botAPI = bot
	s.botToken = token
	log.GetLogger().InfoF("[CustomerService] bot api initialized: @%s", bot.Self.UserName)

	return bot, nil
}

// InvalidateBotAPI 失效 Bot API 缓存
func (s *CustomerService) InvalidateBotAPI() {
	s.botAPIMu.Lock()
	s.botAPI = nil
	s.botToken = ""
	s.botAPIMu.Unlock()
}

// Close 关闭客服服务（停止异步工作协程并释放 Bot API 缓存）
func (s *CustomerService) Close() {
	// 1. 停止工作协程
	select {
	case <-s.stopCh:
		// 已经关闭
	default:
		close(s.stopCh)
	}

	// 等待所有工作协程完成
	s.wg.Wait()
	log.GetLogger().Info("Telegram workers stopped")

	// 2. 清空 Bot API 缓存
	s.botAPIMu.Lock()
	defer s.botAPIMu.Unlock()

	if s.botAPI != nil {
		s.botAPI = nil
		s.botToken = ""
		log.GetLogger().Info("bot API cache cleared")
	}
}

// toPBCustomerService 转换为 Proto 消息
func toPBCustomerService(cs *model.CustomerService) *pb.CustomerService {
	return &pb.CustomerService{
		Id:          cs.ID.String(),
		Name:        cs.Name,
		Type:        string(cs.Type),
		TelegramUrl: cs.TelegramURL,
		Description: cs.Description,
		Status:      string(cs.Status),
		CreatedAt:   cs.CreatedAt.Unix(),
		UpdatedAt:   cs.UpdatedAt.Unix(),
		MetaData:    convertMapToMetaData(cs.MetaData),
	}
}

// convertMetaDataToMap 转换 meta_data 为 JSONMap
func convertMetaDataToMap(metaData map[string]string) map[string]interface{} {
	if metaData == nil {
		return nil
	}
	result := make(map[string]interface{}, len(metaData))
	for k, v := range metaData {
		result[k] = v
	}
	return result
}

// convertMapToMetaData 转换 JSONMap 为 map[string]string
func convertMapToMetaData(jsonMap map[string]interface{}) map[string]string {
	if jsonMap == nil {
		return nil
	}
	result := make(map[string]string, len(jsonMap))
	for k, v := range jsonMap {
		if strVal, ok := v.(string); ok {
			result[k] = strVal
		}
	}
	return result
}
