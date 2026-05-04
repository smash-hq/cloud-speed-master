package cdnfly

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	cdnflyhttp "github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// ============================================================================
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *cdnflyhttp.Client
}

func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Zone.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("Zone.Get not implemented")
}

func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Zone.Create - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("Zone.Create not implemented")
}

func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] Zone.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("Zone.Delete not implemented")
}

func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[CDNfly] Zone.GetNS - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("Zone.GetNS not implemented")
}

func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] Zone.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("Zone.Enable not implemented")
}

func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] Zone.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("Zone.Disable not implemented")
}

func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Zone.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("Zone.Update not implemented")
}
