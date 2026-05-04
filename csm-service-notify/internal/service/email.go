package service

import (
	"context"
	"crypto/tls"
	"csm-common/enums"
	"csm-common/errorx"
	"csm-common/log"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-notify/internal/model"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// emailTask 邮件发送异步任务
type emailTask struct {
	req    *pb.SendEmailRequest
	taskID string
}

// smtpClientEntry 缓存的 SMTP 客户端条目
type smtpClientEntry struct {
	client   *smtp.Client
	config   *model.EmailConfig // 保存配置用于发送邮件
	lastUsed time.Time          // 最后使用时间
}

// Email 邮件服务（SMTP 连接池复用 + 异步发送）
type Email struct {
	configRepo   model.EmailConfigRepository
	recordRepo   model.EmailSendRecordRepository
	templateRepo model.TemplateRepository
	renderer     *EmailRenderer
	mu           sync.Mutex
	pool         map[string]*smtpClientEntry // key: configID
	ttl          time.Duration               // 连接缓存过期时间
	idleTTL      time.Duration               // 空闲超时时间

	// 异步发送相关
	taskQueue chan *emailTask // 任务队列
	workerNum int             // 工作协程数
	stopCh    chan struct{}   // 停止信号
	wg        sync.WaitGroup  // 等待工作协程结束
}

// NewEmailService 创建邮件服务
func NewEmailService(configRepo model.EmailConfigRepository, recordRepo model.EmailSendRecordRepository, templateRepo model.TemplateRepository) *Email {
	s := &Email{
		configRepo:   configRepo,
		recordRepo:   recordRepo,
		templateRepo: templateRepo,
		renderer:     NewEmailRenderer(),
		pool:         make(map[string]*smtpClientEntry),
		ttl:          10 * time.Minute,            // 连接缓存 10 分钟
		idleTTL:      5 * time.Minute,             // 空闲超时 5 分钟
		taskQueue:    make(chan *emailTask, 1000), // 任务队列缓冲 1000
		workerNum:    5,                           // 5 个工作协程
		stopCh:       make(chan struct{}),
	}
	s.startWorkers()
	return s
}

// startWorkers 启动工作协程
func (s *Email) startWorkers() {
	for i := 0; i < s.workerNum; i++ {
		s.wg.Add(1)
		go func(workerID int) {
			defer s.wg.Done()
			s.workerLoop(workerID)
		}(i)
	}
	log.GetLogger().Info("Email workers started", zap.Int("worker_count", s.workerNum))
}

// workerLoop 工作协程主循环
func (s *Email) workerLoop(workerID int) {
	for {
		select {
		case <-s.stopCh:
			log.GetLogger().Info("Email worker stopped", zap.Int("worker_id", workerID))
			return
		case task, ok := <-s.taskQueue:
			if !ok {
				log.GetLogger().Info("Email task queue closed", zap.Int("worker_id", workerID))
				return
			}
			s.executeTask(workerID, task)
		}
	}
}

// executeTask 执行单个邮件发送任务
func (s *Email) executeTask(workerID int, task *emailTask) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	log.GetLogger().Info("Worker processing email task",
		zap.Int("worker_id", workerID),
		zap.String("task_id", task.taskID),
		zap.String("user_id", task.req.UserId),
		zap.String("email", task.req.Email))

	if _, err := s.sendEmailSync(ctx, task.req); err != nil {
		log.GetLogger().Error("Failed to send email in worker",
			zap.Int("worker_id", workerID),
			zap.String("task_id", task.taskID),
			zap.Error(err))
	}
}

// SendEmail 发送邮件（异步，立即返回）
func (s *Email) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (string, error) {
	// 参数校验
	if req.TemplateType == "" {
		return "", errorx.InvalidParam("template_type is required")
	}

	if req.UserId == "" {
		req.UserId = "no_user"
	}
	taskID := fmt.Sprintf("task_%s_%s_%d", req.UserId, req.Email, time.Now().Unix())

	// 投递任务到队列
	select {
	case s.taskQueue <- &emailTask{req: req, taskID: taskID}:
		log.GetLogger().Info("Email task queued",
			zap.String("task_id", taskID),
			zap.String("user_id", req.UserId),
			zap.String("email", req.Email),
			zap.String("template_type", req.TemplateType))
		return taskID, nil
	default:
		log.GetLogger().Error("Email task queue is full",
			zap.String("task_id", taskID),
			zap.String("user_id", req.UserId))
		return "", errorx.InternalError("邮件任务队列已满，请稍后重试")
	}
}

// sendEmailSync 同步发送邮件（供 worker 调用）
func (s *Email) sendEmailSync(ctx context.Context, req *pb.SendEmailRequest) (string, error) {
	// 1. 根据模板类型 + channel=email 获取模板
	var tpl *model.Template
	var err error
	if req.Lang != "" {
		tpl, err = s.templateRepo.GetByTypeChannelLang(ctx, enums.TemplateType(req.TemplateType), enums.NotifyTypeEmail, req.Lang)
	} else {
		tpl, err = s.templateRepo.GetByTypeAndChannel(ctx, enums.TemplateType(req.TemplateType), enums.NotifyTypeEmail)
	}
	if err != nil {
		log.GetLogger().Error("failed to get email template", zap.Error(err))
		return "", errorx.InternalError("failed to load email template")
	}
	if tpl == nil {
		return "", errorx.NotFound("template", fmt.Sprintf("type=%s channel=email", req.TemplateType))
	}

	// 2. 渲染模板内容
	vars := make(map[string]string, len(req.Variables))
	for k, v := range req.Variables {
		vars[k] = v
	}
	renderedContent, err := s.renderer.Render(tpl.ID.String(), tpl.Content, vars)
	if err != nil {
		log.GetLogger().Error("failed to render email template", zap.Error(err))
		return "", errorx.InternalError("failed to render email content")
	}
	subject := tpl.Title

	// 3. 从连接池获取 SMTP client
	client, cfg := s.tryAcquireClient()
	if client == nil {
		var dbErr error
		cfg, dbErr = s.configRepo.GetEnabled(ctx)
		if dbErr != nil {
			log.GetLogger().Error("failed to load email config", zap.Error(dbErr))
			return "", errorx.InternalError("failed to load email configuration")
		}
		if cfg == nil {
			return "", errorx.NotFound("email_config", "no enabled config found")
		}
		client, dbErr = s.createAndCacheClient(cfg)
		if dbErr != nil {
			return "", dbErr
		}
	}

	// 4. 使用渲染后的主题和内容发送邮件

	log.GetLogger().Info("Sending email",
		zap.String("user_id", req.UserId),
		zap.String("email", req.Email),
		zap.String("template_type", req.TemplateType),
		zap.String("subject", subject),
		zap.String("config", cfg.Name))

	// 构建邮件原始内容（包含 MIME 头和收件人信息）
	var body strings.Builder
	body.WriteString(fmt.Sprintf("MIME-Version: 1.0\r\n"))
	body.WriteString(fmt.Sprintf("From: %s\r\n", cfg.SMTPUser))
	body.WriteString(fmt.Sprintf("To: %s\r\n", req.Email))
	body.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	body.WriteString(fmt.Sprintf("Content-Type: text/html; charset=UTF-8\r\n"))
	body.WriteString(fmt.Sprintf("\r\n%s", renderedContent))

	// 设置发件人
	if err := client.Mail(cfg.SMTPUser); err != nil {
		var rebuildErr error
		client, cfg, rebuildErr = s.recreateClient(cfg)
		if rebuildErr != nil {
			s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, rebuildErr.Error())
			return "", rebuildErr
		}
		if err = client.Mail(cfg.SMTPUser); err != nil {
			log.GetLogger().Error("Failed to set sender", zap.Error(err))
			s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, "设置发件人失败")
			return "", errorx.InternalError("failed to send email")
		}
	}

	// 设置收件人
	if err := client.Rcpt(req.Email); err != nil {
		log.GetLogger().Error("Failed to set recipient", zap.Error(err))
		s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, "设置收件人失败")
		return "", errorx.InternalError("failed to send email")
	}

	// 写入邮件
	w, err := client.Data()
	if err != nil {
		log.GetLogger().Error("Failed to get data writer", zap.Error(err))
		s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, "获取数据写入器失败")
		return "", errorx.InternalError("failed to send email")
	}

	_, err = w.Write([]byte(body.String()))
	if err != nil {
		log.GetLogger().Error("Failed to write email content", zap.Error(err))
		s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, "写入邮件内容失败")
		return "", errorx.InternalError("failed to send email")
	}

	if err = w.Close(); err != nil {
		log.GetLogger().Error("Failed to close data writer", zap.Error(err))
		s.saveSendRecord(ctx, req, subject, "", model.EmailSendStatusFailed, "关闭数据写入器失败")
		return "", errorx.InternalError("failed to send email")
	}

	messageID := fmt.Sprintf("email_%s_%s", req.UserId, req.Email)
	log.GetLogger().Info("Email sent successfully",
		zap.String("user_id", req.UserId),
		zap.String("email", req.Email),
		zap.String("message_id", messageID))

	// 保存发送成功记录
	s.saveSendRecord(ctx, req, subject, messageID, model.EmailSendStatusSuccess, "")

	return messageID, nil
}

// saveSendRecord 保存发送记录（异步，不阻塞主流程）
func (s *Email) saveSendRecord(ctx context.Context, req *pb.SendEmailRequest, subject, messageID string, status model.EmailSendStatus, errMsg string) {
	if s.recordRepo == nil {
		return
	}
	record := &model.EmailSendRecord{
		UserID:       req.UserId,
		Email:        req.Email,
		TemplateType: req.TemplateType,
		Subject:      subject,
		MessageID:    messageID,
		Status:       status,
		ErrorMsg:     errMsg,
	}
	// 异步写入，不影响主流程
	go func() {
		if err := s.recordRepo.Create(context.Background(), record); err != nil {
			log.GetLogger().Error("Failed to save email send record", zap.Error(err))
		}
	}()
}

// tryAcquireClient 尝试从连接池获取可用的 client 和配置，没有则返回 nil
func (s *Email) tryAcquireClient() (*smtp.Client, *model.EmailConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for configID, entry := range s.pool {
		// 检查是否过期或空闲超时
		if now.Sub(entry.lastUsed) >= s.ttl || now.Sub(entry.lastUsed) >= s.idleTTL {
			entry.client.Close()
			delete(s.pool, configID)
			continue
		}
		// 通过 Noop 检测连接是否还活着
		if err := entry.client.Noop(); err == nil {
			entry.lastUsed = now
			return entry.client, entry.config
		}
		// 连接已失效
		entry.client.Close()
		delete(s.pool, configID)
	}
	return nil, nil
}

// createAndCacheClient 创建新连接并放入连接池
func (s *Email) createAndCacheClient(cfg *model.EmailConfig) (*smtp.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	client, err := s.connect(cfg)
	if err != nil {
		return nil, err
	}

	configID := cfg.ID.String()
	s.pool[configID] = &smtpClientEntry{
		client:   client,
		config:   cfg,
		lastUsed: time.Now(),
	}

	return client, nil
}

// recreateClient 重建 SMTP 客户端（连接断开时调用）
func (s *Email) recreateClient(cfg *model.EmailConfig) (*smtp.Client, *model.EmailConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	configID := cfg.ID.String()

	// 关闭旧连接
	if entry, ok := s.pool[configID]; ok {
		entry.client.Close()
		delete(s.pool, configID)
	}

	// 重新从 DB 获取最新配置
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	newCfg, err := s.configRepo.GetEnabled(ctx)
	if err != nil {
		log.GetLogger().Error("failed to reload email config", zap.Error(err))
		return nil, cfg, errorx.InternalError("failed to reload email configuration")
	}
	if newCfg == nil {
		return nil, cfg, errorx.NotFound("email_config", "no enabled config found")
	}

	client, err := s.connect(newCfg)
	if err != nil {
		return nil, cfg, err
	}

	s.pool[newCfg.ID.String()] = &smtpClientEntry{
		client:   client,
		config:   newCfg,
		lastUsed: time.Now(),
	}

	return client, newCfg, nil
}

// connect 建立 SMTP 连接并认证
func (s *Email) connect(cfg *model.EmailConfig) (*smtp.Client, error) {
	var client *smtp.Client
	var err error

	if cfg.EnableSSL {
		client, err = s.connectWithSSL(cfg)
	} else {
		client, err = s.connectWithSTARTTLS(cfg)
	}
	if err != nil {
		return nil, err
	}

	// 认证
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPServer)
	if err = client.Auth(auth); err != nil {
		client.Close()
		log.GetLogger().Error("SMTP authentication failed", zap.Error(err))
		return nil, errorx.InternalError("email authentication failed")
	}

	return client, nil
}

// Close 关闭邮件服务（关闭连接池中所有连接，停止工作协程）
func (s *Email) Close() {
	// 停止工作协程
	close(s.stopCh)

	// 等待队列中的任务处理完
	s.wg.Wait()
	close(s.taskQueue)

	log.GetLogger().Info("Email workers stopped")

	// 关闭 SMTP 连接池
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, entry := range s.pool {
		entry.client.Close()
	}
	s.pool = make(map[string]*smtpClientEntry)
	log.GetLogger().Info("Email SMTP connection pool closed")
}

// ClearConfigCache 清除配置缓存（配置变更时调用）
func (s *Email) ClearConfigCache() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 关闭所有连接
	for _, entry := range s.pool {
		entry.client.Close()
	}
	s.pool = make(map[string]*smtpClientEntry)
}

// ===== EmailConfig CRUD =====

// CreateEmailConfig 创建邮件配置
func (s *Email) CreateEmailConfig(ctx context.Context, req *pb.CreateEmailConfigRequest) (*pb.EmailConfig, error) {
	form := &model.EmailConfigForm{
		Name:        req.Name,
		HostURL:     req.HostUrl,
		SMTPServer:  req.SmtpServer,
		SMTPPort:    req.SmtpPort,
		SMTPUser:    req.SmtpUser,
		SMTPPass:    req.SmtpPass,
		EnableSSL:   &req.EnableSsl,
		Enabled:     &req.Enabled,
		Description: req.Description,
	}
	cfg, err := s.configRepo.Create(ctx, form)
	if err != nil {
		log.GetLogger().Error("create email config failed", zap.Error(err))
		return nil, errorx.InternalError("failed to create email config")
	}
	s.ClearConfigCache()
	return s.toProtoConfig(cfg), nil
}

// UpdateEmailConfig 更新邮件配置
func (s *Email) UpdateEmailConfig(ctx context.Context, req *pb.UpdateEmailConfigRequest) (*pb.EmailConfig, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, errorx.Wrap(errorx.CodeInvalidParam, "invalid config id", err)
	}
	form := &model.EmailConfigForm{
		ID:          id,
		Name:        req.Name,
		HostURL:     req.HostUrl,
		SMTPServer:  req.SmtpServer,
		SMTPPort:    req.SmtpPort,
		SMTPUser:    req.SmtpUser,
		SMTPPass:    req.SmtpPass,
		Description: req.Description,
	}
	if req.EnableSsl != nil {
		v := req.GetEnableSsl()
		form.EnableSSL = &v
	}
	if req.Enabled != nil {
		v := req.GetEnabled()
		form.Enabled = &v
	}

	cfg, err := s.configRepo.Update(ctx, form)
	if err != nil {
		log.GetLogger().Error("update email config failed", zap.Error(err))
		return nil, errorx.InternalError("failed to update email config")
	}
	s.ClearConfigCache()
	return s.toProtoConfig(cfg), nil
}

// DeleteEmailConfig 删除邮件配置
func (s *Email) DeleteEmailConfig(ctx context.Context, req *pb.DeleteEmailConfigRequest) error {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		log.GetLogger().Error("invalid config id", zap.Error(err))
		return errorx.InvalidParam("invalid config id")
	}
	if err := s.configRepo.Delete(ctx, id); err != nil {
		log.GetLogger().Error("delete email config failed", zap.Error(err))
		return errorx.InternalError("failed to delete email config")
	}
	s.ClearConfigCache()
	return nil
}

// GetEmailConfig 获取邮件配置详情
func (s *Email) GetEmailConfig(ctx context.Context, req *pb.GetEmailConfigRequest) (*pb.EmailConfig, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		log.GetLogger().Error("invalid config id", zap.Error(err))
		return nil, errorx.InvalidParam("invalid config id")
	}
	cfg, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("email_config", req.Id)
	}
	return s.toProtoConfig(cfg), nil
}

// ListEmailConfigs 查询邮件配置列表
func (s *Email) ListEmailConfigs(ctx context.Context, req *pb.ListEmailConfigsRequest) ([]*pb.EmailConfig, int64, error) {
	filter := model.EmailConfigFilter{
		ID:       req.Id,
		Name:     req.Name,
		Page:     req.Pagination.Page,
		PageSize: req.Pagination.PageSize,
	}
	if req.Enabled != nil {
		v := req.GetEnabled()
		filter.Enabled = &v
	}

	configs, total, err := s.configRepo.List(ctx, filter)
	if err != nil {
		log.GetLogger().Error("list email configs failed", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list email configs")
	}

	result := make([]*pb.EmailConfig, 0, len(configs))
	for _, cfg := range configs {
		result = append(result, s.toProtoConfig(cfg))
	}
	return result, total, nil
}

// UpdateEmailConfigStatus 更新邮件配置状态
func (s *Email) UpdateEmailConfigStatus(ctx context.Context, req *pb.UpdateEmailConfigStatusRequest) (bool, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		log.GetLogger().Error("invalid config id", zap.Error(err))
		return false, errorx.InvalidParam("invalid config id")
	}
	if err := s.configRepo.SetStatus(ctx, id, req.Enabled); err != nil {
		log.GetLogger().Error("update email config status failed", zap.Error(err))
		return false, errorx.InternalError("failed to update email config status")
	}
	s.ClearConfigCache()
	return req.Enabled, nil
}

// ===== EmailSendRecord =====

// GetEmailSendRecord 获取发送记录详情
func (s *Email) GetEmailSendRecord(ctx context.Context, req *pb.GetEmailSendRecordRequest) (*pb.EmailSendRecord, error) {

	id, err := uuid.Parse(req.Id)
	if err != nil {
		log.GetLogger().Error("invalid record id", zap.Error(err))
		return nil, errorx.InvalidParam("invalid record id")
	}
	record, err := s.recordRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errorx.NotFound("email_send_record", req.Id)
	}
	return s.toProtoRecord(record), nil
}

// ListEmailSendRecords 查询发送记录列表
func (s *Email) ListEmailSendRecords(ctx context.Context, req *pb.ListEmailSendRecordsRequest) ([]*pb.EmailSendRecord, int64, error) {

	records, total, err := s.recordRepo.List(ctx, req.UserId, req.Pagination.Page, req.Pagination.PageSize)
	if err != nil {
		log.GetLogger().Error("list email send records failed", zap.Error(err))
		return nil, 0, errorx.InternalError("failed to list email send records")
	}

	result := make([]*pb.EmailSendRecord, 0, len(records))
	for _, record := range records {
		result = append(result, s.toProtoRecord(record))
	}
	return result, total, nil
}

// ===== 转换方法 =====

func (s *Email) toProtoConfig(cfg *model.EmailConfig) *pb.EmailConfig {
	if cfg == nil {
		return nil
	}
	return &pb.EmailConfig{
		Id:          cfg.ID.String(),
		Name:        cfg.Name,
		HostUrl:     cfg.HostURL,
		SmtpServer:  cfg.SMTPServer,
		SmtpPort:    cfg.SMTPPort,
		SmtpUser:    cfg.SMTPUser,
		EnableSsl:   cfg.EnableSSL,
		Enabled:     cfg.Enabled,
		Description: cfg.Description,
		CreatedAt:   cfg.CreatedAt.Unix(),
		UpdatedAt:   cfg.UpdatedAt.Unix(),
	}
}

func (s *Email) toProtoRecord(record *model.EmailSendRecord) *pb.EmailSendRecord {
	if record == nil {
		return nil
	}
	return &pb.EmailSendRecord{
		Id:           record.ID.String(),
		UserId:       record.UserID,
		Email:        record.Email,
		TemplateType: record.TemplateType,
		Subject:      record.Subject,
		MessageId:    record.MessageID,
		Status:       string(record.Status),
		ErrorMsg:     record.ErrorMsg,
		CreatedAt:    record.CreatedAt.Unix(),
	}
}

// connectWithSSL 建立 SSL/TLS 连接（端口 465）
func (s *Email) connectWithSSL(cfg *model.EmailConfig) (*smtp.Client, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: false,
		ServerName:         cfg.SMTPServer,
	}

	// 设置连接超时，避免无限等待
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	conn, err := tls.DialWithDialer(dialer, "tcp", fmt.Sprintf("%s:%d", cfg.SMTPServer, cfg.SMTPPort), tlsConfig)
	if err != nil {
		log.GetLogger().Error("Failed to connect to SMTP server with SSL",
			zap.String("server", cfg.SMTPServer),
			zap.Int32("port", cfg.SMTPPort),
			zap.Error(err))
		return nil, errorx.InternalError("failed to connect to email server: connection timeout or refused")
	}

	client, err := smtp.NewClient(conn, cfg.SMTPServer)
	if err != nil {
		conn.Close()
		log.GetLogger().Error("Failed to create SMTP client", zap.Error(err))
		return nil, errorx.InternalError("failed to create email client")
	}

	return client, nil
}

// connectWithSTARTTLS 建立 STARTTLS 连接（端口 587）
func (s *Email) connectWithSTARTTLS(cfg *model.EmailConfig) (*smtp.Client, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: false,
		ServerName:         cfg.SMTPServer,
	}

	// 设置连接超时
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	conn, err := dialer.Dial("tcp", fmt.Sprintf("%s:%d", cfg.SMTPServer, cfg.SMTPPort))
	if err != nil {
		log.GetLogger().Error("Failed to connect to SMTP server",
			zap.String("server", cfg.SMTPServer),
			zap.Int32("port", cfg.SMTPPort),
			zap.Error(err))
		return nil, errorx.InternalError("failed to connect to email server: connection timeout or refused")
	}

	client, err := smtp.NewClient(conn, cfg.SMTPServer)
	if err != nil {
		conn.Close()
		log.GetLogger().Error("Failed to create SMTP client", zap.Error(err))
		return nil, errorx.InternalError("failed to create email client")
	}

	if err = client.StartTLS(tlsConfig); err != nil {
		client.Close()
		log.GetLogger().Error("Failed to start TLS", zap.Error(err))
		return nil, errorx.InternalError("failed to start TLS connection")
	}

	return client, nil
}
