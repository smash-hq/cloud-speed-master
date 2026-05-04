package tencent

import (
	"context"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *dnspod.Client
}

// List 获取 DNS 记录列表
func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Tencent] DNS.List - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if err := s.validateIdent(); err != nil {
		return nil, err
	}

	// 构建请求
	req := s.buildRecordListRequest()

	// 执行查询
	resp, err := s.client.DescribeRecordList(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to list records: %w", err)
	}

	// 转换记录
	records := s.convertRecordList(resp.Response.RecordList)
	log.GetLogger().InfoF("[Tencent] DNS.List success - count: %d", len(records))

	return records, nil
}

// Create 创建单条 DNS 记录
func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Tencent] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)

	if err := s.validateIdent(); err != nil {
		return "", err
	}

	if err := validateRecord(record); err != nil {
		return "", err
	}

	// 构建请求
	req := s.buildCreateRecordRequest(record)

	// 执行创建
	resp, err := s.client.CreateRecord(req)
	if err != nil {
		return "", fmt.Errorf("tencent: failed to create record: %w", err)
	}

	recordID := formatRecordID(*resp.Response.RecordId)
	log.GetLogger().InfoF("[Tencent] DNS.Create success - record_id: %s", recordID)

	return recordID, nil
}

// Get 获取单条记录详情
func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Tencent] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)

	if err := s.validateIdent(); err != nil {
		return nil, err
	}

	if recordID == "" {
		return nil, fmt.Errorf("tencent: record ID is empty")
	}

	// 解析 ID
	domainID, recordIDUint, err := parseIDs(s.ident.ID, recordID)
	if err != nil {
		return nil, err
	}

	// 构建请求
	req := s.buildGetRecordRequest(domainID, recordIDUint)

	// 执行查询
	resp, err := s.client.DescribeRecord(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get record: %w", err)
	}

	sdkRecord := s.convertRecord(resp.Response.RecordInfo)
	log.GetLogger().InfoF("[Tencent] DNS.Get success - request_id: %s", *resp.Response.RequestId)

	return sdkRecord, nil
}

// Update 更新单条记录
func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)

	if err := s.validateIdent(); err != nil {
		return err
	}

	if err := validateRecord(record); err != nil {
		return err
	}

	// 解析 ID
	domainID, recordIDUint, err := parseIDs(s.ident.ID, record.ID)
	if err != nil {
		return err
	}

	// 构建请求
	req := s.buildUpdateRecordRequest(record, domainID, recordIDUint)

	// 执行更新
	resp, err := s.client.ModifyRecord(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to update record: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] DNS.Update success - record_id: %v", *resp.Response.RecordId)
	return nil
}

// Delete 删除单条记录
func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)

	if err := s.validateIdent(); err != nil {
		return err
	}

	if recordID == "" {
		return fmt.Errorf("tencent: record ID is empty")
	}

	// 解析 ID
	domainID, recordIDUint, err := parseIDs(s.ident.ID, recordID)
	if err != nil {
		return err
	}

	// 构建请求
	req := s.buildDeleteRecordRequest(domainID, recordIDUint)

	// 执行删除
	resp, err := s.client.DeleteRecord(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to delete record: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] DNS.Delete success - request_id: %s", *resp.Response.RequestId)
	return nil
}

// Import 批量导入 DNS 记录
func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)

	if err := s.validateIdent(); err != nil {
		return err
	}

	if len(records) == 0 {
		log.GetLogger().InfoF("[Tencent] DNS.Import - no records to import")
		return nil
	}

	successCount, failedCount := s.batchCreateRecords(ctx, records)
	log.GetLogger().InfoF("[Tencent] DNS.Import - completed, success: %d/%d", successCount, len(records))

	if failedCount > 0 {
		return fmt.Errorf("tencent: failed to import %d records", failedCount)
	}

	return nil
}

// DeleteAll 删除所有记录
func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] DNS.DeleteAll - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if err := s.validateIdent(); err != nil {
		return err
	}

	// 获取所有记录
	records, err := s.List(ctx, nil)
	if err != nil {
		return fmt.Errorf("tencent: failed to list records: %w", err)
	}

	if len(records) == 0 {
		log.GetLogger().InfoF("[Tencent] DNS.DeleteAll - no records to delete")
		return nil
	}

	deletedCount, failedCount := s.batchDeleteRecords(ctx, records)
	log.GetLogger().InfoF("[Tencent] DNS.DeleteAll - deleted: %d/%d, failed: %d", deletedCount, len(records), failedCount)

	if failedCount > 0 {
		return fmt.Errorf("tencent: failed to delete %d records", failedCount)
	}

	return nil
}

// ============================================================================
// 辅助函数 - 验证
// ============================================================================

// validateIdent 验证标识符
func (s *dnsService) validateIdent() error {
	if s.ident.ID == "" && s.ident.Name == "" {
		return fmt.Errorf("tencent: zone ID and domain name are required")
	}
	return nil
}

// validateRecord 验证记录参数
func validateRecord(record *sdk.DNSRecord) error {
	if record == nil {
		return fmt.Errorf("tencent: record is nil")
	}
	if record.Type == "" {
		return fmt.Errorf("tencent: record type is required")
	}
	if record.Content == "" {
		return fmt.Errorf("tencent: record content is required")
	}
	return nil
}

// ============================================================================
// 辅助函数 - ID 解析
// ============================================================================

// parseIDs 解析域名 ID 和记录 ID
func parseIDs(domainIDStr, recordIDStr string) (uint64, uint64, error) {
	domainID, err := strconv.ParseUint(domainIDStr, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("tencent: failed to parse domain ID: %w", err)
	}

	recordID, err := strconv.ParseUint(recordIDStr, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("tencent: failed to parse record ID: %w", err)
	}

	return domainID, recordID, nil
}

// formatRecordID 格式化记录 ID
func formatRecordID(id uint64) string {
	return strconv.FormatUint(id, 10)
}

// ============================================================================
// 辅助函数 - 请求构建
// ============================================================================

// buildRecordListRequest 构建记录列表查询请求
func (s *dnsService) buildRecordListRequest() *dnspod.DescribeRecordListRequest {
	req := dnspod.NewDescribeRecordListRequest()
	domainID, _ := strconv.ParseUint(s.ident.ID, 10, 64)

	req.DomainId = common.Uint64Ptr(domainID)
	req.Domain = common.StringPtr(s.ident.Name)
	req.Offset = common.Uint64Ptr(0)
	req.Limit = common.Uint64Ptr(200)

	return req
}

// buildCreateRecordRequest 构建创建记录请求
func (s *dnsService) buildCreateRecordRequest(record *sdk.DNSRecord) *dnspod.CreateRecordRequest {
	req := dnspod.NewCreateRecordRequest()
	domainID, _ := strconv.ParseUint(s.ident.ID, 10, 64)

	req.DomainId = common.Uint64Ptr(domainID)
	req.Domain = common.StringPtr(s.ident.Name)
	req.RecordType = common.StringPtr(record.Type)
	req.SubDomain = common.StringPtr(normalizeSubDomain(s.ident.Name, record.Name))
	req.Value = common.StringPtr(record.Content)

	if record.TTL != 0 {
		req.TTL = common.Uint64Ptr(uint64(record.TTL))
	}

	req.RecordLine = common.StringPtr("默认")
	return req
}

// buildGetRecordRequest 构建获取记录请求
func (s *dnsService) buildGetRecordRequest(domainID, recordID uint64) *dnspod.DescribeRecordRequest {
	req := dnspod.NewDescribeRecordRequest()
	req.DomainId = common.Uint64Ptr(domainID)
	req.RecordId = common.Uint64Ptr(recordID)
	req.Domain = common.StringPtr(s.ident.Name)
	return req
}

// buildUpdateRecordRequest 构建更新记录请求
func (s *dnsService) buildUpdateRecordRequest(record *sdk.DNSRecord, domainID, recordID uint64) *dnspod.ModifyRecordRequest {
	req := dnspod.NewModifyRecordRequest()
	req.RecordId = common.Uint64Ptr(recordID)
	req.DomainId = common.Uint64Ptr(domainID)
	req.Domain = common.StringPtr(s.ident.Name)
	req.RecordType = common.StringPtr(record.Type)
	req.SubDomain = common.StringPtr(normalizeSubDomain(s.ident.Name, record.Name))
	req.Value = common.StringPtr(record.Content)

	if record.TTL != 0 {
		req.TTL = common.Uint64Ptr(uint64(record.TTL))
	}

	req.RecordLine = common.StringPtr("默认")
	return req
}

// buildDeleteRecordRequest 构建删除记录请求
func (s *dnsService) buildDeleteRecordRequest(domainID, recordID uint64) *dnspod.DeleteRecordRequest {
	req := dnspod.NewDeleteRecordRequest()
	req.Domain = common.StringPtr(s.ident.Name)
	req.DomainId = common.Uint64Ptr(domainID)
	req.RecordId = common.Uint64Ptr(recordID)
	return req
}

// ============================================================================
// 辅助函数 - 记录转换
// ============================================================================

// convertRecordList 转换记录列表
func (s *dnsService) convertRecordList(recordList []*dnspod.RecordListItem) []*sdk.DNSRecord {
	result := make([]*sdk.DNSRecord, 0, len(recordList))

	for _, record := range recordList {
		if shouldSkipRecord(record) {
			continue
		}
		result = append(result, s.convertRecordItem(record))
	}

	return result
}

// convertRecordItem 转换单条记录项
func (s *dnsService) convertRecordItem(record *dnspod.RecordListItem) *sdk.DNSRecord {
	timestamp := utils.ParseTime(record.UpdatedOn, time.Time{})

	return &sdk.DNSRecord{
		ID:         formatRecordID(*record.RecordId),
		Name:       *record.Name + "." + s.ident.Name,
		Type:       *record.Type,
		Content:    *record.Value,
		TTL:        int(utils.PointerToUint64(record.TTL)),
		CreatedOn:  timestamp,
		ModifiedOn: timestamp,
	}
}

// convertRecord 转换记录（用于 Get 接口）
func (s *dnsService) convertRecord(record *dnspod.RecordInfo) *sdk.DNSRecord {
	timestamp := utils.ParseTime(record.UpdatedOn, time.Time{})

	return &sdk.DNSRecord{
		ID:         formatRecordID(*record.Id),
		Name:       *record.SubDomain + "." + s.ident.Name,
		Type:       *record.RecordType,
		Content:    *record.Value,
		TTL:        int(utils.PointerToUint64(record.TTL)),
		CreatedOn:  timestamp,
		ModifiedOn: timestamp,
	}
}

// shouldSkipRecord 判断是否应该跳过记录
func shouldSkipRecord(record *dnspod.RecordListItem) bool {
	if record == nil {
		return true
	}
	if record.Type == nil || record.Name == nil || record.Value == nil || record.RecordId == nil {
		return true
	}
	// 跳过 NS 记录
	if *record.Type == "NS" {
		return true
	}
	return false
}

// ============================================================================
// 辅助函数 - 批量操作
// ============================================================================

// batchCreateRecords 批量创建记录
func (s *dnsService) batchCreateRecords(ctx context.Context, records []*sdk.DNSRecord) (int, int) {
	successCount := 0
	failedCount := 0

	for _, record := range records {
		recordID, err := s.Create(ctx, record)
		if err != nil {
			log.GetLogger().WarnF("[Tencent] DNS.Import - failed to create record: %v", err)
			failedCount++
			continue
		}
		log.GetLogger().InfoF("[Tencent] DNS.Import - created record %s successfully", recordID)
		successCount++
	}

	return successCount, failedCount
}

// batchDeleteRecords 批量删除记录
func (s *dnsService) batchDeleteRecords(ctx context.Context, records []*sdk.DNSRecord) (int, int) {
	deletedCount := 0
	failedCount := 0

	for _, record := range records {
		err := s.Delete(ctx, record.ID)
		if err != nil {
			log.GetLogger().WarnF("[Tencent] DNS.DeleteAll - failed to delete record %s: %v", record.ID, err)
			failedCount++
			continue
		}
		deletedCount++
	}

	return deletedCount, failedCount
}

// ============================================================================
// 辅助函数 - 工具
// ============================================================================

// normalizeSubDomain 规范化子域名
func normalizeSubDomain(domain, name string) string {
	trimmedDomain := strings.TrimSuffix(domain, ".")
	trimmedName := strings.TrimSuffix(name, ".")

	if trimmedName == "" || trimmedName == trimmedDomain {
		return "@"
	}

	suffix := "." + trimmedDomain
	if strings.HasSuffix(trimmedName, suffix) {
		trimmedName = strings.TrimSuffix(trimmedName, suffix)
	}

	if trimmedName == "" {
		return "@"
	}

	return trimmedName
}
