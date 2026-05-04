package cloudflare

import (
	"context"
	"csm-common/log"
	"fmt"
	"strings"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *cloudflare.Client
}

// List 获取 DNS 记录列表
func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Cloudflare] DNS.List - id: %s", s.ident.ID)

	zoneID := s.ident.ID
	client := s.client

	// 构建查询参数
	params := dns.RecordListParams{
		ZoneID:    cloudflare.String(zoneID),
		Order:     cloudflare.F(dns.RecordListParamsOrderName),
		Direction: cloudflare.F(dns.SortDirectionAsc),
		PerPage:   cloudflare.Float(100),
	}

	// 应用可选过滤条件
	if opts != nil {
		if opts.Type != "" {
			params.Type = cloudflare.F(dns.RecordListParamsType(opts.Type))
		}
		if opts.PerPage > 0 {
			params.PerPage = cloudflare.Float(float64(opts.PerPage))
		}
		if opts.Page > 0 {
			params.Page = cloudflare.Float(float64(opts.Page))
		}
	}

	// 获取记录列表
	page, err := client.DNS.Records.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] DNS.List failed: %v", err)
	}

	// 转换为 SDK 模型
	result := make([]*sdk.DNSRecord, 0, len(page.Result))
	for _, record := range page.Result {
		sdkRecord := convertToSDKRecord(record)
		result = append(result, sdkRecord)
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.List success - count: %d", len(result))
	return result, nil
}

// Create 创建单条 DNS 记录
func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[Cloudflare] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)

	zoneID := s.ident.ID
	client := s.client

	// 验证记录数据
	if err := validateDNSRecord(record); err != nil {
		return "", fmt.Errorf("[Cloudflare] DNS.Create validation failed: %v", err)
	}

	// 根据记录类型创建不同的记录
	recordID, err := createDNSRecord(ctx, client, zoneID, record)
	if err != nil {
		return "", err
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.Create success - record_id: %s", recordID)
	return recordID, nil
}

// Get 获取单条记录详情
func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[Cloudflare] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)

	zoneID := s.ident.ID
	client := s.client

	// 获取记录详情
	recordResult, err := client.DNS.Records.Get(ctx, recordID, dns.RecordGetParams{ZoneID: cloudflare.String(zoneID)})
	if err != nil {
		return nil, fmt.Errorf("[Cloudflare] DNS.Get failed: %v", err)
	}

	sdkRecord := convertToSDKRecord(*recordResult)
	return sdkRecord, nil
}

// Update 更新单条记录
func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)

	zoneID := s.ident.ID
	client := s.client

	// 验证记录数据
	if err := validateDNSRecord(record); err != nil {
		return fmt.Errorf("[Cloudflare] DNS.Update validation failed: %v", err)
	}

	// 根据记录类型更新记录
	err := updateDNSRecord(ctx, client, zoneID, record)
	if err != nil {
		return err
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.Update success - record_id: %s", record.ID)
	return nil
}

// Delete 删除单条记录
func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)

	zoneID := s.ident.ID
	client := s.client

	// 删除记录
	_, err := client.DNS.Records.Delete(ctx, recordID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
	if err != nil {
		return fmt.Errorf("[Cloudflare] DNS.Delete failed: %v", err)
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.Delete success - record_id: %s", recordID)
	return nil
}

// Import 批量导入 DNS 记录
func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)

	zoneID := s.ident.ID
	client := s.client

	// 如果需要覆盖，先删除所有现有记录
	if overwrite {
		log.GetLogger().InfoF("[Cloudflare] DNS.Import - clearing existing records")
		existingRecords, err := client.DNS.Records.List(ctx, dns.RecordListParams{
			ZoneID:  cloudflare.String(zoneID),
			PerPage: cloudflare.Float(200),
		})
		if err != nil {
			return fmt.Errorf("[Cloudflare] DNS.Import failed to list existing records: %v", err)
		}

		// 删除所有现有记录
		for _, record := range existingRecords.Result {
			_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
			if err != nil {
				return fmt.Errorf("[Cloudflare] DNS.Import failed to delete record %s: %v", record.ID, err)
			}
			log.GetLogger().InfoF("[Cloudflare] DNS.Import - deleted record %s, name: %s, type: %s",
				record.ID, record.Name, record.Type)
		}
	}

	// 批量创建新记录
	successCount := 0
	failedCount := 0

	for _, record := range records {
		if err := validateDNSRecord(record); err != nil {
			log.GetLogger().ErrorF("[Cloudflare] DNS.Import - validation failed for record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		_, err := createDNSRecord(ctx, client, zoneID, record)
		if err != nil {
			log.GetLogger().ErrorF("[Cloudflare] DNS.Import - failed to create record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		successCount++
		log.GetLogger().InfoF("[Cloudflare] DNS.Import - created record, name: %s, type: %s", record.Name, record.Type)
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.Import - completed, success: %d, failed: %d", successCount, failedCount)

	if failedCount > 0 {
		return fmt.Errorf("DNS.Import partially failed: %d succeeded, %d failed", successCount, failedCount)
	}

	return nil
}

// DeleteAll 删除所有记录（可按条件过滤）
func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] DNS.DeleteAll - id: %s", s.ident.ID)

	zoneID := s.ident.ID
	client := s.client

	// 获取所有记录
	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID:  cloudflare.String(zoneID),
		PerPage: cloudflare.Float(200),
	})
	if err != nil {
		return fmt.Errorf("[Cloudflare] DNS.DeleteAll failed to list records: %v", err)
	}

	// 删除所有记录
	deletedCount := 0
	for _, record := range records.Result {
		_, err := client.DNS.Records.Delete(ctx, record.ID, dns.RecordDeleteParams{ZoneID: cloudflare.String(zoneID)})
		if err != nil {
			return fmt.Errorf("[Cloudflare] DNS.DeleteAll failed to delete record %s: %v", record.ID, err)
		}
		deletedCount++
	}

	log.GetLogger().InfoF("[Cloudflare] DNS.DeleteAll success - count: %d", deletedCount)
	return nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// convertToSDKRecord 将 Cloudflare DNS 记录转换为 SDK 模型
func convertToSDKRecord(record dns.RecordResponse) *sdk.DNSRecord {
	// RecordResponse 是一个联合体类型，需要访问其具体字段
	// 所有响应类型都有这些公共字段
	return &sdk.DNSRecord{
		ID:         record.ID,
		Name:       record.Name,
		Type:       string(record.Type),
		Content:    record.Content,
		Proxiable:  record.Proxiable,
		Proxied:    record.Proxied,
		TTL:        int(record.TTL),
		Priority:   int(record.Priority),
		CreatedOn:  record.CreatedOn,
		ModifiedOn: record.ModifiedOn,
	}
}

// validateDNSRecord 验证 DNS 记录数据
func validateDNSRecord(record *sdk.DNSRecord) error {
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
	if !validTypes[strings.ToUpper(record.Type)] {
		return fmt.Errorf("invalid record type: %s", record.Type)
	}

	// 验证 TTL 范围
	if record.TTL < 1 || record.TTL > 86400 {
		return fmt.Errorf("TTL must be between 1 and 86400, got: %d", record.TTL)
	}

	return nil
}

// createDNSRecord 根据记录类型创建 DNS 记录
func createDNSRecord(ctx context.Context, client *cloudflare.Client, zoneID string, record *sdk.DNSRecord) (string, error) {
	recordType := strings.ToUpper(record.Type)
	comment := ""
	if record.Comment != nil {
		comment = *record.Comment
	}

	switch recordType {
	case "A":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.ARecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.ARecordTypeA),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create A record: %v", err)
		}
		return response.ID, nil

	case "AAAA":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.AAAARecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.AAAARecordTypeAAAA),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create AAAA record: %v", err)
		}
		return response.ID, nil

	case "CNAME":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.CNAMERecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.CNAMERecordTypeCNAME),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create CNAME record: %v", err)
		}
		return response.ID, nil

	case "MX":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.MXRecordParam{
				Name:     cloudflare.String(record.Name),
				TTL:      cloudflare.F(dns.TTL(record.TTL)),
				Type:     cloudflare.F(dns.MXRecordTypeMX),
				Content:  cloudflare.String(record.Content),
				Comment:  cloudflare.String(comment),
				Priority: cloudflare.F(float64(record.Priority)),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create MX record: %v", err)
		}
		return response.ID, nil

	case "TXT":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.TXTRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.TXTRecordTypeTXT),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create TXT record: %v", err)
		}
		return response.ID, nil

	case "NS":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.NSRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.NSRecordTypeNS),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create NS record: %v", err)
		}
		return response.ID, nil

	case "SRV":
		// SRV 记录需要特殊处理，暂时返回错误
		return "", fmt.Errorf("SRV record creation is not yet supported")

	case "PTR":
		response, err := client.DNS.Records.New(ctx, dns.RecordNewParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.PTRRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.PTRRecordTypePTR),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		if err != nil {
			return "", fmt.Errorf("failed to create PTR record: %v", err)
		}
		return response.ID, nil

	case "CAA":
		// CAA 记录需要特殊处理，暂时返回错误
		return "", fmt.Errorf("CAA record creation is not yet supported")

	default:
		return "", fmt.Errorf("unsupported record type: %s", recordType)
	}
}

// updateDNSRecord 根据记录类型更新 DNS 记录
func updateDNSRecord(ctx context.Context, client *cloudflare.Client, zoneID string, record *sdk.DNSRecord) error {
	recordType := strings.ToUpper(record.Type)
	comment := ""
	if record.Comment != nil {
		comment = *record.Comment
	}

	switch recordType {
	case "A":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.ARecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.ARecordTypeA),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		return err

	case "AAAA":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.AAAARecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.AAAARecordTypeAAAA),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		return err

	case "CNAME":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.CNAMERecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.CNAMERecordTypeCNAME),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
				Proxied: cloudflare.Bool(record.Proxied),
			},
		})
		return err

	case "MX":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.MXRecordParam{
				Name:     cloudflare.String(record.Name),
				TTL:      cloudflare.F(dns.TTL(record.TTL)),
				Type:     cloudflare.F(dns.MXRecordTypeMX),
				Content:  cloudflare.String(record.Content),
				Comment:  cloudflare.String(comment),
				Priority: cloudflare.F(float64(record.Priority)),
			},
		})
		return err

	case "TXT":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.TXTRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.TXTRecordTypeTXT),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		return err

	case "NS":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.NSRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.NSRecordTypeNS),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		return err

	case "SRV":
		// SRV 记录更新暂不支持
		return fmt.Errorf("SRV record update is not yet supported")

	case "PTR":
		_, err := client.DNS.Records.Update(ctx, record.ID, dns.RecordUpdateParams{
			ZoneID: cloudflare.String(zoneID),
			Body: dns.PTRRecordParam{
				Name:    cloudflare.String(record.Name),
				TTL:     cloudflare.F(dns.TTL(record.TTL)),
				Type:    cloudflare.F(dns.PTRRecordTypePTR),
				Content: cloudflare.String(record.Content),
				Comment: cloudflare.String(comment),
			},
		})
		return err

	case "CAA":
		// CAA 记录更新暂不支持
		return fmt.Errorf("CAA record update is not yet supported")

	default:
		return fmt.Errorf("unsupported record type: %s", recordType)
	}
}
