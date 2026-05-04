package cloudflare

import (
	"context"
	"csm-common/log"
	"csm-common/utils"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/zones"
)

// ============================================================================
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *cloudflare.Client
}

func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Zone.Get - id: %s", s.ident.ID)
	zoneID := s.ident.ID
	client := s.client

	zone := &sdk.ZoneInfo{}
	if zoneID == "" {
		domain := s.ident.Name
		domain = utils.GetSecondLevelDomain(domain)
		if domain == "" {
			return nil, fmt.Errorf("cloudflare: missing or invalid 'domain'")
		}

		res, err := client.Zones.List(ctx, zones.ZoneListParams{Name: cloudflare.String(domain)})
		if err != nil {
			return nil, fmt.Errorf("cloudflare: failed to list zones: %w", err)
		}

		if len(res.Result) == 0 {
			return nil, fmt.Errorf("cloudflare: zone %s not found", domain)
		}

		zone.Name = res.Result[0].Name
		zone.ID = res.Result[0].ID
	} else {
		zone.ID = zoneID
		params := zones.ZoneGetParams{
			ZoneID: cloudflare.String(zoneID),
		}
		res, err := client.Zones.Get(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("cloudflare: failed to get zone: %w", err)
		}
		zone.Name = res.Name
	}
	log.GetLogger().InfoF("[Cloudflare] Zone.Get success - id: %s, name: %s", zone.ID, zone.Name)
	return zone, fmt.Errorf("Zone.Get not implemented")
}

func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Zone.Create - id: %s, name: %s", s.ident.ID, s.ident.Name)
	domain := s.ident.Name
	// 如果是三级甚至更多的域名级别，截取到二级域名
	domain = utils.GetSecondLevelDomain(domain)
	client := s.client

	if domain == "" {
		err := fmt.Errorf("domain cannot be empty")
		return nil, err
	}

	var info *sdk.ZoneInfo
	// 查询是否存在 domain
	info, err := s.Get(ctx)
	// 存在则返回已存在的 domain 信息
	if err == nil && info != nil && info.Name == domain {
		log.GetLogger().DebugF("cloudflare: domain %s already exists, update it", domain)
	} else {
		res, err := client.Zones.New(ctx, zones.ZoneNewParams{
			Name: cloudflare.String(domain),
			Type: cloudflare.F[zones.Type](zones.TypeFull),
		})
		if err != nil {
			log.GetLogger().ErrorF("cloudflare: failed to create zone: %v", err)
			return nil, fmt.Errorf("cloudflare: failed to create zone: %w", err)
		}

		info = &sdk.ZoneInfo{
			ID:      res.ID,
			Name:    res.Name,
			Status:  string(res.Status),
			Created: res.CreatedOn,
			NS:      res.OriginalNameServers,
		}
		log.GetLogger().DebugF("cloudflare: created zone response: %s", res.Name)
	}
	log.GetLogger().InfoF("[Cloudflare] Zone.Create success - name: %s", info.Name)
	return info, nil
}

func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] Zone.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)
	zoneID := s.ident.ID
	client := s.client
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to get zoneInfo: %w", err)
	}
	if zoneInfo == nil {
		return fmt.Errorf("cloudflare: zoneInfo %s not found", zoneID)
	}
	params := zones.ZoneDeleteParams{ZoneID: cloudflare.String(zoneID)}

	res, err := client.Zones.Delete(ctx, params)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to delete zone: %w", err)
	}
	log.GetLogger().InfoF("[Cloudflare] Zone.Delete success - id: %s", res.ID)
	return nil
}

func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[Cloudflare] Zone.GetNS - id: %s, name: %s", s.ident.ID, s.ident.Name)
	zoneID := s.ident.ID
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("cloudflare: failed to get zoneInfo: %w", err)
	}
	if zoneInfo == nil {
		return nil, fmt.Errorf("cloudflare: zoneInfo %s not found", zoneID)
	}
	zoneStatus := &sdk.ZoneNSStatus{
		NameServers:         zoneInfo.NS,
		OriginalNameServers: zoneInfo.NS,
		Status:              zoneInfo.Status,
		ZoneID:              zoneInfo.ID,
		ZoneName:            zoneInfo.Name,
	}
	return zoneStatus, nil
}

func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] Zone.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to get zoneInfo: %w", err)
	}
	if zoneInfo == nil {
		return fmt.Errorf("cloudflare: zoneInfo %s not found", s.ident.ID)
	}
	params := zones.ZoneEditParams{
		ZoneID: cloudflare.String(zoneInfo.ID),
		Paused: cloudflare.F(true),
	}
	res, err := s.client.Zones.Edit(ctx, params)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to edit zone: %w", err)
	}
	log.GetLogger().InfoF("[Cloudflare] Zone.Enable success - id: %s", res.ID)
	return nil
}

func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] Zone.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to get zoneInfo: %w", err)
	}
	if zoneInfo == nil {
		return fmt.Errorf("cloudflare: zoneInfo %s not found", s.ident.ID)
	}
	params := zones.ZoneEditParams{
		ZoneID: cloudflare.String(zoneInfo.ID),
		Paused: cloudflare.F(false),
	}
	res, err := s.client.Zones.Edit(ctx, params)
	if err != nil {
		return fmt.Errorf("cloudflare: failed to edit zone: %w", err)
	}
	log.GetLogger().InfoF("[Cloudflare] Zone.Disable success - id: %s", res.ID)
	return nil
}

func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Zone.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("Zone.Update cannot update zone")
}
