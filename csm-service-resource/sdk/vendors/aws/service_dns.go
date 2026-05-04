package aws

import (
	"context"
	"csm-common/log"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *route53.Client
}

// List 获取 DNS 记录列表
func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[AWS] DNS.List - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if s.ident.ID == "" {
		return nil, fmt.Errorf("[AWS] DNS.List: zone ID is required")
	}

	hostedZoneID := s.ident.ID
	maxItems := int32(100)
	if opts != nil && opts.PerPage > 0 {
		maxItems = int32(opts.PerPage)
	}

	// 构建查询参数
	input := &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		MaxItems:     aws.Int32(maxItems),
	}

	// 如果有分页参数
	if opts != nil && opts.Page > 1 {
		// Route53 使用 StartRecordName 和 StartRecordType 进行分页
		// 需要在第一次调用后保存状态，这里简化处理
		log.GetLogger().WarnF("[AWS] DNS.List - pagination not fully supported yet")
	}

	// 获取记录列表
	resp, err := s.client.ListResourceRecordSets(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("[AWS] DNS.List failed: %v", err)
	}

	// 转换为 SDK 模型
	result := make([]*sdk.DNSRecord, 0, len(resp.ResourceRecordSets))
	for _, recordSet := range resp.ResourceRecordSets {
		// 跳过 SOA 和 NS 记录（这些是系统记录）
		if recordSet.Type == types.RRTypeSoa || recordSet.Type == types.RRTypeNs {
			continue
		}

		sdkRecord := convertToSDKRecord(recordSet, s.ident.Name)
		if sdkRecord != nil {
			result = append(result, sdkRecord)
		}
	}

	log.GetLogger().InfoF("[AWS] DNS.List success - count: %d", len(result))
	return result, nil
}

// Create 创建单条 DNS 记录
func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[AWS] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)

	if s.ident.ID == "" {
		return "", fmt.Errorf("[AWS] DNS.Create: zone ID is required")
	}

	// 验证记录数据
	if err := validateDNSRecord(record); err != nil {
		return "", fmt.Errorf("[AWS] DNS.Create validation failed: %v", err)
	}

	hostedZoneID := s.ident.ID

	// 构建记录
	recordSet, err := buildResourceRecordSet(record)
	if err != nil {
		return "", err
	}

	// 创建变更请求
	input := &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		ChangeBatch: &types.ChangeBatch{
			Changes: []types.Change{
				{
					Action:            types.ChangeActionCreate,
					ResourceRecordSet: recordSet,
				},
			},
		},
	}

	// 执行创建
	resp, err := s.client.ChangeResourceRecordSets(ctx, input)
	if err != nil {
		return "", fmt.Errorf("[AWS] DNS.Create failed: %v", err)
	}

	// 返回 Change ID 作为记录标识
	recordID := aws.ToString(resp.ChangeInfo.Id)
	log.GetLogger().InfoF("[AWS] DNS.Create success - change_id: %s", recordID)
	return recordID, nil
}

// Record 获取单条记录详情
func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[AWS] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)

	if s.ident.ID == "" {
		return nil, fmt.Errorf("[AWS] DNS.Get: zone ID is required")
	}

	if recordID == "" {
		return nil, fmt.Errorf("[AWS] DNS.Get: record ID cannot be empty")
	}

	// Route53 没有直接通过 ID 获取记录的 API
	// 需要列出所有记录然后过滤
	// recordID 格式通常是：/change/XXXXXXXXX 或者记录名称 + 类型

	// 尝试从 recordID 解析记录名称和类型
	recordName, recordType, err := parseRecordID(recordID)
	if err != nil {
		// 如果解析失败，尝试直接使用 recordID 作为记录名称
		recordName = recordID
		recordType = ""
	}

	hostedZoneID := s.ident.ID

	input := &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		MaxItems:     aws.Int32(300),
	}

	resp, err := s.client.ListResourceRecordSets(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("[AWS] DNS.Get failed: %v", err)
	}

	// 查找匹配的记录
	for _, recordSet := range resp.ResourceRecordSets {
		name := aws.ToString(recordSet.Name)
		rtype := string(recordSet.Type)

		// 匹配记录名称和类型
		if name == recordName || strings.TrimSuffix(name, ".") == strings.TrimSuffix(recordName, ".") {
			if recordType == "" || rtype == recordType {
				return convertToSDKRecord(recordSet, s.ident.Name), nil
			}
		}
	}

	return nil, fmt.Errorf("[AWS] DNS.Get: record not found")
}

// Update 更新单条记录
func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)

	if s.ident.ID == "" {
		return fmt.Errorf("[AWS] DNS.Update: zone ID is required")
	}

	if record.ID == "" {
		return fmt.Errorf("[AWS] DNS.Update: record ID cannot be empty")
	}

	// 验证记录数据
	if err := validateDNSRecord(record); err != nil {
		return fmt.Errorf("[AWS] DNS.Update validation failed: %v", err)
	}

	hostedZoneID := s.ident.ID

	// 构建新记录
	newRecordSet, err := buildResourceRecordSet(record)
	if err != nil {
		return err
	}

	// Route53 更新需要使用 UPSERT 或 DELETE + CREATE
	// 这里使用 UPSERT
	input := &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		ChangeBatch: &types.ChangeBatch{
			Changes: []types.Change{
				{
					Action:            types.ChangeActionUpsert,
					ResourceRecordSet: newRecordSet,
				},
			},
		},
	}

	_, err = s.client.ChangeResourceRecordSets(ctx, input)
	if err != nil {
		return fmt.Errorf("[AWS] DNS.Update failed: %v", err)
	}

	log.GetLogger().InfoF("[AWS] DNS.Update success - record_id: %s", record.ID)
	return nil
}

// Delete 删除单条记录
func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)

	if s.ident.ID == "" {
		return fmt.Errorf("[AWS] DNS.Delete: zone ID is required")
	}

	if recordID == "" {
		return fmt.Errorf("[AWS] DNS.Delete: record ID cannot be empty")
	}

	hostedZoneID := s.ident.ID

	// 需要先获取记录的详细信息才能删除
	recordName, recordType, err := parseRecordID(recordID)
	if err != nil {
		// 尝试直接使用 recordID 作为名称
		recordName = recordID
		recordType = "A" // 默认类型
	}

	// 获取记录详情
	input := &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		MaxItems:     aws.Int32(300),
	}

	resp, err := s.client.ListResourceRecordSets(ctx, input)
	if err != nil {
		return fmt.Errorf("[AWS] DNS.Delete failed to list records: %v", err)
	}

	// 查找要删除的记录
	var targetRecord *types.ResourceRecordSet
	for _, recordSet := range resp.ResourceRecordSets {
		name := aws.ToString(recordSet.Name)
		if name == recordName || strings.TrimSuffix(name, ".") == strings.TrimSuffix(recordName, ".") {
			if recordType == "" || string(recordSet.Type) == recordType {
				targetRecord = &recordSet
				break
			}
		}
	}

	if targetRecord == nil {
		return fmt.Errorf("[AWS] DNS.Delete: record not found")
	}

	// 执行删除
	deleteInput := &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		ChangeBatch: &types.ChangeBatch{
			Changes: []types.Change{
				{
					Action:            types.ChangeActionDelete,
					ResourceRecordSet: targetRecord,
				},
			},
		},
	}

	_, err = s.client.ChangeResourceRecordSets(ctx, deleteInput)
	if err != nil {
		return fmt.Errorf("[AWS] DNS.Delete failed: %v", err)
	}

	log.GetLogger().InfoF("[AWS] DNS.Delete success - record_id: %s", recordID)
	return nil
}

// Import 批量导入 DNS 记录
func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)

	if s.ident.ID == "" {
		return fmt.Errorf("[AWS] DNS.Import: zone ID is required")
	}

	if len(records) == 0 {
		log.GetLogger().InfoF("[AWS] DNS.Import - no records to import")
		return nil
	}

	hostedZoneID := s.ident.ID

	// 如果需要覆盖，先删除所有现有记录
	if overwrite {
		log.GetLogger().InfoF("[AWS] DNS.Import - clearing existing records")

		// 获取所有现有记录
		listInput := &route53.ListResourceRecordSetsInput{
			HostedZoneId: aws.String(hostedZoneID),
			MaxItems:     aws.Int32(300),
		}

		resp, err := s.client.ListResourceRecordSets(ctx, listInput)
		if err != nil {
			return fmt.Errorf("[AWS] DNS.Import failed to list existing records: %v", err)
		}

		// 构建删除请求（排除 SOA 和 NS 记录）
		var changes []types.Change
		for _, recordSet := range resp.ResourceRecordSets {
			if recordSet.Type == types.RRTypeSoa || recordSet.Type == types.RRTypeNs {
				continue
			}

			changes = append(changes, types.Change{
				Action:            types.ChangeActionDelete,
				ResourceRecordSet: &recordSet,
			})
		}

		if len(changes) > 0 {
			// Route53 每次最多 1000 个变更
			batches := splitChanges(changes, 1000)
			for _, batch := range batches {
				deleteInput := &route53.ChangeResourceRecordSetsInput{
					HostedZoneId: aws.String(hostedZoneID),
					ChangeBatch: &types.ChangeBatch{
						Changes: batch,
					},
				}

				_, err := s.client.ChangeResourceRecordSets(ctx, deleteInput)
				if err != nil {
					log.GetLogger().ErrorF("[AWS] DNS.Import failed to delete records: %v", err)
				}
			}

			log.GetLogger().InfoF("[AWS] DNS.Import - deleted %d existing records", len(changes))
		}
	}

	// 批量创建新记录
	successCount := 0
	failedCount := 0

	// 构建创建请求
	var createChanges []types.Change
	for _, record := range records {
		if err := validateDNSRecord(record); err != nil {
			log.GetLogger().ErrorF("[AWS] DNS.Import validation failed for record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		recordSet, err := buildResourceRecordSet(record)
		if err != nil {
			log.GetLogger().ErrorF("[AWS] DNS.Import failed to build record %s: %v", record.Name, err)
			failedCount++
			continue
		}

		createChanges = append(createChanges, types.Change{
			Action:            types.ChangeActionCreate,
			ResourceRecordSet: recordSet,
		})
	}

	// 分批执行创建
	if len(createChanges) > 0 {
		batches := splitChanges(createChanges, 1000)
		for _, batch := range batches {
			createInput := &route53.ChangeResourceRecordSetsInput{
				HostedZoneId: aws.String(hostedZoneID),
				ChangeBatch: &types.ChangeBatch{
					Changes: batch,
				},
			}

			_, err := s.client.ChangeResourceRecordSets(ctx, createInput)
			if err != nil {
				log.GetLogger().ErrorF("[AWS] DNS.Import failed to create records: %v", err)
				failedCount += len(batch)
				continue
			}

			successCount += len(batch)
		}
	}

	log.GetLogger().InfoF("[AWS] DNS.Import - completed, success: %d, failed: %d", successCount, failedCount)

	if failedCount > 0 {
		return fmt.Errorf("[AWS] DNS.Import partially failed: %d succeeded, %d failed", successCount, failedCount)
	}

	return nil
}

// DeleteAll 删除所有记录（可按条件过滤）
func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] DNS.DeleteAll - id: %s", s.ident.ID)

	if s.ident.ID == "" {
		return fmt.Errorf("[AWS] DNS.DeleteAll: zone ID is required")
	}

	hostedZoneID := s.ident.ID

	// 获取所有记录
	input := &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
		MaxItems:     aws.Int32(300),
	}

	resp, err := s.client.ListResourceRecordSets(ctx, input)
	if err != nil {
		return fmt.Errorf("[AWS] DNS.DeleteAll failed to list records: %v", err)
	}

	// 构建删除请求（排除 SOA 和 NS 记录）
	var changes []types.Change
	for _, recordSet := range resp.ResourceRecordSets {
		if recordSet.Type == types.RRTypeSoa || recordSet.Type == types.RRTypeNs {
			continue
		}

		changes = append(changes, types.Change{
			Action:            types.ChangeActionDelete,
			ResourceRecordSet: &recordSet,
		})
	}

	if len(changes) == 0 {
		log.GetLogger().InfoF("[AWS] DNS.DeleteAll - no records to delete")
		return nil
	}

	// 分批执行删除
	batches := splitChanges(changes, 1000)
	deletedCount := 0

	for _, batch := range batches {
		deleteInput := &route53.ChangeResourceRecordSetsInput{
			HostedZoneId: aws.String(hostedZoneID),
			ChangeBatch: &types.ChangeBatch{
				Changes: batch,
			},
		}

		_, err := s.client.ChangeResourceRecordSets(ctx, deleteInput)
		if err != nil {
			return fmt.Errorf("[AWS] DNS.DeleteAll failed: %v", err)
		}

		deletedCount += len(batch)
	}

	log.GetLogger().InfoF("[AWS] DNS.DeleteAll success - count: %d", deletedCount)
	return nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// convertToSDKRecord 将 Route53 DNS 记录转换为 SDK 模型
func convertToSDKRecord(recordSet types.ResourceRecordSet, zoneName string) *sdk.DNSRecord {
	if recordSet.Name == nil || recordSet.Type == "" {
		return nil
	}

	name := aws.ToString(recordSet.Name)
	// 移除末尾的点
	name = strings.TrimSuffix(name, ".")

	// 提取 Content
	var content string
	if len(recordSet.ResourceRecords) > 0 {
		content = aws.ToString(recordSet.ResourceRecords[0].Value)
	}

	// 处理特殊记录类型的内容
	switch recordSet.Type {
	case types.RRTypeCname:
		// CNAME 记录的值可能需要添加点
		if len(content) > 0 && !strings.HasSuffix(content, ".") {
			// 保持原样
		}
	case types.RRTypeMx:
		// MX 记录格式：优先级 值
		if recordSet.AliasTarget != nil {
			content = aws.ToString(recordSet.AliasTarget.DNSName)
		}
	}

	// 计算 TTL
	ttl := int(0)
	if recordSet.TTL != nil {
		ttl = int(*recordSet.TTL)
	}

	// 生成记录 ID（使用名称 + 类型作为唯一标识）
	recordID := fmt.Sprintf("%s|%s", name, string(recordSet.Type))

	return &sdk.DNSRecord{
		ID:        recordID,
		Name:      name,
		Type:      string(recordSet.Type),
		Content:   content,
		TTL:       ttl,
		CreatedOn: time.Now(), // Route53 不提供创建时间
	}
}

// buildResourceRecordSet 构建 Route53 ResourceRecordSet
func buildResourceRecordSet(record *sdk.DNSRecord) (*types.ResourceRecordSet, error) {
	recordType := strings.ToUpper(record.Type)

	// 构建记录名称（确保以点结尾的 FQDN）
	recordName := record.Name
	if !strings.HasSuffix(recordName, ".") {
		recordName = recordName + "."
	}

	recordSet := &types.ResourceRecordSet{
		Name: aws.String(recordName),
		Type: types.RRType(recordType),
	}

	// 设置 TTL（所有记录类型都可以有 TTL）
	if record.TTL > 0 {
		recordSet.TTL = aws.Int64(int64(record.TTL))
	}

	// 根据记录类型设置内容
	switch recordType {
	case "A", "AAAA":
		// 检查是否是别名记录（AWS 特有）
		if record.Proxied {
			// 这可能是指向 CloudFront 或其他 AWS 资源的别名
			recordSet.AliasTarget = &types.AliasTarget{
				DNSName:              aws.String(record.Content),
				HostedZoneId:         aws.String("Z2FDTNDATAQYW2"), // CloudFront 的 Hosted Zone ID
				EvaluateTargetHealth: false,
			}
			recordSet.TTL = nil // 别名记录不需要 TTL
		} else {
			recordSet.ResourceRecords = []types.ResourceRecord{
				{Value: aws.String(record.Content)},
			}
		}

	case "CNAME", "TXT", "NS", "PTR":
		recordSet.ResourceRecords = []types.ResourceRecord{
			{Value: aws.String(record.Content)},
		}

	case "MX":
		// MX 记录需要包含优先级
		if record.Priority > 0 {
			recordSet.ResourceRecords = []types.ResourceRecord{
				{Value: aws.String(fmt.Sprintf("%d %s", record.Priority, record.Content))},
			}
		} else {
			recordSet.ResourceRecords = []types.ResourceRecord{
				{Value: aws.String(record.Content)},
			}
		}

	case "SRV":
		// SRV 记录格式：优先级 权重 端口 目标
		recordSet.ResourceRecords = []types.ResourceRecord{
			{Value: aws.String(fmt.Sprintf("%d %d %d %s", record.Priority, record.Weight, record.Port, record.Content))},
		}

	case "CAA":
		// CAA 记录格式：标志 标签 值
		recordSet.ResourceRecords = []types.ResourceRecord{
			{Value: aws.String(record.Content)},
		}

	default:
		recordSet.ResourceRecords = []types.ResourceRecord{
			{Value: aws.String(record.Content)},
		}
	}

	return recordSet, nil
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

// parseRecordID 解析记录 ID，返回记录名称和类型
func parseRecordID(recordID string) (string, string, error) {
	if recordID == "" {
		return "", "", fmt.Errorf("record ID is empty")
	}

	// 处理 Route53 Change ID 格式：/change/XXXXXXXXX
	if strings.HasPrefix(recordID, "/change/") {
		return "", "", fmt.Errorf("cannot parse change ID")
	}

	// 处理记录 ID 格式：name|type
	parts := strings.Split(recordID, "|")
	if len(parts) == 2 {
		return parts[0], parts[1], nil
	}

	// 只返回名称，类型为空
	return recordID, "", nil
}

// splitChanges 将变更列表分割成指定大小的批次
func splitChanges(changes []types.Change, batchSize int) [][]types.Change {
	var batches [][]types.Change

	for i := 0; i < len(changes); i += batchSize {
		end := i + batchSize
		if end > len(changes) {
			end = len(changes)
		}
		batches = append(batches, changes[i:end])
	}

	return batches
}
