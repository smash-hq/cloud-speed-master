package global

import (
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (

	// CSMDB 默认数据库连接
	CSMDB *gorm.DB

	// CSMRedis 默认 Redis 客户端（每个微服务一个实例）
	CSMRedis *redis.Client

	// CSMOSS MinIO 客户端
	CSMOSS *minio.Client
)

func GetCSMDB() *gorm.DB {
	return CSMDB
}

func GetCSMRedis() *redis.Client {
	return CSMRedis
}

func GetCSMOSS() *minio.Client {
	return CSMOSS
}
