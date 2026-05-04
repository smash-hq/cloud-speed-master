package tencent

import (
	"context"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	ssl "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/ssl/v20191205"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident  sdk.CertIdent
	client *ssl.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Tencent] Cert.Upload - name: %s", cert.Name)

	if cert.Certificate == "" {
		return nil, fmt.Errorf("tencent: certificate content is empty")
	}

	if cert.PrivateKey == "" {
		return nil, fmt.Errorf("tencent: private key content is empty")
	}

	req := ssl.NewUploadCertificateRequest()
	req.Alias = common.StringPtr(cert.Name)
	req.CertificatePublicKey = common.StringPtr(cert.Certificate)
	req.CertificatePrivateKey = common.StringPtr(cert.PrivateKey)

	resp, err := s.client.UploadCertificate(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to upload certificate: %w", err)
	}

	certID := ""
	if resp.Response.CertificateId != nil {
		certID = *resp.Response.CertificateId
	}

	log.GetLogger().InfoF("[Tencent] Cert.Upload success - id: %s", certID)

	s.ident.ID = certID
	return s.Get(ctx)
}

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Tencent] Cert.Get - id: %s", s.ident.ID)

	if s.ident.ID == "" {
		return nil, fmt.Errorf("tencent: certificate ID is empty")
	}

	certInfo, err := s.getCertificateByID(ctx)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to get certificate: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] Cert.Get success - id: %s, name: %s", *certInfo.ID, *certInfo.Name)
	return certInfo, nil
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Tencent] Cert.Delete - id: %s", s.ident.ID)

	if s.ident.ID == "" {
		return fmt.Errorf("tencent: certificate ID is empty")
	}

	req := ssl.NewDeleteCertificateRequest()
	req.CertificateId = common.StringPtr(s.ident.ID)

	_, err := s.client.DeleteCertificate(req)
	if err != nil {
		return fmt.Errorf("tencent: failed to delete certificate: %w", err)
	}

	log.GetLogger().InfoF("[Tencent] Cert.Delete success - id: %s", s.ident.ID)
	return nil
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Tencent] Cert.List - listing certificates")

	req := ssl.NewDescribeCertificatesRequest()
	req.Offset = common.Uint64Ptr(0)
	req.Limit = common.Uint64Ptr(200)

	if s.ident.Name != "" {
		req.SearchKey = common.StringPtr(s.ident.Name)
	}

	resp, err := s.client.DescribeCertificates(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to list certificates: %w", err)
	}

	var certs []*sdk.CertInfo
	if resp.Response.Certificates != nil {
		for _, cert := range resp.Response.Certificates {
			certs = append(certs, s.convertToCertInfo(cert))
		}
	}

	log.GetLogger().InfoF("[Tencent] Cert.List success - count: %d", len(certs))
	return certs, nil
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Tencent] Cert.Apply - name: %s", s.ident.Name)

	if s.ident.Name == "" {
		return nil, fmt.Errorf("tencent: domain is empty")
	}

	req := ssl.NewApplyCertificateRequest()
	req.DomainName = common.StringPtr(s.ident.Name)
	req.DvAuthMethod = common.StringPtr("DNS")

	dvAlias := "D-" + s.ident.Name
	req.Alias = common.StringPtr(dvAlias)

	resp, err := s.client.ApplyCertificate(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to apply certificate: %w", err)
	}

	certID := ""
	if resp.Response.CertificateId != nil {
		certID = *resp.Response.CertificateId
	}

	log.GetLogger().InfoF("[Tencent] Cert.Apply success - id: %s", certID)

	s.ident.ID = certID
	return s.Get(ctx)
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Tencent] Cert.Update - id: %s", s.ident.ID)
	return nil, fmt.Errorf("tencent: update certificate not supported, please re-upload")
}

// ============================================================================
// 辅助函数 - 证书获取
// ============================================================================

func (s *certService) getCertificateByID(ctx context.Context) (*sdk.CertInfo, error) {
	req := ssl.NewDescribeCertificatesRequest()
	req.SearchKey = common.StringPtr(s.ident.ID)
	req.Offset = common.Uint64Ptr(0)
	req.Limit = common.Uint64Ptr(1)

	resp, err := s.client.DescribeCertificates(req)
	if err != nil {
		return nil, fmt.Errorf("tencent: failed to describe certificate: %w", err)
	}

	if resp.Response.Certificates == nil || len(resp.Response.Certificates) == 0 {
		return nil, fmt.Errorf("tencent: certificate %s not found", s.ident.ID)
	}

	return s.convertToCertInfo(resp.Response.Certificates[0]), nil
}

// ============================================================================
// 辅助函数 - 数据转换
// ============================================================================

func (s *certService) convertToCertInfo(cert *ssl.Certificates) *sdk.CertInfo {
	if cert == nil {
		return nil
	}

	var createdTime time.Time
	if cert.InsertTime != nil {
		createdTime = utils.ParseTime(cert.InsertTime, time.Time{})
	}

	var expireTime time.Time
	if cert.CertEndTime != nil {
		expireTime = utils.ParseTime(cert.CertEndTime, time.Time{})
	}

	domains := extractDomains(cert)

	certInfo := &sdk.CertInfo{
		ID:         cert.CertificateId,
		Name:       cert.Alias,
		CommonName: cert.Domain,
		Issuer:     cert.ProductZhName,
	}

	if !createdTime.IsZero() {
		certInfo.NotBefore = common.StringPtr(createdTime.Format(time.RFC3339))
	}

	if !expireTime.IsZero() {
		certInfo.NotAfter = common.StringPtr(expireTime.Format(time.RFC3339))
	}

	if len(domains) > 1 {
		certInfo.SubjectAlternativeNames = domains[1:]
	}

	return certInfo
}

func extractDomains(cert *ssl.Certificates) []string {
	var domains []string

	if cert.Domain != nil && *cert.Domain != "" {
		domains = append(domains, *cert.Domain)
	}

	if cert.SubjectAltName != nil {
		for _, name := range cert.SubjectAltName {
			if name != nil && *name != "" {
				domains = append(domains, *name)
			}
		}
	}

	return domains
}
