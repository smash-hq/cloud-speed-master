package handler

import (
	"csm-common/oss_minio"
	"csm-common/response"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type OSSHandler struct{}

// NewMinioHandler 创建 OSS 处理器
func NewMinioHandler() *OSSHandler {
	return &OSSHandler{}
}

// CreateBucket 创建存储桶
// @Summary 创建 MinIO 存储桶
// @Description 创建新的 MinIO 存储桶用于存放对象
// @Tags OSS 对象存储
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name query string true "存储桶名称"
// @Success 200 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "创建失败"
// @Router /api/oss/bucket [post]
func (*OSSHandler) CreateBucket(c *gin.Context) {
	bucketName := c.Query("name")
	err := oss_minio.CreateBucket(c, bucketName)
	if err != nil {
		response.FailWithMessage(c, "create bucket failed")
		return
	}
	response.Success(c, "create bucket success")
}

// Upload 上传文件
// @Summary 上传文件到 MinIO
// @Description 上传文件到 MinIO 对象存储，支持各种文件格式
// @Tags OSS 对象存储
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "要上传的文件"
// @Success 201 {object} response.Response "上传成功，返回文件路径"
// @Failure 400 {object} response.Response "文件不存在"
// @Failure 500 {object} response.Response "上传失败"
// @Router /api/oss/upload [post]
func (a *OSSHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is not exist"})
		return
	}
	// 限制图片大小

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "open file failed"})
		return
	}
	defer src.Close()

	contentType := file.Header.Get("Content-Type")

	name, err := oss_minio.PutObject(c, &oss_minio.PutObjectData{
		ObjectName:  file.Filename,
		Reader:      src,
		Size:        file.Size,
		ContentType: contentType,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "upload failed", "details": err.Error()})
		return
	}

	response.SuccessCreatedWithMessage(c, "upload success", name)
}

// Download 下载文件
// @Summary 获取文件下载链接
// @Description 获取 MinIO 文件的预签名下载 URL，链接默认 1 小时有效
// @Tags OSS 对象存储
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param file query string true "文件路径（对象键）"
// @Success 200 {object} response.Response "成功返回预签名 URL"
// @Failure 400 {object} response.Response "文件参数不能为空"
// @Failure 500 {object} response.Response "生成签名失败"
// @Router /api/oss/download [get]
func (*OSSHandler) Download(c *gin.Context) {
	fileName := c.Query("file")
	if fileName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`file` cannot be empty"})
		return
	}

	expiry := time.Hour // 链接1小时有效

	presignedURL, err := oss_minio.GetPresignedURL(c, fileName, expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "sign url success", "details": err.Error()})
		return
	}

	response.SuccessWithDataOnly(c, presignedURL)
}

// DeleteFile 删除文件
// @Summary 删除 MinIO 文件
// @Description 从 MinIO 对象存储中删除指定文件
// @Tags OSS 对象存储
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param file query string true "文件路径（对象键）"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "文件参数不能为空"
// @Failure 500 {object} response.Response "删除失败"
// @Router /api/oss/delete [delete]
func (*OSSHandler) DeleteFile(c *gin.Context) {
	fileName := c.Query("file")
	if fileName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "`file` cannot be empty"})
		return
	}

	err := oss_minio.DeleteObject(c, fileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed", "details": err.Error()})
		return
	}

	response.Success(c, "delete success")
}
