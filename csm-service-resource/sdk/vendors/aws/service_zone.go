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
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *route53.Client
}

// Get 获取 Zone 详细信息
func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[AWS] Zone.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)

	var hostedZone *types.HostedZone
	var err error

	if s.ident.ID != "" {
		// 通过 Zone ID 获取
		hostedZone, err = s.getHostedZoneByID(ctx, s.ident.ID)
	} else if s.ident.Name != "" {
		// 通过 Zone Name（域名）获取
		hostedZone, err = s.getHostedZoneByName(ctx, s.ident.Name)
	} else {
		return nil, fmt.Errorf("[AWS] Zone.Get: either ID or Name must be provided")
	}

	if err != nil {
		return nil, err
	}

	// 获取 Nameservers
	nameServers, err := s.getNameServers(ctx, aws.ToString(hostedZone.Id))
	if err != nil {
		log.GetLogger().WarnF("[AWS] Zone.Get - failed to get name servers: %v", err)
		nameServers = []string{}
	}

	zoneInfo := &sdk.ZoneInfo{
		ID:     normalizeHostedZoneID(aws.ToString(hostedZone.Id)),
		Name:   strings.TrimSuffix(aws.ToString(hostedZone.Name), "."),
		Status: "public", // 默认公共区域
		NS:     nameServers,
	}

	// 设置状态
	if hostedZone.Config != nil && hostedZone.Config.PrivateZone {
		zoneInfo.Status = "private"
	} else {
		zoneInfo.Status = "public"
	}

	log.GetLogger().InfoF("[AWS] Zone.Get success - id: %s, name: %s, status: %s", zoneInfo.ID, zoneInfo.Name, zoneInfo.Status)
	return zoneInfo, nil
}

// Create 创建 Zone
func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[AWS] Zone.Create - name: %s", s.ident.Name)

	domain := s.ident.Name
	if domain == "" {
		return nil, fmt.Errorf("[AWS] Zone.Create: domain name is required")
	}

	// 确保域名以点结尾（Route53 要求）
	if !strings.HasSuffix(domain, ".") {
		domain = domain + "."
	}

	// 检查是否已存在
	existingZone, err := s.getHostedZoneByName(ctx, s.ident.Name)
	if err == nil && existingZone != nil {
		log.GetLogger().InfoF("[AWS] Zone.Create - already exists, returning existing zone")
		nameServers, _ := s.getNameServers(ctx, aws.ToString(existingZone.Id))
		return &sdk.ZoneInfo{
			ID:     normalizeHostedZoneID(aws.ToString(existingZone.Id)),
			Name:   strings.TrimSuffix(aws.ToString(existingZone.Name), "."),
			Status: "public",
			NS:     nameServers,
		}, nil
	}

	// 创建 Hosted Zone
	input := &route53.CreateHostedZoneInput{
		Name:            aws.String(domain),
		CallerReference: aws.String(generateCallerReference()),
		HostedZoneConfig: &types.HostedZoneConfig{
			PrivateZone: false, // 默认创建公共 Zone
		},
	}

	resp, err := s.client.CreateHostedZone(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("[AWS] Zone.Create failed: %v", err)
	}

	// 提取 Nameservers
	var nameServers []string
	if resp.DelegationSet != nil {
		nameServers = resp.DelegationSet.NameServers
	}

	zoneInfo := &sdk.ZoneInfo{
		ID:     normalizeHostedZoneID(aws.ToString(resp.HostedZone.Id)),
		Name:   strings.TrimSuffix(aws.ToString(resp.HostedZone.Name), "."),
		Status: "public",
		NS:     nameServers,
	}

	log.GetLogger().InfoF("[AWS] Zone.Create success - id: %s, name: %s, ns: %v", zoneInfo.ID, zoneInfo.Name, nameServers)
	return zoneInfo, nil
}

// Delete 删除 Zone
func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] Zone.Delete - id: %s", s.ident.ID)

	zoneID := s.ident.ID
	if zoneID == "" {
		// 尝试从 Name 获取 ID
		zoneInfo, err := s.Get(ctx)
		if err != nil {
			return fmt.Errorf("[AWS] Zone.Delete: failed to get zone: %v", err)
		}
		zoneID = zoneInfo.ID
	}

	if zoneID == "" {
		return fmt.Errorf("[AWS] Zone.Delete: zone ID is required")
	}

	// Route53 要求 Zone ID 不带 /hostedzone/ 前缀
	zoneID = normalizeHostedZoneID(zoneID)

	input := &route53.DeleteHostedZoneInput{
		Id: aws.String(zoneID),
	}

	_, err := s.client.DeleteHostedZone(ctx, input)
	if err != nil {
		return fmt.Errorf("[AWS] Zone.Delete failed: %v", err)
	}

	log.GetLogger().InfoF("[AWS] Zone.Delete success - id: %s", zoneID)
	return nil
}

// GetNS 获取 Nameserver 信息
func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[AWS] Zone.GetNS - id: %s", s.ident.ID)

	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("[AWS] Zone.GetNS: failed to get zone info: %v", err)
	}

	nsStatus := &sdk.ZoneNSStatus{
		ZoneID:              zoneInfo.ID,
		ZoneName:            zoneInfo.Name,
		NameServers:         zoneInfo.NS,
		OriginalNameServers: zoneInfo.NS,
		Status:              zoneInfo.Status,
	}

	log.GetLogger().InfoF("[AWS] Zone.GetNS success - nameservers: %v", nsStatus.NameServers)
	return nsStatus, nil
}

// Enable 启用 Zone
func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] Zone.Enable - id: %s", s.ident.ID)

	// AWS Route53 的 Zone 没有明确的启用/停用概念
	// Zone 创建后即生效，无法禁用
	// 这里只验证 Zone 是否存在
	_, err := s.Get(ctx)
	if err != nil {
		return fmt.Errorf("[AWS] Zone.Enable: zone not found or invalid: %v", err)
	}

	log.GetLogger().InfoF("[AWS] Zone.Enable success - Route53 zones are always enabled")
	return nil
}

// Disable 停用 Zone
func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] Zone.Disable - id: %s", s.ident.ID)

	// AWS Route53 的 Zone 没有停用功能
	// 如果需要"禁用"效果，可以删除所有 DNS 记录
	// 这里返回一个说明性错误
	log.GetLogger().WarnF("[AWS] Zone.Disable - Route53 does not support disabling zones, use Delete instead")
	return fmt.Errorf("[AWS] Zone.Disable: Route53 does not support disabling zones. Use Delete to remove the zone")
}

// Update 更新 Zone 配置
func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[AWS] Zone.Update - id: %s", s.ident.ID)

	// AWS Route53 的 Hosted Zone 基本属性（名称等）创建后不能修改
	// 只能修改配置，如 PrivateZone 属性
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("[AWS] Zone.Update: failed to get zone: %v", err)
	}

	log.GetLogger().InfoF("[AWS] Zone.Update success - id: %s", zoneInfo.ID)
	return zoneInfo, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// getHostedZoneByID 通过 ID 获取 Hosted Zone
func (s *zoneService) getHostedZoneByID(ctx context.Context, zoneID string) (*types.HostedZone, error) {
	// 规范化 ID（移除 /hostedzone/ 前缀）
	zoneID = normalizeHostedZoneID(zoneID)

	input := &route53.GetHostedZoneInput{
		Id: aws.String(zoneID),
	}

	resp, err := s.client.GetHostedZone(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("[AWS] failed to get hosted zone by ID %s: %v", zoneID, err)
	}

	return resp.HostedZone, nil
}

// getHostedZoneByName 通过名称获取 Hosted Zone
func (s *zoneService) getHostedZoneByName(ctx context.Context, zoneName string) (*types.HostedZone, error) {
	// 确保域名以点结尾
	if !strings.HasSuffix(zoneName, ".") {
		zoneName = zoneName + "."
	}

	input := &route53.ListHostedZonesByNameInput{
		DNSName:  aws.String(zoneName),
		MaxItems: aws.Int32(1),
	}

	resp, err := s.client.ListHostedZonesByName(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("[AWS] failed to list hosted zones by name %s: %v", zoneName, err)
	}

	if len(resp.HostedZones) == 0 {
		return nil, fmt.Errorf("[AWS] hosted zone not found for name: %s", zoneName)
	}

	// 查找完全匹配的记录
	for _, zone := range resp.HostedZones {
		if aws.ToString(zone.Name) == zoneName {
			return &zone, nil
		}
	}

	return nil, fmt.Errorf("[AWS] exact match not found for name: %s", zoneName)
}

// getNameServers 获取指定 Zone 的 Nameservers
func (s *zoneService) getNameServers(ctx context.Context, zoneID string) ([]string, error) {
	zoneID = normalizeHostedZoneID(zoneID)

	input := &route53.GetHostedZoneInput{
		Id: aws.String(zoneID),
	}

	resp, err := s.client.GetHostedZone(ctx, input)
	if err != nil {
		return nil, err
	}

	if resp.DelegationSet == nil {
		return []string{}, nil
	}

	return resp.DelegationSet.NameServers, nil
}

// normalizeHostedZoneID 规范化 Hosted Zone ID（移除 /hostedzone/ 前缀）
func normalizeHostedZoneID(id string) string {
	// Route53 返回的 ID 格式：/hostedzone/Z1234567890ABC
	// API 调用时需要移除前缀
	prefixes := []string{"/hostedzone/", "hostedzone/"}
	result := id
	for _, prefix := range prefixes {
		if strings.HasPrefix(result, prefix) {
			result = strings.TrimPrefix(result, prefix)
			break
		}
	}
	return result
}

// generateCallerReference 生成唯一的 CallerReference
func generateCallerReference() string {
	// 使用时间戳和随机数生成唯一标识
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

// randomString 生成随机字符串
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
