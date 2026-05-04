package db

import (
	"context"
	"csm-common/csm_cfg"
	"csm-common/global"
	"csm-common/log"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

const (
	defaultMaxOpenConns   = 100
	defaultMaxIdleConns   = 10
	defaultMaxLifetime    = 3600 // seconds
	defaultConnectTimeout = 10 * time.Second
)

// InitDB 初始化数据库连接（支持 PostgreSQL）
// 返回 error 让调用方决定如何处理连接失败
func InitDB() error {
	cfg := csm_cfg.GetConfig()
	if cfg == nil {
		return fmt.Errorf("failed to load config")
	}

	if cfg.Db == nil {
		return fmt.Errorf("database configuration not found")
	}

	driver := cfg.Db.Driver
	maxOpen := cfg.Db.MaxOpen
	maxIdle := cfg.Db.MaxIdle
	maxLife := cfg.Db.MaxLife
	dsn := cfg.Db.DSN

	// 应用默认值
	if maxOpen <= 0 {
		maxOpen = defaultMaxOpenConns
	}
	if maxIdle <= 0 {
		maxIdle = defaultMaxIdleConns
	}
	if maxLife <= 0 {
		maxLife = defaultMaxLifetime
	}

	var db *gorm.DB
	var err error

	switch strings.ToLower(driver) {
	case "postgres", "postgresql":
		db, err = initPostgres(dsn, maxOpen, maxIdle, maxLife)
		if err != nil {
			return fmt.Errorf("init postgres failed: %w", err)
		}
	case "mysql":
		return fmt.Errorf("MySQL database support is not implemented")
	default:
		log.GetLogger().Warn("Unknown database driver, using PostgreSQL as default",
			zap.String("driver", driver))
		db, err = initPostgres(dsn, maxOpen, maxIdle, maxLife)
		if err != nil {
			return fmt.Errorf("init postgres failed: %w", err)
		}
	}

	// 确保数据库存在
	if err := ensureDatabaseExists(db, dsn); err != nil {
		log.GetLogger().Warn("Failed to ensure database exists", zap.Error(err))
	}

	log.GetLogger().Info("Database connected successfully",
		zap.String("driver", driver),
		zap.Int("max_open_conns", maxOpen),
		zap.Int("max_idle_conns", maxIdle))

	global.CSMDB = db
	return nil
}

// initPostgres 初始化 PostgreSQL 连接
func initPostgres(dsn string, maxOpen, maxIdle, maxLife int) (*gorm.DB, error) {
	serverDSN := convertToServerDSN(dsn)

	// 设置上海时区，确保时间处理正确
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, fmt.Errorf("load location failed: %w", err)
	}

	config := &gorm.Config{
		Logger: log.NewGormLogger(log.GetLogger().GetZapLogger()),
		NamingStrategy: schema.NamingStrategy{
			SingularTable: false,
		},
		DisableForeignKeyConstraintWhenMigrating: true,
		NowFunc: func() time.Time {
			return time.Now().In(shanghai)
		},
	}

	db, err := gorm.Open(postgres.Open(serverDSN), config)
	if err != nil {
		return nil, fmt.Errorf("gorm open failed: %w", err)
	}

	// 显式设置数据库会话时区为 Asia/Shanghai
	if err := db.Exec("SET timezone = 'Asia/Shanghai'").Error; err != nil {
		return nil, fmt.Errorf("set database timezone failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db connection failed: %w", err)
	}

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(time.Duration(maxLife) * time.Second)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), defaultConnectTimeout)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}

// ensureDatabaseExists 确保数据库存在，如果不存在则创建
func ensureDatabaseExists(db *gorm.DB, fullDSN string) error {
	dbName, err := extractPostgresDatabaseName(fullDSN)
	if err != nil {
		return fmt.Errorf("extract database name failed: %w", err)
	}

	if dbName == "" || dbName == "postgres" {
		return nil
	}

	// 检查数据库是否存在
	var exists bool
	err = db.Raw("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists).Error
	if err != nil {
		return fmt.Errorf("check database existence failed: %w", err)
	}

	if exists {
		log.GetLogger().Debug("Database already exists", zap.String("database", dbName))
		return nil
	}

	// 数据库不存在，创建它
	log.GetLogger().Info("Database not found, creating...", zap.String("database", dbName))

	// 使用参数化查询防止 SQL 注入（虽然 dbname 通常来自配置）
	createSQL := fmt.Sprintf("CREATE DATABASE %s WITH ENCODING='UTF8'", pqQuoteIdentifier(dbName))
	if err := db.Exec(createSQL).Error; err != nil {
		return fmt.Errorf("create database failed: %w", err)
	}

	log.GetLogger().Info("Database created successfully", zap.String("database", dbName))
	return nil
}

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate(dst ...interface{}) error {
	DB := global.CSMDB
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	if err := DB.AutoMigrate(dst...); err != nil {
		log.GetLogger().Error("Database auto migration failed", zap.Error(err))
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	log.GetLogger().Info("Database tables created/migrated successfully")
	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	log.GetLogger().Info("Closing database connection")

	if global.CSMDB == nil {
		log.GetLogger().Warn("Database connection is nil, nothing to close")
		return nil
	}

	sqlDB, err := global.CSMDB.DB()
	if err != nil {
		log.GetLogger().Error("Failed to get database connection", zap.Error(err))
		return fmt.Errorf("get db connection failed: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		log.GetLogger().Error("Failed to close database connection", zap.Error(err))
		return fmt.Errorf("close db failed: %w", err)
	}

	log.GetLogger().Info("Database connection closed successfully")
	return nil
}

// convertToServerDSN 将 PostgreSQL DSN 转换为连接到默认数据库的 DSN
func convertToServerDSN(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return replaceKeyValueParam(dsn, "dbname", "postgres")
	}

	if parsed.Path != "" {
		dbName := strings.TrimPrefix(parsed.Path, "/")
		if dbName != "" {
			return strings.Replace(dsn, "/"+dbName, "/postgres", 1)
		}
	}

	return dsn
}

// replaceKeyValueParam 替换 key=value 格式的参数
func replaceKeyValueParam(dsn string, key, value string) string {
	parts := strings.Fields(dsn)
	for i, part := range parts {
		if strings.HasPrefix(part, key+"=") {
			parts[i] = key + "=" + value
			break
		}
	}
	return strings.Join(parts, " ")
}

// extractPostgresDatabaseName 从 PostgreSQL DSN 中提取数据库名
func extractPostgresDatabaseName(dsn string) (string, error) {
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		parsed, err := url.Parse(dsn)
		if err != nil {
			return "", err
		}
		return strings.TrimPrefix(parsed.Path, "/"), nil
	}

	parts := strings.Fields(dsn)
	for _, part := range parts {
		if strings.HasPrefix(part, "dbname=") {
			return strings.TrimPrefix(part, "dbname="), nil
		}
	}

	return "", nil
}

// pqQuoteIdentifier PostgreSQL 标识符引用（防止 SQL 注入）
func pqQuoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
