package aliyun

import (
	"context"
	"csm-common/log"
	"fmt"
	"strings"
	"time"

	alidns20150109 "github.com/alibabacloud-go/alidns-20150109/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *alidns20150109.Client
}

func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Aliyun] DNS.List - id: %s, name: %s", s.ident.ID, s.ident.Name)
	name := s.ident.Name
	client := s.client
	describeDomainRecordsRequest := &alidns20150109.DescribeDomainRecordsRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
		PageNumber: tea.Int64(1),
		PageSize:   tea.Int64(100),
	}
	runtime := &util.RuntimeOptions{}
	var records = make([]*sdk.DNSRecord, 0)
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.DescribeDomainRecordsWithOptions(describeDomainRecordsRequest, runtime)
		if _err != nil {
			return _err
		}
		body := resp.Body
		rs := body.DomainRecords.Record
		for _, r := range rs {
			records = append(records, &sdk.DNSRecord{
				ID:         tea.StringValue(r.RecordId),
				Name:       *r.RR + "." + name,
				Type:       tea.StringValue(r.Type),
				Content:    tea.StringValue(r.Value),
				TTL:        int(*r.TTL),
				CreatedOn:  time.UnixMilli(tea.Int64Value(r.CreateTimestamp)),
				ModifiedOn: time.UnixMilli(tea.Int64Value(r.UpdateTimestamp)),
			})
		}
		return nil
	}()
	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] DNS.List failed: %s", tryErr)
	}
	return records, nil
}

func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Aliyun] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)
	zoneName := s.ident.Name
	client := s.client
	addDomainRecordRequest := &alidns20150109.AddDomainRecordRequest{
		DomainName: tea.String(zoneName),
		Lang:       tea.String("zh"),
		RR:         tea.String(normalizeSubDomain(zoneName, record.Name)),
		Type:       tea.String(record.Type),
		Value:      tea.String(record.Content),
	}
	if record.TTL != 0 {
		addDomainRecordRequest.TTL = tea.Int64(int64(record.TTL))
	}
	runtime := &util.RuntimeOptions{}
	var id string
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		resp, _err := client.AddDomainRecordWithOptions(addDomainRecordRequest, runtime)
		if _err != nil {
			return _err
		}
		id = tea.StringValue(resp.Body.RecordId)
		return nil
	}()
	if tryErr != nil {
		return "", fmt.Errorf("[Aliyun] DNS.Create failed: %s", tryErr)
	}
	log.GetLogger().InfoF("[Aliyun] DNS.Create success - record_id: %s", id)
	return id, nil
}

func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Aliyun] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)

	name := s.ident.Name
	client := s.client

	if recordID == "" {
		return nil, fmt.Errorf("aliyun: record ID cannot be empty")
	}

	// 获取单条记录详情
	describeDomainRecordInfoRequest := &alidns20150109.DescribeDomainRecordInfoRequest{
		RecordId: tea.String(recordID),
		Lang:     tea.String("zh"),
	}

	runtime := &util.RuntimeOptions{}
	var record *sdk.DNSRecord

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeDomainRecordInfoWithOptions(describeDomainRecordInfoRequest, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		// 构建完整的记录名称
		recordName := ""
		if body.RR != nil {
			recordName = *body.RR + "." + name
		}

		record = &sdk.DNSRecord{
			ID:         tea.StringValue(body.RecordId),
			Name:       recordName,
			Type:       tea.StringValue(body.Type),
			Content:    tea.StringValue(body.Value),
			TTL:        int(tea.Int64Value(body.TTL)),
			Priority:   int(tea.Int64Value(body.Priority)),
			CreatedOn:  time.Now(), // 阿里云单条记录查询没有时间戳，使用当前时间
			ModifiedOn: time.Now(),
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] DNS.Get failed: %v", tryErr)
	}

	return record, nil
}

func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)

	zoneName := s.ident.Name
	client := s.client

	if record.ID == "" {
		return fmt.Errorf("aliyun: record ID cannot be empty")
	}

	// 更新记录
	updateDomainRecordRequest := &alidns20150109.UpdateDomainRecordRequest{
		RecordId: tea.String(record.ID),
		Lang:     tea.String("zh"),
		RR:       tea.String(normalizeSubDomain(zoneName, record.Name)),
		Type:     tea.String(record.Type),
		Value:    tea.String(record.Content),
	}

	if record.TTL != 0 {
		updateDomainRecordRequest.TTL = tea.Int64(int64(record.TTL))
	}

	if record.Priority != 0 {
		updateDomainRecordRequest.Priority = tea.Int64(int64(record.Priority))
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.UpdateDomainRecordWithOptions(updateDomainRecordRequest, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] DNS.Update failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] DNS.Update success - record_id: %s", record.ID)
	return nil
}

func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)

	client := s.client

	if recordID == "" {
		return fmt.Errorf("aliyun: record ID cannot be empty")
	}

	// 删除记录
	deleteDomainRecordRequest := &alidns20150109.DeleteDomainRecordRequest{
		RecordId: tea.String(recordID),
		Lang:     tea.String("zh"),
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.DeleteDomainRecordWithOptions(deleteDomainRecordRequest, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] DNS.Delete failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] DNS.Delete success - record_id: %s", recordID)
	return nil
}

func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)

	name := s.ident.Name
	client := s.client

	if len(records) == 0 {
		log.GetLogger().InfoF("[Aliyun] DNS.Import - no records to import")
		return nil
	}

	// 如果需要覆盖，先删除所有现有记录
	if overwrite {
		log.GetLogger().InfoF("[Aliyun] DNS.Import - clearing existing records")

		// 获取所有现有记录
		describeDomainRecordsRequest := &alidns20150109.DescribeDomainRecordsRequest{
			DomainName: tea.String(name),
			Lang:       tea.String("zh"),
			PageNumber: tea.Int64(1),
			PageSize:   tea.Int64(500), // 最大页数
		}

		runtime := &util.RuntimeOptions{}

		tryErr := func() (_e error) {
			defer func() {
				if r := tea.Recover(recover()); r != nil {
					_e = r
				}
			}()

			resp, _err := client.DescribeDomainRecordsWithOptions(describeDomainRecordsRequest, runtime)
			if _err != nil {
				return _err
			}

			body := resp.Body
			if body == nil {
				return fmt.Errorf("aliyun: empty response body")
			}

			rs := body.DomainRecords.Record
			for _, r := range rs {
				recordID := tea.StringValue(r.RecordId)
				deleteReq := &alidns20150109.DeleteDomainRecordRequest{
					RecordId: tea.String(recordID),
					Lang:     tea.String("zh"),
				}
				_, _err = client.DeleteDomainRecordWithOptions(deleteReq, runtime)
				if _err != nil {
					log.GetLogger().ErrorF("[Aliyun] DNS.Import - failed to delete record %s: %v", recordID, _err)
					continue
				}
				log.GetLogger().InfoF("[Aliyun] DNS.Import - deleted record %s", recordID)
			}

			return nil
		}()

		if tryErr != nil {
			return fmt.Errorf("[Aliyun] DNS.Import failed to clear records: %v", tryErr)
		}
	}

	// 批量创建新记录
	successCount := 0
	failedCount := 0

	for _, record := range records {
		if err := s.validateRecord(record); err != nil {
			log.GetLogger().ErrorF("[Aliyun] DNS.Import - validation failed for record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		recordID, err := s.Create(context.Background(), record)
		if err != nil {
			log.GetLogger().ErrorF("[Aliyun] DNS.Import - failed to create record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		successCount++
		log.GetLogger().InfoF("[Aliyun] DNS.Import - success, record_id: %s, name: %s, type: %s",
			recordID, record.Name, record.Type)
	}

	log.GetLogger().InfoF("[Aliyun] DNS.Import - completed, success: %d, failed: %d", successCount, failedCount)

	if failedCount > 0 {
		return fmt.Errorf("[Aliyun] DNS.Import partially failed: %d succeeded, %d failed", successCount, failedCount)
	}

	return nil
}

// validateRecord 验证 DNS 记录数据
func (s *dnsService) validateRecord(record *sdk.DNSRecord) error {
	if record == nil {
		return fmt.Errorf("record cannot be nil")
	}

	if record.Name == "" {
		return fmt.Errorf("record name is required")
	}

	if record.Type == "" {
		return fmt.Errorf("record type is required")
	}

	if record.Content == "" {
		return fmt.Errorf("record content is required")
	}

	// 验证记录类型
	validTypes := map[string]bool{
		"A": true, "AAAA": true, "CNAME": true, "MX": true,
		"TXT": true, "NS": true, "SRV": true, "PTR": true, "CAA": true,
	}
	if !validTypes[record.Type] {
		return fmt.Errorf("invalid record type: %s", record.Type)
	}

	// 验证 TTL 范围
	if record.TTL < 1 || record.TTL > 86400 {
		return fmt.Errorf("TTL must be between 1 and 86400, got: %d", record.TTL)
	}

	return nil
}

func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] DNS.DeleteAll - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name
	client := s.client

	// 获取所有记录
	describeDomainRecordsRequest := &alidns20150109.DescribeDomainRecordsRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
		PageNumber: tea.Int64(1),
		PageSize:   tea.Int64(500), // 最大页数
	}

	runtime := &util.RuntimeOptions{}

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeDomainRecordsWithOptions(describeDomainRecordsRequest, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		rs := body.DomainRecords.Record
		deletedCount := 0

		for _, r := range rs {
			recordID := tea.StringValue(r.RecordId)
			deleteReq := &alidns20150109.DeleteDomainRecordRequest{
				RecordId: tea.String(recordID),
				Lang:     tea.String("zh"),
			}

			_, _err = client.DeleteDomainRecordWithOptions(deleteReq, runtime)
			if _err != nil {
				return fmt.Errorf("failed to delete record %s: %v", recordID, _err)
			}

			deletedCount++
			log.GetLogger().InfoF("[Aliyun] DNS.DeleteAll - deleted record %s", recordID)
		}

		log.GetLogger().InfoF("[Aliyun] DNS.DeleteAll success - count: %d", deletedCount)
		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] DNS.DeleteAll failed: %v", tryErr)
	}

	return nil
}

// 根据传入的 record name 与 zone name 进行对比，如 record name 为 abcd.example，则提取 abcd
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
