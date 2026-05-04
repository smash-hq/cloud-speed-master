package cdnfly

import (
	"context"
	"csm-common/log"
	"fmt"

	"github.com/cloud-speed/csm-service-resource/sdk"
	cdnflyhttp "github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// ============================================================================
// DNS Service 实现
// ============================================================================

type dnsService struct {
	ident  sdk.DNSIdent
	client *cdnflyhttp.Client
}

func (s *dnsService) List(ctx context.Context, opts *sdk.ListRecordsOptions, extraOpts ...sdk.Option) ([]*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[CDNfly] DNS.List - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return nil, fmt.Errorf("DNS.List not implemented")
}

func (s *dnsService) Create(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) (string, error) {
	log.GetLogger().InfoF("[CDNfly] DNS.Create - id: %s, name: %s, type: %s", s.ident.ID, record.Name, record.Type)
	return "", fmt.Errorf("DNS.Create not implemented")
}

func (s *dnsService) Get(ctx context.Context, recordID string, opts ...sdk.Option) (*sdk.DNSRecord, error) {
	log.GetLogger().InfoF("[CDNfly] DNS.Get - id: %s, record_id: %s", s.ident.ID, recordID)
	return nil, fmt.Errorf("DNS.Get not implemented")
}

func (s *dnsService) Update(ctx context.Context, record *sdk.DNSRecord, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] DNS.Update - id: %s, record_id: %s", s.ident.ID, record.ID)
	return fmt.Errorf("DNS.Update not implemented")
}

func (s *dnsService) Delete(ctx context.Context, recordID string, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] DNS.Delete - id: %s, record_id: %s", s.ident.ID, recordID)
	return fmt.Errorf("DNS.Delete not implemented")
}

func (s *dnsService) Import(ctx context.Context, records []*sdk.DNSRecord, overwrite bool, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] DNS.Import - id: %s, count: %d, overwrite: %v", s.ident.ID, len(records), overwrite)
	return fmt.Errorf("DNS.Import not implemented")
}

func (s *dnsService) DeleteAll(ctx context.Context, filter *sdk.DeleteAllRecordsInput, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] DNS.DeleteAll - id: %s, name: %s", s.ident.ID, s.ident.Name)
	return fmt.Errorf("DNS.DeleteAll not implemented")
}
