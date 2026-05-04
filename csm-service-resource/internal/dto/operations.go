package dto

// ===== CDN 资源操作 DTO =====

// ListCDNResourcesRequest 列出 CDN 资源请求
type ListCDNResourcesRequest struct {
	UserID    string `json:"userId" form:"userId"`
	AccountID string `json:"accountId" form:"accountId"`
	Status    int32  `json:"status" form:"status"`
}

// ListCDNResourcesResponse 列出 CDN 资源响应
type ListCDNResourcesResponse struct {
	Resources []CDNResourceInfo `json:"resources"`
}

// CDNResourceInfo CDN 资源信息
type CDNResourceInfo struct {
	ID          string   `json:"id"`
	Domain      string   `json:"domain"`
	Origin      string   `json:"origin"`
	Cname       string   `json:"cname"`
	ExternalID  string   `json:"externalId"`
	Status      string   `json:"status"`
	StatusCode  int32    `json:"statusCode"`
	NameServers []string `json:"nameServers"`
	SSLStatus   string   `json:"sslStatus"`
	CreatedAt   int64    `json:"createdAt"`
}

// CreateCDNDomainRequest 创建 CDN 域名请求
type CreateCDNDomainRequest struct {
	UserID       string `json:"userId"`
	AccountID    string `json:"accountId" binding:"required"`
	Domain       string `json:"domain" binding:"required"`
	OriginIP     string `json:"originIp" binding:"required"`
	OriginPort   int32  `json:"originPort"`
	EnableSSL    bool   `json:"enableSsl"`
	BusinessType string `json:"businessType"`
	RequestID    string `json:"requestId"`
}

// DeleteCDNDomainRequest 删除 CDN 域名请求
type DeleteCDNDomainRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
	RequestID string `json:"requestId"`
}

// RefreshCDNRequest 刷新 CDN 缓存请求
type RefreshCDNRequest struct {
	UserID    string   `json:"userId"`
	AccountID string   `json:"accountId" binding:"required"`
	DomainID  string   `json:"domainId" binding:"required"`
	URLs      []string `json:"urls" binding:"required"`
	Preload   bool     `json:"preload"`
	RequestID string   `json:"requestId"`
}

// RefreshCDNResponse 刷新 CDN 响应
type RefreshCDNResponse struct {
	TaskID string `json:"taskId"`
	Status string `json:"status"`
}

// EnableCDNSSLRequest 启用 CDN SSL 请求
type EnableCDNSSLRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
	RequestID string `json:"requestId"`
}

// GetDomainStatusRequest 获取域名状态请求
type GetDomainStatusRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
}

// DomainStatusInfo 域名状态信息
type DomainStatusInfo struct {
	Domain      string   `json:"domain"`
	Status      string   `json:"status"`
	Cname       string   `json:"cname"`
	SSLStatus   string   `json:"sslStatus"`
	NameServers []string `json:"nameServers"`
	NSMatched   bool     `json:"nsMatched"`
	ActivatedAt string   `json:"activatedAt"`
}

// UploadCDNCertificateRequest 上传 CDN 证书请求
type UploadCDNCertificateRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	Domain     string `json:"domain" binding:"required"`
	Cert       string `json:"cert" binding:"required"`
	PrivateKey string `json:"privateKey" binding:"required"`
	RequestID  string `json:"requestId"`
}

// GetCDNCertificateRequest 获取 CDN 证书请求
type GetCDNCertificateRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
}

// DeleteCDNCertificateRequest 删除 CDN 证书请求
type DeleteCDNCertificateRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
	RequestID string `json:"requestId"`
}

// CDNCertificateInfo CDN 证书信息
type CDNCertificateInfo struct {
	ID        string `json:"id"`
	Domain    string `json:"domain"`
	Cert      string `json:"cert"`
	Status    string `json:"status"`
	ExpiresAt int64  `json:"expiresAt"`
	CreatedAt int64  `json:"createdAt"`
}

// GetCDNSecurityPolicyRequest 获取 CDN 安全策略请求
type GetCDNSecurityPolicyRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
}

// CDNSecurityPolicy CDN 安全策略
type CDNSecurityPolicy struct {
	Level               string   `json:"level"`
	WAFEnabled          bool     `json:"wafEnabled"`
	RateLimitingEnabled bool     `json:"rateLimitingEnabled"`
	FirewallRules       []string `json:"firewallRules"`
}

// UpdateCDNSecurityPolicyRequest 更新 CDN 安全策略请求
type UpdateCDNSecurityPolicyRequest struct {
	UserID              string   `json:"userId"`
	AccountID           string   `json:"accountId" binding:"required"`
	DomainID            string   `json:"domainId" binding:"required"`
	Level               string   `json:"level"`
	WAFEnabled          bool     `json:"wafEnabled"`
	RateLimitingEnabled bool     `json:"rateLimitingEnabled"`
	FirewallRules       []string `json:"firewallRules"`
	RequestID           string   `json:"requestId"`
}

// GetCDNMetricsRequest 获取 CDN 监控数据请求
type GetCDNMetricsRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	DomainID   string `json:"domainId" binding:"required"`
	MetricType string `json:"metricType" binding:"required"`
	StartTime  int64  `json:"startTime" binding:"required"`
	EndTime    int64  `json:"endTime" binding:"required"`
}

// CDNMetricsData CDN 监控数据
type CDNMetricsData struct {
	Metrics []MetricData `json:"metrics"`
}

// MetricData 监控指标数据
type MetricData struct {
	MetricType string  `json:"metricType"`
	Timestamp  int64   `json:"timestamp"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
}

// GetCDNLogsRequest 获取 CDN 日志请求
type GetCDNLogsRequest struct {
	UserID    string            `json:"userId"`
	AccountID string            `json:"accountId" binding:"required"`
	DomainID  string            `json:"domainId" binding:"required"`
	StartTime int64             `json:"startTime" binding:"required"`
	EndTime   int64             `json:"endTime" binding:"required"`
	Options   map[string]string `json:"options"`
}

// CDNLogsData CDN 日志数据
type CDNLogsData struct {
	Logs []LogEntry `json:"logs"`
}

// LogEntry 日志条目
type LogEntry struct {
	Timestamp  int64  `json:"timestamp"`
	ClientIP   string `json:"clientIp"`
	Method     string `json:"method"`
	URL        string `json:"url"`
	StatusCode int32  `json:"statusCode"`
	BytesSent  int64  `json:"bytesSent"`
	Referer    string `json:"referer"`
	UserAgent  string `json:"userAgent"`
}

// EnableCDNDomainRequest 启用/禁用 CDN 域名请求
type EnableCDNDomainRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	DomainID  string `json:"domainId" binding:"required"`
	Enabled   bool   `json:"enabled" binding:"required"`
	RequestID string `json:"requestId"`
}

// ===== DNS 资源操作 DTO =====

// CreateDNSZoneRequest 创建 DNS 区域请求
type CreateDNSZoneRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	Domain    string `json:"domain" binding:"required"`
	RequestID string `json:"requestId"`
}

// GetDNSZoneRequest 获取 DNS 区域请求
type GetDNSZoneRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	ZoneID    string `json:"zoneId" binding:"required"`
}

// DeleteDNSZoneRequest 删除 DNS 区域请求
type DeleteDNSZoneRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	ZoneID    string `json:"zoneId" binding:"required"`
	RequestID string `json:"requestId"`
}

// ListDNSRecordsRequest 列出 DNS 记录请求
type ListDNSRecordsRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId"`
	ZoneID    string `json:"zoneId" form:"zoneId"`
	ZoneName  string `json:"zoneName" form:"zoneName"`
	Name      string `json:"name" form:"name"`
	Type      string `json:"type" form:"type"`
	Status    *int32 `json:"status" form:"status"`
	Page      int32  `json:"page" form:"page"`
	PageSize  int32  `json:"pageSize" form:"pageSize"`
}

// ListDNSRecordsResponse 列出 DNS 记录响应
type ListDNSRecordsResponse struct {
	Records []DNSRecordInfo `json:"records"`
	Total   int64           `json:"total"`
}

// DNSRecordInfo DNS 记录信息
type DNSRecordInfo struct {
	ID         string `json:"id"`
	ExternalID string `json:"externalId"`
	ZoneID     string `json:"zoneId"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Value      string `json:"value"`
	TTL        int32  `json:"ttl"`
	Priority   int32  `json:"priority"`
	Proxied    bool   `json:"proxied"`
	Status     int32  `json:"status"`
	CreatedAt  int64  `json:"createdAt"`
}

// CreateDNSRecordRequest 创建 DNS 记录请求
type CreateDNSRecordRequest struct {
	ZoneID    string `json:"zoneId" binding:"required"`
	ZoneName  string `json:"zoneName"`
	Name      string `json:"name" binding:"required"`
	Type      string `json:"type" binding:"required"`
	Value     string `json:"value" binding:"required"`
	TTL       int32  `json:"ttl"`
	Priority  int32  `json:"priority"`
	Proxied   bool   `json:"proxied"`
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
}

// AddDNSRecordRequest 添加 DNS 记录请求
type AddDNSRecordRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	ZoneID    string `json:"zoneId" binding:"required"`
	ZoneName  string `json:"zoneName"`
	Name      string `json:"name" binding:"required"`
	Type      string `json:"type" binding:"required"`
	Value     string `json:"value" binding:"required"`
	TTL       int32  `json:"ttl"`
	Priority  int32  `json:"priority"`
	Proxied   bool   `json:"proxied"`
	RequestID string `json:"requestId"`
}

// UpdateDNSRecordRequest 更新 DNS 记录请求
type UpdateDNSRecordRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	RecordID  string `json:"recordId" binding:"required"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Value     string `json:"value"`
	TTL       int32  `json:"ttl"`
	Priority  int32  `json:"priority"`
	Proxied   bool   `json:"proxied"`
	RequestID string `json:"requestId"`
}

// DeleteDNSRecordRequest 删除 DNS 记录请求
type DeleteDNSRecordRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	RecordID  string `json:"recordId" binding:"required"`
	RequestID string `json:"requestId"`
}

// BatchAddDNSRecordsRequest 批量添加 DNS 记录请求
type BatchAddDNSRecordsRequest struct {
	UserID    string              `json:"userId"`
	AccountID string              `json:"accountId" binding:"required"`
	ZoneID    string              `json:"zoneId" binding:"required"`
	ZoneName  string              `json:"zoneName"`
	Records   []AddDNSRecordInput `json:"records" binding:"required,min=1"`
	RequestID string              `json:"requestId"`
}

// AddDNSRecordInput 添加 DNS 记录输入
type AddDNSRecordInput struct {
	Name     string `json:"name" binding:"required"`
	Type     string `json:"type" binding:"required"`
	Value    string `json:"value" binding:"required"`
	TTL      int32  `json:"ttl"`
	Priority int32  `json:"priority"`
	Proxied  bool   `json:"proxied"`
}

// BatchAddDNSRecordsResponse 批量添加 DNS 记录响应
type BatchAddDNSRecordsResponse struct {
	Records []DNSRecordInfo `json:"records"`
	Success int32           `json:"success"`
	Failed  int32           `json:"failed"`
}

// ImportDNSRecordsRequest 导入 DNS 记录请求
type ImportDNSRecordsRequest struct {
	UserID    string              `json:"userId"`
	AccountID string              `json:"accountId" binding:"required"`
	ZoneID    string              `json:"zoneId" binding:"required"`
	ZoneName  string              `json:"zoneName"`
	Records   []AddDNSRecordInput `json:"records" binding:"required,min=1"`
	RequestID string              `json:"requestId"`
}

// ImportDNSRecordsResponse 导入 DNS 记录响应
type ImportDNSRecordsResponse struct {
	Records []DNSRecordInfo `json:"records"`
	Success int32           `json:"success"`
	Failed  int32           `json:"failed"`
}

// DeleteAllDNSRecordsRequest 删除所有 DNS 记录请求
type DeleteAllDNSRecordsRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	ZoneID    string `json:"zoneId" binding:"required"`
	RequestID string `json:"requestId"`
}

// DeleteAllDNSRecordsResponse 删除所有 DNS 记录响应
type DeleteAllDNSRecordsResponse struct {
	Deleted int32 `json:"deleted"`
}

// ===== 存储资源操作 DTO =====

// ListBucketsRequest 列出 Buckets 请求
type ListBucketsRequest struct {
	UserID    string `json:"userId" form:"userId"`
	AccountID string `json:"accountId" form:"accountId"`
	Region    string `json:"region" form:"region"`
}

// ListBucketsResponse 列出 Buckets 响应
type ListBucketsResponse struct {
	Buckets []BucketInfo `json:"buckets"`
}

// BucketInfo Bucket 信息
type BucketInfo struct {
	ID           string `json:"id"`
	ExternalID   string `json:"externalId"`
	Name         string `json:"name"`
	Region       string `json:"region"`
	StorageClass string `json:"storageClass"`
	CreatedAt    int64  `json:"createdAt"`
}

// CreateBucketRequest 创建 Bucket 请求
type CreateBucketRequest struct {
	UserID       string `json:"userId"`
	AccountID    string `json:"accountId" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Region       string `json:"region" binding:"required"`
	StorageClass string `json:"storageClass"`
	RequestID    string `json:"requestId"`
}

// DeleteBucketRequest 删除 Bucket 请求
type DeleteBucketRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	BucketName string `json:"bucketName" binding:"required"`
	RequestID  string `json:"requestId"`
}

// GetBucketInfoRequest 获取 Bucket 信息请求
type GetBucketInfoRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	BucketName string `json:"bucketName" binding:"required"`
}

// ListFileSystemsRequest 列出文件系统请求
type ListFileSystemsRequest struct {
	UserID    string `json:"userId" form:"userId"`
	AccountID string `json:"accountId" form:"accountId"`
}

// ListFileSystemsResponse 列出文件系统响应
type ListFileSystemsResponse struct {
	FileSystems []FileSystemInfo `json:"fileSystems"`
}

// FileSystemInfo 文件系统信息
type FileSystemInfo struct {
	ID         string `json:"id"`
	ExternalID string `json:"externalId"`
	Name       string `json:"name"`
	Region     string `json:"region"`
	Protocol   string `json:"protocol"`
	CapacityGB int64  `json:"capacityGb"`
	Status     string `json:"status"`
	CreatedAt  int64  `json:"createdAt"`
}

// CreateFileSystemRequest 创建文件系统请求
type CreateFileSystemRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Region     string `json:"region" binding:"required"`
	Protocol   string `json:"protocol" binding:"required"`
	CapacityGB int64  `json:"capacityGb" binding:"required"`
	RequestID  string `json:"requestId"`
}

// DeleteFileSystemRequest 删除文件系统请求
type DeleteFileSystemRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	FsID      string `json:"fsId" binding:"required"`
	RequestID string `json:"requestId"`
}

// GetFileSystemInfoRequest 获取文件系统信息请求
type GetFileSystemInfoRequest struct {
	UserID    string `json:"userId"`
	AccountID string `json:"accountId" binding:"required"`
	FsID      string `json:"fsId" binding:"required"`
}

// ===== 数据库资源操作 DTO =====

// ListDBInstancesRequest 列出数据库实例请求
type ListDBInstancesRequest struct {
	UserID    string `json:"userId" form:"userId"`
	AccountID string `json:"accountId" form:"accountId"`
	Engine    string `json:"engine" form:"engine"`
	Status    string `json:"status" form:"status"`
}

// ListDBInstancesResponse 列出数据库实例响应
type ListDBInstancesResponse struct {
	Instances []DBInstanceInfo `json:"instances"`
}

// DBInstanceInfo 数据库实例信息
type DBInstanceInfo struct {
	ID            string `json:"id"`
	ExternalID    string `json:"externalId"`
	Name          string `json:"name"`
	Engine        string `json:"engine"`
	Version       string `json:"version"`
	Region        string `json:"region"`
	InstanceClass string `json:"instanceClass"`
	StorageGB     int64  `json:"storageGb"`
	Endpoint      string `json:"endpoint"`
	Port          int32  `json:"port"`
	Status        string `json:"status"`
	CreatedAt     int64  `json:"createdAt"`
}

// CreateDBInstanceRequest 创建数据库实例请求
type CreateDBInstanceRequest struct {
	UserID        string `json:"userId"`
	AccountID     string `json:"accountId" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Engine        string `json:"engine" binding:"required"`
	Version       string `json:"version" binding:"required"`
	Region        string `json:"region" binding:"required"`
	InstanceClass string `json:"instanceClass" binding:"required"`
	StorageGB     int64  `json:"storageGb" binding:"required"`
	RequestID     string `json:"requestId"`
}

// DeleteDBInstanceRequest 删除数据库实例请求
type DeleteDBInstanceRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	RequestID  string `json:"requestId"`
}

// GetDBInstanceInfoRequest 获取数据库实例信息请求
type GetDBInstanceInfoRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
}

// StartDBInstanceRequest 启动数据库实例请求
type StartDBInstanceRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	RequestID  string `json:"requestId"`
}

// StopDBInstanceRequest 停止数据库实例请求
type StopDBInstanceRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	RequestID  string `json:"requestId"`
}

// RebootDBInstanceRequest 重启数据库实例请求
type RebootDBInstanceRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	RequestID  string `json:"requestId"`
}

// ModifyDBInstanceRequest 修改数据库实例配置请求
type ModifyDBInstanceRequest struct {
	UserID     string            `json:"userId"`
	AccountID  string            `json:"accountId" binding:"required"`
	InstanceID string            `json:"instanceId" binding:"required"`
	Params     map[string]string `json:"params" binding:"required"`
	RequestID  string            `json:"requestId"`
}

// ListDatabasesRequest 列出数据库请求
type ListDatabasesRequest struct {
	UserID     string `json:"userId" form:"userId"`
	AccountID  string `json:"accountId" form:"accountId"`
	InstanceID string `json:"instanceId" form:"instanceId" binding:"required"`
}

// ListDatabasesResponse 列出数据库响应
type ListDatabasesResponse struct {
	Databases []DatabaseInfo `json:"databases"`
}

// DatabaseInfo 数据库信息
type DatabaseInfo struct {
	ID         string `json:"id"`
	ExternalID string `json:"externalId"`
	InstanceID string `json:"instanceId"`
	Name       string `json:"name"`
	Charset    string `json:"charset"`
	Collation  string `json:"collation"`
	CreatedAt  int64  `json:"createdAt"`
}

// CreateDatabaseRequest 创建数据库请求
type CreateDatabaseRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	DBName     string `json:"dbName" binding:"required"`
	Charset    string `json:"charset"`
	Collation  string `json:"collation"`
	RequestID  string `json:"requestId"`
}

// DeleteDatabaseRequest 删除数据库请求
type DeleteDatabaseRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	DBName     string `json:"dbName" binding:"required"`
	RequestID  string `json:"requestId"`
}

// GetDatabaseInfoRequest 获取数据库信息请求
type GetDatabaseInfoRequest struct {
	UserID     string `json:"userId"`
	AccountID  string `json:"accountId" binding:"required"`
	InstanceID string `json:"instanceId" binding:"required"`
	DBName     string `json:"dbName" binding:"required"`
}
