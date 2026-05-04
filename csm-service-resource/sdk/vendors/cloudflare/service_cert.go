package cloudflare

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloudflare/cloudflare-go/v6"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident  sdk.CertIdent
	client *cloudflare.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Cert.Upload - name: %s", cert.Name)
	return nil, fmt.Errorf("Cert.Upload not implemented")
}

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Cert.Get - id: %s", s.ident.ID)
	return nil, fmt.Errorf("Cert.Get not implemented")
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Cloudflare] Cert.Delete - id: %s", s.ident.ID)
	return fmt.Errorf("Cert.Delete not implemented")
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Cert.List - listing certificates")
	return nil, fmt.Errorf("Cert.List not implemented")
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Cert.Apply - name: %s", s.ident.Name)
	return nil, fmt.Errorf("Cert.Apply not implemented")
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Cloudflare] Cert.Update - id: %s", s.ident.ID)
	return nil, fmt.Errorf("Cert.Update not implemented")
}
