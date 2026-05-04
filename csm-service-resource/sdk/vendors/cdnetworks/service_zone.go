package cdnetworks

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks/internal"
)

// ============================================================================
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *internal.Client
}

func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Zone.Get - id: %s", s.ident.ID)
	return nil, fmt.Errorf("Zone.Get not implemented")
}

func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Zone.Create - name: %s", s.ident.Name)
	return nil, fmt.Errorf("Zone.Create not implemented")
}

func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] Zone.Delete - id: %s", s.ident.ID)
	return fmt.Errorf("Zone.Delete not implemented")
}

func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[CDNetworks] Zone.GetNS - id: %s", s.ident.ID)
	return nil, fmt.Errorf("Zone.GetNS not implemented")
}

func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] Zone.Enable - id: %s", s.ident.ID)
	return fmt.Errorf("Zone.Enable not implemented")
}

func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] Zone.Disable - id: %s", s.ident.ID)
	return fmt.Errorf("Zone.Disable not implemented")
}

func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Zone.Update - id: %s", s.ident.ID)
	return nil, fmt.Errorf("Zone.Update not implemented")
}
