package main

import (
	"context"
	"csm-common/auth"
	"csm-common/csm_cfg"
	"csm-common/db"
	"csm-common/db_redis"
	"csm-common/grpcutil"
	"csm-common/log"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"csm-protocol/pb"

	"github.com/cloud-speed/csm-service-user/internal/service"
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

	// 初始化 JWT 配置（从全局配置文件加载）
	if err := auth.InitFromGlobalConfig(); err != nil {
		log.GetLogger().Warn("JWT init failed, using default config", zap.Error(err))
	} else {
		log.GetLogger().Info("✅ JWT initialized")
	}

	// 初始化数据库
	if err := db.InitDB(); err != nil {
		log.GetLogger().Fatal("Failed to initialize database", zap.Error(err))
	}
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
	defer func() {
		if err := db_redis.CloseRedis(); err != nil {
			log.GetLogger().Error("Failed to close Redis", zap.Error(err))
		}
	}()
	log.GetLogger().Info("✅ Redis initialized")

	// 初始化表结构
	err := db.AutoMigrate(
	//&model.Users{},
	//&model.Role{},
	//&model.UserRole{},
	//&model.Policy{},
	//&model.RolePolicy{},
	//&model.UserGroup{},
	//&model.UserGroupRelation{},
	//&model.UserLoginLog{},
	//&model.UserOperationLog{},
	//&model.SystemSetting{},
	)
	if err != nil {
		log.GetLogger().Fatal("❌ Failed to migrate database", zap.Error(err))
	}
	log.GetLogger().Info("✅ Database tables migrated")

	gRPCPort := cfg.Service.GRPCPort
	driver := cfg.Db.Driver
	log.GetLogger().Info("Configuration loaded",
		zap.Int("grpc_port", gRPCPort),
		zap.String("db_driver", driver))

	// 创建并启动 gRPC 服务器
	grpcServer := createGRPCServer()

	// 监听端口
	addr := fmt.Sprintf(":%d", gRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.GetLogger().Fatal("❌ Failed to listen", zap.Error(err))
	}

	// 打印启动信息
	printStartupInfo(gRPCPort, driver)

	log.GetLogger().Info("✅ User service is ready to serve requests",
		zap.String("address", lis.Addr().String()))

	// 优雅启动和关闭
	gracefulServe(grpcServer, lis)
}

// createGRPCServer 创建 gRPC 服务器
func createGRPCServer() *grpc.Server {
	grpcServer := grpc.NewServer(
		grpcutil.ChainStreamInterceptor(),
		grpcutil.UnaryServerInterceptor(),
	)

	// 注册健康检查服务
	healthServer := health.NewServer()
	healthServer.SetServingStatus("UserService", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// 注册用户服务相关 gRPC 服务
	pb.RegisterUserServiceServer(grpcServer, service.NewUserService())
	pb.RegisterRoleServiceServer(grpcServer, service.NewRoleService())
	pb.RegisterUserRoleServiceServer(grpcServer, service.NewUserRoleService())
	pb.RegisterPolicyServiceServer(grpcServer, service.NewPolicyService())
	pb.RegisterRolePolicyServiceServer(grpcServer, service.NewRolePolicyService())
	pb.RegisterUserGroupServiceServer(grpcServer, service.NewUserGroupService())
	pb.RegisterUserGroupRelationServiceServer(grpcServer, service.NewUserGroupRelationService())
	pb.RegisterSysSettingServiceServer(grpcServer, service.NewSysSettingService())

	log.GetLogger().Info("gRPC services registered")
	return grpcServer
}

// gracefulServe 优雅启动 gRPC 服务器（支持优雅关闭）
func gracefulServe(grpcServer *grpc.Server, lis net.Listener) {
	// 在 goroutine 中启动 gRPC 服务器
	go func() {
		log.GetLogger().Info("🚀 Starting gRPC server...")
		if err := grpcServer.Serve(lis); err != nil && err != grpc.ErrServerStopped {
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
	gracefulShutdown(grpcServer)
}

// gracefulShutdown 优雅关闭 gRPC 服务器
func gracefulShutdown(grpcServer *grpc.Server) {
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	shutdownComplete := make(chan struct{})

	go func() {
		defer close(shutdownComplete)

		log.GetLogger().Info("🔄 Starting graceful shutdown...")

		// 1. 停止接收新连接（优雅停止）
		log.GetLogger().Info("⏹️  Stopping gRPC server (graceful)...")
		grpcServer.GracefulStop()
		log.GetLogger().Info("✅ gRPC server stopped")

		// 2. 关闭数据库连接
		log.GetLogger().Info("⏹️  Closing database connections...")
		if err := db.CloseDB(); err != nil {
			log.GetLogger().Error("Failed to close database", zap.Error(err))
		}
		log.GetLogger().Info("✅ Database connections closed")

		// 3. 关闭 Redis 连接
		log.GetLogger().Info("⏹️  Closing Redis connections...")
		if err := db_redis.CloseRedis(); err != nil {
			log.GetLogger().Error("Failed to close Redis", zap.Error(err))
		}
		log.GetLogger().Info("✅ Redis connections closed")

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
║              CSM User Service                             ║
║              Cloud Speed Master                           ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝`

	fmt.Println(banner)
	log.GetLogger().Info("🚀 CSM User Service starting...")
}

// printServiceStatus 打印服务状态
func printServiceStatus(grpcPort int, dbDriver string) {
	fmt.Println()
	fmt.Println("┌──────────────────────────────────────────────────────────────┐")
	fmt.Println("│                     Service Configuration                    │")
	fmt.Println("├──────────────────────────────────────────────────────────────┤")
	fmt.Printf("│ gRPC Port        : %-42d│\n", grpcPort)
	fmt.Printf("│ Database Driver  : %-42s│\n", dbDriver)
	fmt.Println("│ Services         : User, Role, Policy, Group, SysSetting     │")
	fmt.Println("│ Status           : ✅ Ready                                  │")
	fmt.Println("└──────────────────────────────────────────────────────────────┘")
	fmt.Println()
}
