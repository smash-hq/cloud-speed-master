package cdnfly

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"strconv"
	"strings"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnfly/internal"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident  sdk.CertIdent
	client *internal.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Cert.Upload - name: %s", cert.Name)
	var request = internal.AddCertificateRequest{
		Name: &cert.Name,
		Des:  &cert.Comment,
		Type: utils.StringToPointer("custom"), // 默认为 custom
		Key:  &cert.PrivateKey,
		Cert: &cert.Certificate,
	}
	var response = internal.GenericResponse[string]{}
	err := s.client.Post(ctx, "/v1/certs", request, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to add certificate: %s", err)
	}
	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to add certificate: %s", response.Msg)
	}
	log.GetLogger().InfoF("[CDNfly] Cert.Upload success - msg: %s", response.Msg)
	s.ident.ID = response.Data
	return s.Get(ctx)
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Cert.Update - id: %s", s.ident.ID)
	id := s.ident.ID
	if id == "" {
		return nil, fmt.Errorf("Cert.Update: id is empty")
	}
	idInt, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("Cert.Update: id is not a number")
	}
	cert.ID = &idInt
	return s.Upload(ctx, cert)
}

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Cert.Get - id: %s", s.ident.ID)
	id := s.ident.ID
	if id == "" {
		return nil, fmt.Errorf("Cert.Get: id is empty")
	}
	var response = internal.GenericResponse[internal.CertificateInfo]{}
	err := s.client.Get(ctx, "/v1/certs/"+id, &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to get certificate info: %s", err)
	}
	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to get certificate info: %s", response.Msg)
	}
	data := response.Data
	domain := data.Domain
	domains := strings.Split(*domain, " ")
	return &sdk.CertInfo{
		ID:                      &id,
		Name:                    data.Name,
		Comment:                 data.Des,
		CommonName:              data.Domain,
		NotAfter:                data.ExpireTime,
		SubjectAlternativeNames: domains,
	}, nil
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNfly] Cert.Delete - id: %s", s.ident.ID)
	id := s.ident.ID
	if id == "" {
		return fmt.Errorf("Cert.Delete: id is empty")
	}
	var request = internal.AddCertificateRequest{
		Enable: utils.BoolToPointer(false),
	}
	var delResponse = internal.GenericResponse[string]{}
	err := s.client.Put(ctx, "/v1/certs/"+id, request, &delResponse)
	if err != nil {
		return fmt.Errorf("cdnfly: failed to disable certificate: %s", err)
	}
	if !utils.IsZeroCode(delResponse.Code) {
		return fmt.Errorf("cdnfly: failed to disable certificate: %s", delResponse.Msg)
	}
	log.GetLogger().InfoF("[CDNfly] Cert.Delete - disabled certificate, msg: %s", delResponse.Msg)
	var response = internal.GenericResponse[string]{}
	err = s.client.Delete(ctx, "/v1/certs/"+id, &response)
	if err != nil {
		return fmt.Errorf("cdnfly: failed to delete certificate: %s", err)
	}
	if !utils.IsZeroCode(response.Code) {
		return fmt.Errorf("cdnfly: failed to delete certificate: %s", response.Msg)
	}
	log.GetLogger().InfoF("[CDNfly] Cert.Delete success - msg: %s", response.Msg)
	return nil
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Cert.List - listing certificates")
	var response = internal.GenericResponse[[]internal.CertificateListInfo]{}
	err := s.client.Get(ctx, "/v1/certs", &response)
	if err != nil {
		return nil, fmt.Errorf("cdnfly: failed to list certificates: %s", err)
	}
	if !utils.IsZeroCode(response.Code) {
		return nil, fmt.Errorf("cdnfly: failed to list certificates: %s", response.Msg)
	}
	data := response.Data
	certs := make([]*sdk.CertInfo, len(data))
	for i, cert := range data {
		domain := cert.Domain
		domains := strings.Split(*domain, " ")
		id := cert.Id
		var status enums.CertificateStatusType
		switch cert.IssueState {
		case "done":
			status = enums.CertificateStatusTypeIssued
		case "failed":
			status = enums.CertificateStatusTypeFailed
		case "process", "pending":
			status = enums.CertificateStatusTypePendingValidation
		default:
			status = enums.CertificateStatusTypeInactive
		}
		certs[i] = &sdk.CertInfo{
			ID:                      new(strconv.Itoa(*id)),
			CertType:                enums.CertificateTypeUpload,
			Name:                    cert.Name,
			NotBefore:               cert.CreateAt2,
			NotAfter:                cert.ExpireTime2,
			CommonName:              cert.Domain,
			SubjectAlternativeNames: domains,
			CertificateStatus:       status,
		}
	}
	return certs, nil
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNfly] Cert.Apply - name: %s", s.ident.Name)
	return nil, fmt.Errorf("Cert.Apply not implemented")
}
