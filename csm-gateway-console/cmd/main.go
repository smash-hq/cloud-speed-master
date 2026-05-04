package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"csm-common/auth"
	"csm-common/csm_cfg"
	"csm-common/db_redis"
	"csm-common/grpcutil"
	"csm-common/log"
	"csm-common/oss_minio"

	"github.com/cloud-speed/csm-gateway-console/internal/client"
	"github.com/cloud-speed/csm-gateway-console/internal/handler"
	"github.com/cloud-speed/csm-gateway-console/internal/middleware"
	"github.com/cloud-speed/csm-gateway-console/internal/router"
	"github.com/cloud-speed/csm-gateway-console/internal/service"
	consoletask "github.com/cloud-speed/csm-gateway-console/internal/task"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/cloud-speed/csm-gateway-console/docs"
)

const (
	shutdownTimeout     = 30 * time.Second
	healthCheckTimeout  = 100 * time.Millisecond
	httpReadTimeout     = 30 * time.Second
	httpWriteTimeout    = 30 * time.Second
	httpIdleTimeout     = 60 * time.Second
	defaultHTTPPort     = "8080"
	defaultHTTPBasePath = "/api"
	configFile          = "application.yaml"
)

// backendService 后端服务配置
type backendService struct {
	name       string
	target     string
	timeout    time.Duration
	maxRetries int
}

// Application 应用程序结构体
type Application struct {
	cfg               *csm_cfg.Config
	httpServer        *http.Server
	healthChecker     *HealthChecker
	userHandler       *handler.UserHandler
	sysSettingHandler *handler.UserSysSettingHandler
}

// NewApplication 创建应用程序实例
func NewApplication() *Application {
	return &Application{
		healthChecker: NewHealthChecker(),
	}
}

// Run 启动应用程序
func (app *Application) Run() error {
	// 1. 打印启动横幅
	printBanner()

	// 2. 加载配置
	if err := app.loadConfig(); err != nil {
		return fmt.Errorf("load config failed: %w", err)
	}

	// 3. 初始化组件
	if err := app.initComponents(); err != nil {
		return fmt.Errorf("init components failed: %w", err)
	}

	// 4. 启动 HTTP 服务器
	app.startHTTPServer()

	// 5. 等待关闭信号
	app.waitForShutdown()

	return nil
}

// loadConfig 加载配置
func (app *Application) loadConfig() error {
	csm_cfg.Load(configFile)
	cfg := csm_cfg.GetConfig()
	if cfg == nil || cfg.Console == nil {
		return errors.New("invalid configuration: console config is nil")
	}

	app.cfg = cfg

	log.GetLogger().Info("Configuration loaded",
		zap.String("http_port", cfg.Console.HTTPPort),
		zap.String("http_path", cfg.Console.HTTPPath),
		zap.Duration("grpc_timeout", cfg.Console.GRPCTimeout))

	return nil
}

// initComponents 初始化所有组件
func (app *Application) initComponents() error {
	// 初始化基础组件
	if err := app.initBasicComponents(); err != nil {
		return fmt.Errorf("init basic components failed: %w", err)
	}

	// 连接后端服务
	if err := app.connectBackendServices(); err != nil {
		return fmt.Errorf("connect backend services failed: %w", err)
	}

	// 启动任务结果订阅器（Redis Pub/Sub → WebSocket 推送）
	consoletask.StartResultSubscriber(context.Background())
	log.GetLogger().Info("Task result subscriber started")

	// 启动信用额度预警检查器（每 5 分钟检查一次）
	creditWarningChecker := app.startCreditWarningChecker()
	if creditWarningChecker != nil {
		defer creditWarningChecker.Stop()
	}

	return nil
}

// startCreditWarningChecker 启动信用额度预警检查器（每天 8:30 执行）
func (app *Application) startCreditWarningChecker() *service.CreditWarningChecker {
	billingService := service.NewBillingService()
	notifyService := service.NewNotifyService()

	// 创建检查器：每天 8:30 执行
	checker := service.NewCreditWarningChecker(8, 30)
	checker.SetServices(billingService, notifyService)
	checker.Start()

	log.GetLogger().Info("Credit warning checker started (scheduled at 8:30 daily)")

	return checker
}
func (app *Application) initBasicComponents() error {
	// 初始化 JWT
	if err := auth.InitFromGlobalConfig(); err != nil {
		log.GetLogger().Warn("JWT init failed, using default config", zap.Error(err))
	} else {
		log.GetLogger().Info("JWT initialized")
	}

	// 初始化 Redis
	if err := db_redis.Init(); err != nil {
		return fmt.Errorf("redis init failed: %w", err)
	}
	log.GetLogger().Info("Redis initialized")

	// 初始化 MinIO
	oss_minio.Init()
	log.GetLogger().Info("MinIO initialized")

	return nil
}

// connectBackendServices 连接后端 gRPC 服务
func (app *Application) connectBackendServices() error {
	services := []backendService{
		{"User Service", app.cfg.Console.UserService.Target, app.cfg.Console.UserService.Timeout, app.cfg.Console.UserService.MaxRetries},
		{"Notify Service", app.cfg.Console.NotifyService.Target, app.cfg.Console.NotifyService.Timeout, app.cfg.Console.NotifyService.MaxRetries},
		{"Billing Service", app.cfg.Console.BillingService.Target, app.cfg.Console.BillingService.Timeout, app.cfg.Console.BillingService.MaxRetries},
		{"Resource Service", app.cfg.Console.ResourceService.Target, app.cfg.Console.ResourceService.Timeout, app.cfg.Console.ResourceService.MaxRetries},
	}

	conns := make(map[string]*grpc.ClientConn)
	for _, svc := range services {
		conn, err := app.connectService(svc)
		if err != nil {
			log.GetLogger().Error("Failed to connect service",
				zap.String("service", svc.name),
				zap.Error(err))
			app.healthChecker.AddService(svc.name, svc.target, "Connection Failed", false)
			continue
		}
		conns[svc.name] = conn
	}

	app.printServiceStatus()
	if !app.healthChecker.AllHealthy() {
		log.GetLogger().Warn("Some services unhealthy, gateway continues running")
	}

	// 初始化全局 gRPC 客户端（必须保证所有连接都成功）
	userConn := conns["User Service"]
	notifyConn := conns["Notify Service"]
	billingConn := conns["Billing Service"]
	resourceConn := conns["Resource Service"]

	if userConn == nil || notifyConn == nil || billingConn == nil || resourceConn == nil {
		return errors.New("not all gRPC services connected")
	}

	client.MustInitClients(userConn, notifyConn, billingConn, resourceConn)
	log.GetLogger().Info("Global gRPC clients initialized")

	return nil
}

// connectService 连接单个后端服务
func (app *Application) connectService(svc backendService) (*grpc.ClientConn, error) {
	log.GetLogger().Info("Connecting to service...",
		zap.String("service", svc.name),
		zap.String("target", svc.target))

	conn, err := grpcutil.NewClientConn(&grpcutil.ClientConfig{
		Target:      svc.target,
		Timeout:     svc.timeout,
		MaxRetries:  svc.maxRetries,
		DialTimeout: app.cfg.Console.GRPCTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("connect to %s failed: %w", svc.name, err)
	}

	// 健康检查
	status, healthy := app.healthCheck(conn)
	app.healthChecker.AddService(svc.name, svc.target, status, healthy)

	if !healthy {
		log.GetLogger().Warn("Service health check failed",
			zap.String("service", svc.name),
			zap.String("status", status))
	}

	return conn, nil
}

// healthCheck 执行服务健康检查
func (app *Application) healthCheck(conn *grpc.ClientConn) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), healthCheckTimeout)
	defer cancel()

	resp, err := grpc_health_v1.NewHealthClient(conn).Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		return "Connected (No Health)", true
	}

	if resp.Status == grpc_health_v1.HealthCheckResponse_SERVING {
		return "Healthy", true
	}

	return "Not Serving", false
}

// startHTTPServer 启动 HTTP 服务器
func (app *Application) startHTTPServer() {
	engine := app.initGinEngine()

	port := app.cfg.Console.HTTPPort
	if port == "" {
		port = defaultHTTPPort
	}

	addr := ":" + port
	app.httpServer = &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  httpReadTimeout,
		WriteTimeout: httpWriteTimeout,
		IdleTimeout:  httpIdleTimeout,
	}

	go func() {
		log.GetLogger().Info("HTTP server started",
			zap.String("address", addr))

		if err := app.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.GetLogger().Fatal("HTTP server failed", zap.Error(err))
		}
	}()
}

// waitForShutdown 等待关闭信号并执行优雅关闭
func (app *Application) waitForShutdown() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	sig := <-quit
	log.GetLogger().Info("Received shutdown signal",
		zap.String("signal", sig.String()))

	// 执行优雅关闭
	app.gracefulShutdown()

	log.GetLogger().Info("Server exited gracefully")
}

// gracefulShutdown 优雅关闭所有资源
func (app *Application) gracefulShutdown() {
	log.GetLogger().Info("Starting graceful shutdown...")

	// 1. 关闭 HTTP 服务器（停止接收新请求）
	if app.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		if err := app.httpServer.Shutdown(ctx); err != nil {
			log.GetLogger().Error("HTTP server shutdown failed", zap.Error(err))
		} else {
			log.GetLogger().Info("HTTP server stopped")
		}
		cancel()
	}

	// 2. 关闭业务层资源（按依赖顺序反向关闭）
	if app.userHandler != nil {
		if err := app.userHandler.Close(); err != nil {
			log.GetLogger().Error("User handler close failed", zap.Error(err))
		}
	}

	// 3. 关闭 gRPC 连接
	client.CloseAllClients()

	// 4. 关闭 Redis 连接
	if err := db_redis.CloseRedis(); err != nil {
		log.GetLogger().Error("Redis close failed", zap.Error(err))
	}

	// 注意：MinIO 客户端由内部管理，无需显式关闭

	log.GetLogger().Info("Graceful shutdown completed")
}

// initGinEngine 初始化 Gin 引擎
func (app *Application) initGinEngine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	// 注册全局中间件
	engine.Use(
		middleware.Recovery(),
		middleware.Cors(),
		middleware.AuditLogMiddleware(),
		gin.Logger(),
	)

	// 注册路由
	app.registerRoutes(engine)

	return engine
}

// registerRoutes 注册所有路由
func (app *Application) registerRoutes(engine *gin.Engine) {
	basePath := app.cfg.Console.HTTPPath
	if basePath == "" {
		basePath = defaultHTTPBasePath
	}

	// 初始化处理器
	app.userHandler = handler.NewUserHandler()
	app.sysSettingHandler = handler.NewUserSysSettingHandler()

	// 注册公开路由（无需认证）
	app.registerPublicRoutes(engine, basePath)

	// 注册业务路由（需要认证）
	router.NewRouter().Register(engine, basePath)
}

// registerPublicRoutes 注册公开路由
func (app *Application) registerPublicRoutes(engine *gin.Engine, basePath string) {
	pub := engine.Group(basePath)

	// 用户相关公开接口
	pub.GET("/user/captcha", app.userHandler.GetCaptcha)
	pub.POST("/user/login", app.userHandler.Login)
	pub.POST("/user/register", app.userHandler.Register)
	pub.POST("/user/send-register-email-code", app.userHandler.SendRegisterEmailCode)
	pub.POST("/user/send-reset-password-email-code", app.userHandler.SendResetPasswordEmailCode)
	pub.POST("/user/reset-password", app.userHandler.ResetPassword)
	pub.POST("/user/qucik-login", app.userHandler.RedeemTicket)

	// 系统设置公开接口
	pub.GET("/admin/user/sys-setting/list", app.sysSettingHandler.GetSysSettingList)
	pub.GET("/user/sys-setting", app.sysSettingHandler.GetSysSetting)

	// 健康检查
	engine.GET("/health", app.healthHandler)
	engine.GET("/health/services", app.servicesHealthHandler)

	// Swagger 文档（需要认证）
	authGroup := engine.Group("")
	authGroup.Use(middleware.Auth())
	authGroup.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// healthHandler HTTP 健康检查
func (app *Application) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// servicesHealthHandler 服务健康检查
func (app *Application) servicesHealthHandler(c *gin.Context) {
	statuses := app.healthChecker.GetStatus()
	services := make(gin.H, len(statuses))
	allHealthy := true

	for name, s := range statuses {
		services[name] = gin.H{
			"status":  s.Status,
			"healthy": s.Healthy,
		}
		if !s.Healthy {
			allHealthy = false
		}
	}

	statusCode := http.StatusOK
	if !allHealthy {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, gin.H{
		"status":   "ok",
		"services": services,
	})
}

// printServiceStatus 打印服务连接状态
func (app *Application) printServiceStatus() {
	fmt.Println()
	fmt.Println("┌──────────────────────────────────────────────────────────────┐")
	fmt.Println("│                     Backend Services Status                  │")
	fmt.Println("├──────────────────────────────────────────────────────────────┤")

	for name, s := range app.healthChecker.GetStatus() {
		fmt.Printf("│ %-20s : %-36s │\n", name, s.Status)
	}

	fmt.Println("└──────────────────────────────────────────────────────────────┘")
	fmt.Println()
}

// printBanner 打印启动横幅
func printBanner() {
	fmt.Println(`
╔═══════════════════════════════════════════════════════════╗
║              CSM Gateway Console                          ║
║              Cloud Speed Master                           ║
╚═══════════════════════════════════════════════════════════╝`)
	log.GetLogger().Info("CSM Gateway Console starting...")
}

func main() {
	app := NewApplication()
	if err := app.Run(); err != nil {
		log.GetLogger().Fatal("Application startup failed", zap.Error(err))
		os.Exit(1)
	}
}

// ========== HealthChecker ==========

// HealthChecker 服务健康检查器
type HealthChecker struct {
	services map[string]*ServiceStatus
	mu       sync.RWMutex
}

// ServiceStatus 服务状态
type ServiceStatus struct {
	Name    string
	Target  string
	Status  string
	Healthy bool
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		services: make(map[string]*ServiceStatus),
	}
}

// AddService 添加服务状态
func (hc *HealthChecker) AddService(name, target, status string, healthy bool) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	hc.services[name] = &ServiceStatus{
		Name:    name,
		Target:  target,
		Status:  status,
		Healthy: healthy,
	}
}

// GetStatus 获取所有服务状态
func (hc *HealthChecker) GetStatus() map[string]*ServiceStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	// 返回副本
	result := make(map[string]*ServiceStatus, len(hc.services))
	for k, v := range hc.services {
		result[k] = v
	}
	return result
}

// AllHealthy 检查所有服务是否健康
func (hc *HealthChecker) AllHealthy() bool {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	for _, s := range hc.services {
		if !s.Healthy {
			return false
		}
	}
	return true
}
