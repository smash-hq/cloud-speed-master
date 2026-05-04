package main

import (
	"context"
	"csm-common/csm_cfg"
	"csm-common/db"
	"csm-common/db_redis"
	"csm-common/global"
	"csm-common/grpcutil"
	"csm-common/log"
	"csm-common/task"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-resource/internal/handler"
	"github.com/cloud-speed/csm-service-resource/internal/service"
	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	// 启动服务
	startService()
}

// startService 启动服务（支持优雅关闭）
func startService() {
	printBanner()

	// 加载配置
	csm_cfg.Load("application.yaml")
	cfg := csm_cfg.GetConfig()

	// 初始化数据库
	if err := db.InitDB(); err != nil {
		log.GetLogger().Fatal("Failed to initialize database", zap.Error(err))
	}
	db.AutoMigrate(
	//model.CloudVendorApply{},
	//model.CDNDomain{},
	//model.DeploymentTask{},
	//model.DeploymentTaskStep{},
	)
	defer func() {
		if err := db.CloseDB(); err != nil {
			log.GetLogger().Error("Failed to close database", zap.Error(err))
		}
	}()
	log.GetLogger().Info("✅ Database initialized")

	// 初始化 Redis
	if err := db_redis.Init(); err != nil {
		log.GetLogger().Fatal("Failed to initialize Redis", zap.Error(err))
	}
	defer db_redis.CloseRedis()
	log.GetLogger().Info("✅ Redis initialized")

	// 初始化 SDK 管理器
	sdk.InitSDKManager()
	vendors.InitRegister() // 注册所有云厂商驱动
	log.GetLogger().Info("✅ SDK managers initialized")

	// 初始化部署服务
	deployService := service.NewDeployService(global.GetCSMDB())
	log.GetLogger().Info("✅ Deploy service initialized")

	// 初始化任务队列
	task.New(global.GetCSMRedis())

	// 启动任务工作器（后台消费 Redis Stream）
	taskCtx, taskCancel := context.WithCancel(context.Background())
	go func() {
		if err := deployService.StartTaskWorker(taskCtx); err != nil && !errors.Is(err, context.Canceled) {
			log.GetLogger().Error("Task worker exited with error", zap.Error(err))
		}
	}()
	log.GetLogger().Info("✅ Task worker started (background)")

	gRPCPort := cfg.Service.GRPCPort
	driver := cfg.Db.Driver
	log.GetLogger().Info("Configuration loaded",
		zap.Int("grpc_port", gRPCPort),
		zap.String("db_driver", driver))

	// 创建并启动 gRPC 服务器
	grpcServer := createGRPCServer(deployService)

	// 监听端口
	addr := fmt.Sprintf(":%d", gRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.GetLogger().Fatal("❌ Failed to listen", zap.Error(err))
	}

	// 打印启动信息
	printStartupInfo(gRPCPort, driver)

	log.GetLogger().Info("✅ Resource service is ready to serve requests",
		zap.String("address", lis.Addr().String()))

	// 优雅启动和关闭
	gracefulServe(grpcServer, lis, taskCancel)
}

// createGRPCServer 创建 gRPC 服务器
func createGRPCServer(deployService *service.DeployService) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpcutil.ChainStreamInterceptor(),
		grpcutil.UnaryServerInterceptor(),
	)

	// 注册健康检查服务
	healthServer := health.NewServer()
	healthServer.SetServingStatus("ResourceService", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// 注册资源服务 handler
	resourceHandler := handler.NewResourceHandler(deployService)
	pb.RegisterResourceServiceServer(grpcServer, resourceHandler)

	// 注册驱动厂商服务 handler
	driverVendorHandler := handler.NewDriverVendorHandler()
	pb.RegisterResourceDriverVendorServiceServer(grpcServer, driverVendorHandler)

	log.GetLogger().Info("gRPC services registered")
	return grpcServer
}

// gracefulServe 优雅启动 gRPC 服务器（支持优雅关闭）
func gracefulServe(grpcServer *grpc.Server, lis net.Listener, taskCancel context.CancelFunc) {
	// 在 goroutine 中启动 gRPC 服务器
	go func() {
		log.GetLogger().Info("🚀 Starting gRPC server...")
		if err := grpcServer.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			log.GetLogger().Fatal("❌ Failed to serve", zap.Error(err))
		}
	}()

	// 监听退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit,
		syscall.SIGINT,  // Ctrl+C
		syscall.SIGTERM, // kill 命令
		syscall.SIGHUP,  // 终端挂起
		syscall.SIGQUIT, // 退出信号
	)

	// 等待退出信号
	sig := <-quit
	log.GetLogger().Info("🛑 Received shutdown signal",
		zap.String("signal", sig.String()),
		zap.Time("shutdown_time", time.Now()))

	// 开始优雅关闭
	gracefulShutdown(grpcServer, taskCancel)
}

// gracefulShutdown 优雅关闭 gRPC 服务器
func gracefulShutdown(grpcServer *grpc.Server, taskCancel context.CancelFunc) {
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	shutdownComplete := make(chan struct{})

	go func() {
		defer close(shutdownComplete)

		log.GetLogger().Info("🔄 Starting graceful shutdown...")

		// 1. 停止任务工作器
		log.GetLogger().Info("⏹️  Stopping task worker...")
		taskCancel()
		log.GetLogger().Info("✅ Task worker stopped")

		// 2. 停止接收新连接（优雅停止）
		log.GetLogger().Info("⏹️  Stopping gRPC server (graceful)...")
		grpcServer.GracefulStop()
		log.GetLogger().Info("✅ gRPC server stopped")

		// 3. 关闭数据库连接
		log.GetLogger().Info("⏹️  Closing database connections...")
		if err := db.CloseDB(); err != nil {
			log.GetLogger().Error("Failed to close database", zap.Error(err))
		}
		log.GetLogger().Info("✅ Database connections closed")

		// 4. 清理 SDK 资源
		log.GetLogger().Info("⏹️  Cleaning up SDK resources...")
		sdk.CloseSDKManager()
		log.GetLogger().Info("✅ SDK resources cleaned up")

		log.GetLogger().Info("🎉 Graceful shutdown completed successfully")
	}()

	// 等待完成或超时
	select {
	case <-shutdownComplete:
		log.GetLogger().Info("✨ Server exited gracefully")
	case <-shutdownCtx.Done():
		log.GetLogger().Error("⚠️  Graceful shutdown timeout, forcing exit",
			zap.Duration("timeout", 30*time.Second))

		// 强制停止
		log.GetLogger().Info("⏹️  Forcing server stop...")
		grpcServer.Stop()
		log.GetLogger().Info("💥 Server forced to stop")
		os.Exit(1)
	}
}

// printStartupInfo 打印启动信息
func printStartupInfo(grpcPort int, dbDriver string) {
	printServiceStatus(grpcPort, dbDriver)
}

// printBanner 打印启动横幅
func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════════╗
║                                                           ║
║              CSM Resource Service                         ║
║              Cloud Speed Master                           ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝`

	fmt.Println(banner)
	log.GetLogger().Info("🚀 CSM Resource Service starting...")
}

// printServiceStatus 打印服务状态
func printServiceStatus(grpcPort int, dbDriver string) {
	fmt.Println()
	fmt.Println("┌──────────────────────────────────────────────────────────────┐")
	fmt.Println("│                     Service Configuration                    │")
	fmt.Println("├──────────────────────────────────────────────────────────────┤")
	fmt.Printf("│ gRPC Port        : %-42d│\n", grpcPort)
	fmt.Printf("│ Database Driver  : %-42s│\n", dbDriver)
	fmt.Println("│ Status           : ✅ Ready                                  │")
	fmt.Println("└──────────────────────────────────────────────────────────────┘")
	fmt.Println()
}
