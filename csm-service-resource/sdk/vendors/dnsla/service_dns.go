package dnsla

import (
	"context"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla/internal"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *internal.Client
}

// List 获取 DNS 记录列表
func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[DNSla] DNS.List - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if s.ident.ID == "" {
		return nil, fmt.Errorf("dnsla: zone ID is empty")
	}

	var response internal.Response[internal.RecordPageResult]
	endpoint := fmt.Sprintf("/api/recordList?pageIndex=1&pageSize=100&domainId=%s", s.ident.ID)
	err := s.client.Get(ctx, endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to list DNS records: %w", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("dnsla: failed to list DNS records, code=%d", response.Code)
	}

	log.GetLogger().InfoF("[DNSla] DNS.List success - count: %d, name: %s", len(response.Data.Results), s.ident.Name)

	records := make([]*sdk.DNSRecord, 0, len(response.Data.Results))
	for _, r := range response.Data.Results {
		record := convertToSDKRecord(r)
		records = append(records, record)
	}

	return records, nil
}

// Create 创建单条 DNS 记录
func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[DNSla] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)

	if s.ident.ID == "" || s.ident.Name == "" {
		return "", fmt.Errorf("dnsla: zone ID or name is empty")
	}

	if record.Name == "" || record.Type == "" || record.Content == "" {
		return "", fmt.Errorf("dnsla: invalid record parameters")
	}

	// 规范化记录名称和 TTL
	ttl := record.TTL
	if ttl == 0 {
		ttl = 300
	}

	name := utils.NormalizeDNSRecordName(record.Name, s.ident.Name)

	req := internal.AddRecordRequest{
		DomainId: s.ident.ID,
		Type:     strToRecordType(record.Type),
		Host:     name,
		Data:     record.Content,
		Ttl:      ttl,
	}

	var response internal.Response[internal.GeneralID]
	err := s.client.Post(ctx, "/api/record", req, &response)
	if err != nil {
		return "", fmt.Errorf("dnsla: failed to create DNS record: %w", err)
	}

	if response.Code != 200 {
		return "", fmt.Errorf("dnsla: failed to create DNS record, code=%d", response.Code)
	}

	log.GetLogger().InfoF("[DNSla] DNS.Create success - record_id: %s", response.Data.Id)
	return response.Data.Id, nil
}

// Get 获取单条记录详情
func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[DNSla] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)

	if recordID == "" {
		return nil, fmt.Errorf("dnsla: record ID is empty")
	}

	var response internal.Response[internal.Record]
	endpoint := fmt.Sprintf("/api/record?id=%s", recordID)
	err := s.client.Get(ctx, endpoint, &response)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to get DNS record: %w", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("dnsla: failed to get DNS record, code=%d", response.Code)
	}

	record := convertToSDKRecord(response.Data)
	log.GetLogger().InfoF("[DNSla] DNS.Get success - record_id: %s", recordID)
	return record, nil
}

// Update 更新单条记录
func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)

	if record.ID == "" {
		return fmt.Errorf("dnsla: record ID is empty")
	}

	if s.ident.ID == "" {
		return fmt.Errorf("dnsla: zone ID is empty")
	}

	// 获取原记录信息（用于获取完整的域名）
	info, err := s.Get(ctx, record.ID)
	if err != nil {
		return fmt.Errorf("dnsla: failed to get DNS record: %w", err)
	}

	if record.Name == "" || record.Type == "" || record.Content == "" {
		return fmt.Errorf("dnsla: invalid record parameters")
	}

	// 规范化记录名称和 TTL
	ttl := record.TTL
	if ttl == 0 {
		ttl = 1
	}

	name := utils.NormalizeDNSRecordName(record.Name, info.Name)

	req := internal.AddRecordRequest{
		ID:       record.ID,
		DomainId: s.ident.ID,
		Type:     strToRecordType(record.Type),
		Host:     name,
		Data:     record.Content,
		Ttl:      ttl,
	}

	var response internal.Response[internal.GeneralID]
	err = s.client.Put(ctx, "/api/record", req, &response)
	if err != nil {
		return fmt.Errorf("dnsla: failed to update DNS record: %w", err)
	}

	if response.Code != 200 {
		return fmt.Errorf("dnsla: failed to update DNS record, code=%d", response.Code)
	}

	log.GetLogger().InfoF("[DNSla] DNS.Update success - record_id: %s", response.Data.Id)
	return nil
}

// Delete 删除单条记录
func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)

	if recordID == "" {
		return fmt.Errorf("dnsla: record ID is empty")
	}

	var response internal.Response[string]
	endpoint := fmt.Sprintf("/api/record?id=%s", recordID)
	err := s.client.Delete(ctx, endpoint, &response)
	if err != nil {
		return fmt.Errorf("dnsla: failed to delete DNS record: %w", err)
	}

	if response.Code != 200 {
		return fmt.Errorf("dnsla: failed to delete DNS record, code=%d", response.Code)
	}

	log.GetLogger().InfoF("[DNSla] DNS.Delete success - record_id: %s", recordID)
	return nil
}

// Import 批量导入 DNS 记录
func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)

	if s.ident.ID == "" {
		return fmt.Errorf("dnsla: zone ID is empty")
	}

	if len(records) == 0 {
		log.GetLogger().InfoF("[DNSla] DNS.Import - no records to import")
		return nil
	}

	successCount := 0
	failedCount := 0

	for _, record := range records {
		recordID, err := s.Create(ctx, record)
		if err != nil {
			log.GetLogger().WarnF("[DNSla] DNS.Import - failed to create record %s: %v", record.Name, err)
			failedCount++
			continue
		}
		log.GetLogger().InfoF("[DNSla] DNS.Import - created record %s successfully", recordID)
		successCount++
	}

	log.GetLogger().InfoF("[DNSla] DNS.Import - completed, success: %d, failed: %d", successCount, failedCount)

	if failedCount > 0 {
		return fmt.Errorf("dnsla: failed to import %d records", failedCount)
	}

	return nil
}

// DeleteAll 删除所有记录
func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] DNS.DeleteAll - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if s.ident.ID == "" {
		return fmt.Errorf("dnsla: zone ID is empty")
	}

	// 获取所有记录
	records, err := s.List(ctx, nil)
	if err != nil {
		return fmt.Errorf("dnsla: failed to list DNS records: %w", err)
	}

	if len(records) == 0 {
		log.GetLogger().InfoF("[DNSla] DNS.DeleteAll - no records to delete")
		return nil
	}

	deletedCount := 0
	failedCount := 0

	for _, record := range records {
		err := s.Delete(ctx, record.ID)
		if err != nil {
			log.GetLogger().WarnF("[DNSla] DNS.DeleteAll - failed to delete record %s: %v", record.ID, err)
			failedCount++
			continue
		}
		deletedCount++
	}

	log.GetLogger().InfoF("[DNSla] DNS.DeleteAll - deleted: %d/%d, failed: %d", deletedCount, len(records), failedCount)

	if failedCount > 0 {
		return fmt.Errorf("dnsla: failed to delete %d records", failedCount)
	}

	return nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// convertToSDKRecord 将内部 Record 转换为 SDK DNSRecord
func convertToSDKRecord(r internal.Record) *sdk.DNSRecord {
	createAt := r.CreatedAt
	updateAt := r.UpdatedAt

	cTime := time.UnixMilli(int64(createAt))
	uTime := time.UnixMilli(int64(updateAt))

	return &sdk.DNSRecord{
		ID:         r.Id,
		Name:       r.Host,
		Type:       typeToRecordTypeStr(r.Type),
		Content:    r.Data,
		Proxied:    r.System,
		TTL:        r.Ttl,
		Weight:     r.Weight,
		CreatedOn:  cTime,
		ModifiedOn: uTime,
	}
}

// strToRecordType 将记录类型字符串转换为对应的整数值
func strToRecordType(recordType string) int {
	typeMap := map[string]int{
		"A":     1,
		"NS":    2,
		"CNAME": 5,
		"MX":    15,
		"TXT":   16,
		"AAAA":  28,
		"SRV":   33,
		"CAA":   257,
	}

	if val, exists := typeMap[recordType]; exists {
		return val
	}
	return 0 // 返回 0 表示未找到对应的记录类型
}

// typeToRecordTypeStr 将整数值转换为记录类型字符串
func typeToRecordTypeStr(i int) string {
	typeMap := map[int]string{
		1:   "A",
		2:   "NS",
		5:   "CNAME",
		15:  "MX",
		16:  "TXT",
		28:  "AAAA",
		33:  "SRV",
		257: "CAA",
	}

	if val, exists := typeMap[i]; exists {
		return val
	}
	return "NS" // 默认返回 NS
}
