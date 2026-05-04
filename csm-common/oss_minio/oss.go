package oss_minio

import (
	"context"
	"csm-common/csm_cfg"
	"csm-common/global"
	"csm-common/log"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"
)

const (
	defaultExpireTime = time.Hour
	defaultRegion     = ""
)

// Init 初始化 MinIO 客户端并测试连接
func Init() {
	cfg := csm_cfg.GetConfig()
	if cfg == nil {
		panic("failed to load config")
	}

	ossCfg := cfg.OSS
	client, err := minio.New(ossCfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(ossCfg.AccessKey, ossCfg.SecretKey, ""),
		Secure: ossCfg.UseSSL,
	})
	if err != nil {
		log.GetLogger().Error("failed to create MinIO client", zap.Error(err))
		panic(err)
	}

	if err := testMinioClient(client); err != nil {
		log.GetLogger().Error("failed to test MinIO connection", zap.Error(err))
		panic(err)
	}

	log.GetLogger().Info("connected to MinIO successfully", zap.String("endpoint", ossCfg.Endpoint))
	global.CSMOSS = client
}

// testMinioClient 测试 MinIO 客户端连接是否正常
func testMinioClient(client *minio.Client) error {
	ctx := context.Background()

	buckets, err := client.ListBuckets(ctx)
	if err != nil {
		return fmt.Errorf("list buckets failed: %w", err)
	}

	for _, bucket := range buckets {
		log.GetLogger().Info("found MinIO bucket", zap.String("bucket", bucket.Name))
	}

	return nil
}

// PutObjectData 上传对象数据
type PutObjectData struct {
	ObjectName  string    // 原始文件名
	BucketName  string    // OSS 桶名称（为空则使用默认配置）
	Reader      io.Reader // 文件内容读取器
	Size        int64     // 文件大小（字节数），-1 表示未知
	ContentType string    // 文件 MIME 类型
}

// CreateBucket 创建存储桶（如果不存在）
func CreateBucket(ctx context.Context, bucketName string) error {
	if err := validateBucketName(bucketName); err != nil {
		return fmt.Errorf("invalid bucket name: %w", err)
	}

	client := global.GetCSMOSS()

	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		log.GetLogger().Error("failed to check bucket existence",
			zap.String("bucket", bucketName),
			zap.Error(err))
		return fmt.Errorf("check bucket exists failed: %w", err)
	}

	if exists {
		log.GetLogger().Debug("bucket already exists", zap.String("bucket", bucketName))
		return nil
	}

	err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: defaultRegion})
	if err != nil {
		log.GetLogger().Error("failed to create bucket",
			zap.String("bucket", bucketName),
			zap.Error(err))
		return fmt.Errorf("create bucket failed: %w", err)
	}

	log.GetLogger().Info("created bucket successfully", zap.String("bucket", bucketName))
	return nil
}

// PutObject 上传文件到 MinIO
func PutObject(ctx context.Context, pd *PutObjectData) (string, error) {
	if pd == nil {
		return "", fmt.Errorf("put object data cannot be nil")
	}

	if pd.Reader == nil {
		return "", fmt.Errorf("reader cannot be nil")
	}

	if err := validateObjectName(pd.ObjectName); err != nil {
		return "", fmt.Errorf("invalid object name: %w", err)
	}

	client := global.GetCSMOSS()
	bucketName := getBucketName(pd.BucketName)
	fileName := generateUniqueFileName(pd.ObjectName)

	uploadInfo, err := client.PutObject(ctx, bucketName, fileName, pd.Reader, pd.Size, minio.PutObjectOptions{
		ContentType: pd.ContentType,
	})
	if err != nil {
		log.GetLogger().Error("failed to upload object",
			zap.String("bucket", bucketName),
			zap.String("file", fileName),
			zap.Error(err))
		return "", fmt.Errorf("upload file failed: %w", err)
	}

	log.GetLogger().Info("uploaded object successfully",
		zap.String("bucket", bucketName),
		zap.String("key", uploadInfo.Key),
		zap.Int64("size", uploadInfo.Size))

	return fileName, nil
}

// GetPresignedURL 生成文件临时下载链接
func GetPresignedURL(ctx context.Context, objectName string, expire time.Duration) (string, error) {
	if expire <= 0 {
		expire = defaultExpireTime
	}

	if err := validateObjectName(objectName); err != nil {
		return "", fmt.Errorf("invalid object name: %w", err)
	}

	client := global.GetCSMOSS()
	bucketName := getBucketName("")

	presignedURL, err := client.PresignedGetObject(ctx, bucketName, objectName, expire, url.Values{})
	if err != nil {
		log.GetLogger().Error("failed to generate presigned URL",
			zap.String("bucket", bucketName),
			zap.String("object", objectName),
			zap.Error(err))
		return "", fmt.Errorf("generate presigned url failed: %w", err)
	}

	return presignedURL.String(), nil
}

// DeleteObject 删除文件
func DeleteObject(ctx context.Context, objectName string) error {
	if err := validateObjectName(objectName); err != nil {
		return fmt.Errorf("invalid object name: %w", err)
	}

	client := global.GetCSMOSS()
	bucketName := getBucketName("")

	err := client.RemoveObject(ctx, bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		log.GetLogger().Error("failed to delete object",
			zap.String("bucket", bucketName),
			zap.String("object", objectName),
			zap.Error(err))
		return fmt.Errorf("delete file failed: %w", err)
	}

	log.GetLogger().Info("deleted object successfully",
		zap.String("bucket", bucketName),
		zap.String("object", objectName))

	return nil
}

// getBucketName 获取存储桶名称，如果未提供则使用默认配置
func getBucketName(customName string) string {
	if customName != "" {
		return customName
	}

	cfg := csm_cfg.GetConfig()
	if cfg != nil {
		return cfg.OSS.Bucket
	}

	return ""
}

// generateUniqueFileName 生成唯一的文件名
func generateUniqueFileName(originalName string) string {
	ext := getFileExtension(originalName)
	return uuid.New().String() + ext
}

// getFileExtension 获取文件扩展名（包含点号）
func getFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		return ""
	}
	return ext
}

// validateBucketName 验证存储桶名称是否合法
func validateBucketName(name string) error {
	if name == "" {
		return fmt.Errorf("bucket name cannot be empty")
	}

	if len(name) < 3 || len(name) > 63 {
		return fmt.Errorf("bucket name length must be between 3 and 63 characters")
	}

	if strings.ContainsAny(name, "_ ") {
		return fmt.Errorf("bucket name cannot contain underscores or spaces")
	}

	return nil
}

// validateObjectName 验证对象名称是否合法
func validateObjectName(name string) error {
	if name == "" {
		return fmt.Errorf("object name cannot be empty")
	}

	if strings.Contains(name, "..") {
		return fmt.Errorf("object name cannot contain '..'")
	}

	return nil
}
