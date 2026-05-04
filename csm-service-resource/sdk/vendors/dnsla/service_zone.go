package dnsla

import (
	"context"
	"csm-common/log"
	"fmt"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/dnsla/internal"
)

// ============================================================================
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *internal.Client
}

// Get 获取 Zone 详细信息
func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[DNSla] Zone.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)

	// 构建查询 URI
	uri := s.buildDomainURI()
	if uri == "" {
		return nil, fmt.Errorf("dnsla: zone ID and name are both empty")
	}

	// 获取域名信息
	domainInfo, err := s.getDomainInfo(ctx, uri)
	if err != nil {
		return nil, err
	}

	// 获取 Nameserver 状态
	ns, err := s.GetNS(ctx)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to get nameservers: %w", err)
	}

	data := domainInfo.Data
	log.GetLogger().InfoF("[DNSla] Zone.Get success - name: %s, status: %d, ns: %v", data.Domain, data.NsState, ns.NameServers)

	// 转换创建时间
	createTime := time.UnixMilli(int64(data.CreatedAt))

	return &sdk.ZoneInfo{
		ID:      data.Id,
		Name:    data.Domain,
		Status:  ns.Status,
		NS:      ns.NameServers,
		Created: createTime,
	}, nil
}

// Create 创建 Zone
func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	name := s.ident.Name
	log.GetLogger().InfoF("[DNSla] Zone.Create - id: %s, name: %s", s.ident.ID, name)

	if name == "" {
		return nil, fmt.Errorf("dnsla: domain name is empty")
	}

	// 构建创建请求
	createSite := internal.CreateDomainRequest{
		GroupId: "",
		Domain:  name,
	}

	var response internal.Response[internal.GeneralID]
	err := s.client.Post(ctx, "/api/domain", &createSite, &response)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to create domain: %w", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("dnsla: failed to create domain, code=%d, msg=%s", response.Code, response.Msg)
	}

	// 更新 ID
	s.ident.ID = response.Data.Id

	// 获取 Nameserver 状态
	ns, err := s.GetNS(ctx)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to get nameservers: %w", err)
	}

	log.GetLogger().InfoF("[DNSla] Zone.Create success - name: %s", name)

	return &sdk.ZoneInfo{
		ID:      response.Data.Id,
		Name:    name,
		Status:  ns.Status,
		NS:      ns.NameServers,
		Created: time.Now(),
	}, nil
}

// Delete 删除 Zone
func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] Zone.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	id := s.ident.ID
	if id == "" {
		return fmt.Errorf("dnsla: zone ID is empty")
	}

	var response internal.Response[string]
	endpoint := fmt.Sprintf("/api/domain?id=%s", id)
	err := s.client.Delete(ctx, endpoint, &response)
	if err != nil {
		return fmt.Errorf("dnsla: failed to delete domain: %w", err)
	}

	if response.Code != 200 {
		return fmt.Errorf("dnsla: failed to delete domain, code=%d, msg=%s", response.Code, response.Msg)
	}

	log.GetLogger().InfoF("[DNSla] Zone.Delete success")
	return nil
}

// GetNS 获取 Nameserver 信息
func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[DNSla] Zone.GetNS - id: %s, name: %s", s.ident.ID, s.ident.Name)

	// 构建查询 URI
	uri := s.buildDomainURI()
	if uri == "" {
		return nil, fmt.Errorf("dnsla: zone ID and name are both empty")
	}

	// 获取域名信息
	domainInfo, err := s.getDomainInfo(ctx, uri)
	if err != nil {
		return nil, err
	}

	// 获取 NS 记录
	nameServers, err := s.getNSRecords(ctx)
	if err != nil {
		return nil, err
	}

	// 转换状态
	state := convertNsState(domainInfo.Data.NsState)

	return &sdk.ZoneNSStatus{
		NameServers: nameServers,
		Status:      state,
		ZoneID:      domainInfo.Data.Id,
		ZoneName:    domainInfo.Data.Domain,
	}, nil
}

// Enable 启用 Zone
func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] Zone.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setZoneState(ctx, 1)
}

// Disable 停用 Zone
func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[DNSla] Zone.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return s.setZoneState(ctx, 2)
}

// Update 更新 Zone 配置
func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[DNSla] Zone.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)
	// 不允许修改 Zone 信息
	return nil, fmt.Errorf("dnsla: cannot update zone")
}

// ============================================================================
// 辅助函数
// ============================================================================

// buildDomainURI 构建域名查询 URI
func (s *zoneService) buildDomainURI() string {
	if s.ident.ID != "" {
		return fmt.Sprintf("/api/domain?id=%s", s.ident.ID)
	} else if s.ident.Name != "" {
		return fmt.Sprintf("/api/domain?domain=%s", s.ident.Name)
	}
	return ""
}

// getDomainInfo 获取域名信息
func (s *zoneService) getDomainInfo(ctx context.Context, uri string) (*internal.Response[internal.DomainInfo], error) {
	if uri == "" {
		return nil, fmt.Errorf("dnsla: invalid URI")
	}

	var domainInfo internal.Response[internal.DomainInfo]
	err := s.client.Get(ctx, uri, &domainInfo)
	if err != nil {
		return nil, fmt.Errorf("dnsla: failed to get domain info: %w", err)
	}

	if domainInfo.Code == 404 {
		return nil, fmt.Errorf("dnsla: domain not found")
	}

	if domainInfo.Code != 200 {
		return nil, fmt.Errorf("dnsla: failed to get domain info, code=%d, msg=%s", domainInfo.Code, domainInfo.Msg)
	}

	return &domainInfo, nil
}

// getNSRecords 获取 NS 记录列表
func (s *zoneService) getNSRecords(ctx context.Context) ([]string, error) {
	if s.ident.ID == "" {
		return []string{}, nil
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

	// 提取 NS 记录（Type=2）
	var nameServers []string
	for _, r := range response.Data.Results {
		if r.Type == 2 { // NS 记录类型
			nameServers = append(nameServers, r.Data)
		}
	}

	log.GetLogger().InfoF("[DNSla] Zone.GetNS - retrieved %d NS records for name: %s", len(nameServers), s.ident.Name)
	return nameServers, nil
}

// setZoneState 设置 Zone 状态（启用/停用）
func (s *zoneService) setZoneState(ctx context.Context, state int) error {
	id := s.ident.ID
	if id == "" {
		return fmt.Errorf("dnsla: zone ID is empty")
	}

	req := internal.AbleState{
		Id:    id,
		State: state,
	}

	var response internal.Response[string]
	err := s.client.Post(ctx, "/api/domainState", &req, &response)
	if err != nil {
		action := "enable"
		if state == 2 {
			action = "disable"
		}
		return fmt.Errorf("dnsla: failed to %s domain: %w", action, err)
	}

	if response.Code != 200 {
		action := "enable"
		if state == 2 {
			action = "disable"
		}
		return fmt.Errorf("dnsla: failed to %s domain, code=%d", action, response.Code)
	}

	action := "Enable"
	if state == 2 {
		action = "Disable"
	}
	log.GetLogger().InfoF("[DNSla] Zone.%s success", action)
	return nil
}

// convertNsState 转换 NS 状态码为字符串
func convertNsState(nsState int) string {
	switch nsState {
	case 1:
		return "active"
	case 2, 3:
		return "moved"
	case 0:
		return "initializing"
	default:
		return "unknown"
	}
}
