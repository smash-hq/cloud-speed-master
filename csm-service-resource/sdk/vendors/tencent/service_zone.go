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
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *dnspod.Client
}

// Get 获取 Zone 详细信息
func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Tencent] Zone.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if err := s.validateIdent(); err != nil {
		return nil, err
	}

	var zoneInfo *sdk.ZoneInfo
	var err error

	if s.ident.ID != "" {
		zoneInfo, err = s.getZoneByID(ctx)
	} else {
		zoneInfo, err = s.getZoneByName(ctx)
	}

	if err != nil {
		return nil, err
	}

	log.GetLogger().InfoF("[Tencent] Zone.Get success - id: %s, name: %s", zoneInfo.ID, zoneInfo.Name)
	return zoneInfo, nil
}

// Create 创建 Zone
func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Tencent] Zone.Create - id: %s, name: %s", s.ident.ID, s.ident.Name)

	domain := s.ident.Name
	if domain == "" {
		return nil, fmt.Errorf("tencent: domain name is empty")
	}

	domain = utils.GetSecondLevelDomain(domain)
	if domain == "" {
		return nil, fmt.Errorf("tencent: invalid domain name")
	}

	existingZone, err := s.getZoneByName(ctx)
	if err == nil && existingZone != nil {
		log.GetLogger().InfoF("[Tencent] Zone.Create - already exists: %s", domain)
		return existingZone, nil
	}

	req := dnspod.NewCreateDomainRequest()
	req.Domain = common.StringPtr(domain)

	resp, err := s.client.CreateDomain(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to create zone: %w", err)
	}

	s.ident.ID = strconv.FormatUint(*resp.Response.DomainInfo.Id, 10)

	zoneInfo, err := s.getZoneByID(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get created zone: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] Zone.Create success - id: %s, name: %s", zoneInfo.ID, zoneInfo.Name)
	return zoneInfo, nil
}

// Delete 删除 Zone
func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] Zone.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if s.ident.ID == "" {
		return fmt.Errorf("tencent: zone ID is empty")
	}

	domainID, err := strconv.ParseUint(s.ident.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("tencent: failed to parse domain ID: %w", err)
	}

	req := dnspod.NewDeleteDomainRequest()
	req.DomainId = common.Uint64Ptr(domainID)

	_, err = s.client.DeleteDomain(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to delete zone: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] Zone.Delete success - id: %s", s.ident.ID)
	return nil
}

// GetNS 获取 Nameserver 信息
func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[Tencent] Zone.GetNS - id: %s, name: %s", s.ident.ID, s.ident.Name)

	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get zone: %w", err)
	}

	nsRecords, err := s.getNSRecords(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get NS records: %w", err)
	}

	nsStatus := &sdk.ZoneNSStatus{
		ZoneID:              zoneInfo.ID,
		ZoneName:            zoneInfo.Name,
		NameServers:         nsRecords,
		OriginalNameServers: nsRecords,
		Status:              zoneInfo.Status,
	}

	log.GetLogger().InfoF("[Tencent] Zone.GetNS success - nameservers: %v", nsRecords)
	return nsStatus, nil
}

// Enable 启用 Zone
func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] Zone.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setZoneStatus(ctx, "enable")
}

// Disable 停用 Zone
func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] Zone.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setZoneStatus(ctx, "disable")
}

// Update 更新 Zone 配置
func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Tencent] Zone.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("tencent: cannot update zone")
}

// ============================================================================
// 辅助函数 - 验证
// ============================================================================

func (s *zoneService) validateIdent() error {
	if s.ident.ID == "" && s.ident.Name == "" {
		return fmt.Errorf("tencent: zone ID and domain name are required")
	}
	return nil
}

// ============================================================================
// 辅助函数 - Zone 获取
// ============================================================================

func (s *zoneService) getZoneByID(ctx context.Context) (*sdk.ZoneInfo, error) {
	domainID, err := strconv.ParseUint(s.ident.ID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to parse domain ID: %w", err)
	}

	req := buildDescribeDomainRequest(domainID, "")
	resp, err := s.client.DescribeDomain(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get zone by ID: %w", err)
	}

	return convertDomainToZoneInfo(resp.Response), nil
}

func (s *zoneService) getZoneByName(ctx context.Context) (*sdk.ZoneInfo, error) {
	domain := utils.GetSecondLevelDomain(s.ident.Name)
	if domain == "" {
		return nil, fmt.Errorf("tencent: invalid domain name")
	}

	req := buildDescribeDomainListRequest(domain)
	resp, err := s.client.DescribeDomainList(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to list zones: %w", err)
	}

	if len(resp.Response.DomainList) == 0 {
		return nil, fmt.Errorf("tencent: zone %s not found", domain)
	}

	zoneInfo := convertDomainListItemToZoneInfo(resp.Response.DomainList[0])
	s.ident.ID = zoneInfo.ID

	return zoneInfo, nil
}

// ============================================================================
// 辅助函数 - NS 记录获取
// ============================================================================

func (s *zoneService) getNSRecords(ctx context.Context) ([]string, error) {
	if s.ident.ID == "" {
		return []string{}, nil
	}

	domainID, err := strconv.ParseUint(s.ident.ID, 10, 64)
	if err != nil {
		return nil, err
	}

	req := buildRecordListRequest(domainID)
	resp, err := s.client.DescribeRecordList(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to list NS records: %w", err)
	}

	nameServers := extractNSRecords(resp.Response.RecordList)
	return nameServers, nil
}

// extractNSRecords 提取 NS 记录
func extractNSRecords(records []*dnspod.RecordListItem) []string {
	var nameServers []string
	for _, record := range records {
		if record != nil && record.Type != nil && *record.Type == "NS" && record.Value != nil {
			nameServers = append(nameServers, *record.Value)
		}
	}
	return nameServers
}

// ============================================================================
// 辅助函数 - Zone 状态设置
// ============================================================================

func (s *zoneService) setZoneStatus(ctx context.Context, action string) error {
	if s.ident.ID == "" {
		return fmt.Errorf("tencent: zone ID is empty")
	}

	domainID, err := strconv.ParseUint(s.ident.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("tencent: failed to parse domain ID: %w", err)
	}

	req := dnspod.NewModifyDomainStatusRequest()
	req.DomainId = common.Uint64Ptr(domainID)

	status := "enable"
	if action == "disable" {
		status = "disable"
	}
	req.Status = common.StringPtr(status)

	_, err = s.client.ModifyDomainStatus(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to %s zone: %w", action, err)
	}

	log.GetLogger().InfoF("[Tencent] Zone.%s: success", strings.Title(action))
	return nil
}

// ============================================================================
// 辅助函数 - 请求构建
// ============================================================================

func buildDescribeDomainRequest(domainID uint64, domain string) *dnspod.DescribeDomainRequest {
	req := dnspod.NewDescribeDomainRequest()
	req.DomainId = common.Uint64Ptr(domainID)
	if domain != "" {
		req.Domain = common.StringPtr(domain)
	}
	return req
}

func buildDescribeDomainListRequest(domain string) *dnspod.DescribeDomainListRequest {
	req := dnspod.NewDescribeDomainListRequest()
	req.Keyword = common.StringPtr(domain)
	req.Offset = common.Int64Ptr(0)
	req.Limit = common.Int64Ptr(1)
	return req
}

func buildRecordListRequest(domainID uint64) *dnspod.DescribeRecordListRequest {
	req := dnspod.NewDescribeRecordListRequest()
	req.DomainId = common.Uint64Ptr(domainID)
	req.Offset = common.Uint64Ptr(0)
	req.Limit = common.Uint64Ptr(200)
	return req
}

// ============================================================================
// 辅助函数 - 数据转换
// ============================================================================

func convertDomainToZoneInfo(resp *dnspod.DescribeDomainResponseParams) *sdk.ZoneInfo {
	if resp == nil || resp.DomainInfo == nil {
		return nil
	}

	domain := resp.DomainInfo
	zoneID := strconv.FormatUint(*domain.DomainId, 10)
	status := convertZoneStatus(domain.Status)

	var createdTime time.Time
	if domain.CreatedOn != nil {
		createdTime = utils.ParseTime(domain.CreatedOn, time.Time{})
	}

	return &sdk.ZoneInfo{
		ID:      zoneID,
		Name:    *domain.Domain,
		Status:  status,
		Created: createdTime,
	}
}

func convertDomainListItemToZoneInfo(domain *dnspod.DomainListItem) *sdk.ZoneInfo {
	if domain == nil {
		return nil
	}

	zoneID := strconv.FormatUint(*domain.DomainId, 10)
	status := convertZoneStatus(domain.Status)

	var createdTime time.Time
	if domain.CreatedOn != nil {
		createdTime = utils.ParseTime(domain.CreatedOn, time.Time{})
	}

	return &sdk.ZoneInfo{
		ID:      zoneID,
		Name:    *domain.Name,
		Status:  status,
		Created: createdTime,
	}
}

func convertZoneStatus(status *string) string {
	if status == nil {
		return "unknown"
	}

	switch *status {
	case "ENABLE":
		return "active"
	case "PAUSE", "DISABLE":
		return "disabled"
	default:
		return "unknown"
	}
}
