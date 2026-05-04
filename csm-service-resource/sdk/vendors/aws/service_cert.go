package aws

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident  sdk.CertIdent
	client *acm.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.Upload - id: %s, name: %s", s.ident.ID, cert.Name)

	// Validate required fields
	if cert.Certificate == "" {
		log.GetLogger().DebugF("[AWS] Cert.Upload validation failed - certificate content is empty")
		return nil, fmt.Errorf("certificate content is empty")
	}
	if cert.PrivateKey == "" {
		log.GetLogger().DebugF("[AWS] Cert.Upload validation failed - private key is empty")
		return nil, fmt.Errorf("private key is empty")
	}

	// Split certificate and chain (AWS ACM requires them separately)
	certificatePEM, chainPEM := splitCertificateChain(cert.Certificate)

	log.GetLogger().DebugF("[AWS] Cert.Upload - certificate length: %d, chain length: %d", len(certificatePEM), len(chainPEM))

	input := &acm.ImportCertificateInput{
		Certificate: []byte(certificatePEM),
		PrivateKey:  []byte(cert.PrivateKey),
	}

	// Add certificate chain if present
	if chainPEM != "" {
		log.GetLogger().DebugF("[AWS] Cert.Upload - adding certificate chain of length: %d", len(chainPEM))
		input.CertificateChain = []byte(chainPEM)
	}

	resp, err := s.client.ImportCertificate(ctx, input)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.Upload failed - %s", err)
		return nil, fmt.Errorf("aws: failed to import certificate: %s", err)
	}

	arn := aws.ToString(resp.CertificateArn)
	log.GetLogger().InfoF("[AWS] Cert.Upload success - arn: %s", arn)

	// Get full certificate info
	return s.getCertInfoByArn(ctx, arn)
}

// ===== 证书管理 =====

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.Get - id: %s", s.ident.ID)

	if err := validateCertArn(s.ident.ID); err != nil {
		log.GetLogger().DebugF("[AWS] Cert.Get validation failed - certificate ARN is empty")
		return nil, err
	}

	cert, err := s.getCertificate(ctx, s.ident.ID)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.Get failed - %s", err)
		return nil, err
	}

	certInfo := buildCertInfo(cert)
	log.GetLogger().InfoF("[AWS] Cert.Get success - arn: %s, status: %s", s.ident.ID, certInfo.CertificateStatus)
	return certInfo, nil
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[AWS] Cert.Delete - id: %s", s.ident.ID)

	if err := validateCertArn(s.ident.ID); err != nil {
		log.GetLogger().DebugF("[AWS] Cert.Delete validation failed - certificate ARN is empty")
		return err
	}

	_, err := s.client.DeleteCertificate(ctx, &acm.DeleteCertificateInput{
		CertificateArn: aws.String(s.ident.ID),
	})
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.Delete failed - %s", err)
		return fmt.Errorf("aws: failed to delete certificate: %s", err)
	}

	log.GetLogger().InfoF("[AWS] Cert.Delete success - arn: %s", s.ident.ID)
	return nil
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.List - id: %s, name: %s", s.ident.ID, s.ident.Name)

	// Parse options to filter by status if provided
	var statuses []acmtypes.CertificateStatus
	// TODO: Add support for status filtering via opts parameter

	certInfos, err := s.listCertificates(ctx, statuses)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.List failed - %s", err)
		return nil, err
	}

	log.GetLogger().InfoF("[AWS] Cert.List success - count: %d", len(certInfos))
	return certInfos, nil
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.Apply - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if err := validateCertArn(s.ident.Name); err != nil {
		log.GetLogger().DebugF("[AWS] Cert.Apply validation failed - domain is empty")
		return nil, fmt.Errorf("domain is empty")
	}

	// Request certificate with wildcard SAN
	input := &acm.RequestCertificateInput{
		DomainName: aws.String(s.ident.Name),
		SubjectAlternativeNames: []string{
			"*." + s.ident.Name,
		},
		ValidationMethod: acmtypes.ValidationMethodDns,
		Options: &acmtypes.CertificateOptions{
			CertificateTransparencyLoggingPreference: acmtypes.CertificateTransparencyLoggingPreferenceEnabled,
		},
	}

	log.GetLogger().DebugF("[AWS] Cert.Apply - requesting certificate for domain: %s with SAN: *.%s", s.ident.Name, s.ident.Name)

	resp, err := s.client.RequestCertificate(ctx, input)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.Apply failed - %s", err)
		return nil, fmt.Errorf("aws: failed to request certificate: %s", err)
	}

	arn := aws.ToString(resp.CertificateArn)
	log.GetLogger().InfoF("[AWS] Cert.Apply success - arn: %s", arn)

	// Update ident with the new certificate ARN
	s.ident.ID = arn

	// Get full certificate info (with retry for validation records)
	return s.Get(ctx)
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.Update - id: %s", s.ident.ID)

	if err := validateCertArn(s.ident.ID); err != nil {
		log.GetLogger().DebugF("[AWS] Cert.Update validation failed - certificate ARN is empty")
		return nil, err
	}
	if cert.Certificate == "" {
		log.GetLogger().DebugF("[AWS] Cert.Update validation failed - certificate content is empty")
		return nil, fmt.Errorf("certificate content is empty")
	}
	if cert.PrivateKey == "" {
		log.GetLogger().DebugF("[AWS] Cert.Update validation failed - private key is empty")
		return nil, fmt.Errorf("private key is empty")
	}

	// Split certificate and chain (AWS ACM requires them separately)
	certificatePEM, chainPEM := splitCertificateChain(cert.Certificate)

	log.GetLogger().DebugF("[AWS] Cert.Update - certificate length: %d, chain length: %d", len(certificatePEM), len(chainPEM))

	// Update certificate by re-importing
	input := &acm.ImportCertificateInput{
		Certificate:    []byte(certificatePEM),
		PrivateKey:     []byte(cert.PrivateKey),
		CertificateArn: aws.String(s.ident.ID),
	}

	// Add certificate chain if present
	if chainPEM != "" {
		log.GetLogger().DebugF("[AWS] Cert.Update - adding certificate chain of length: %d", len(chainPEM))
		input.CertificateChain = []byte(chainPEM)
	}

	_, err := s.client.ImportCertificate(ctx, input)
	if err != nil {
		log.GetLogger().ErrorF("[AWS] Cert.Update failed - %s", err)
		return nil, fmt.Errorf("aws: failed to update certificate: %s", err)
	}

	log.GetLogger().InfoF("[AWS] Cert.Update success - arn: %s", s.ident.ID)

	// Get updated certificate info
	return s.getCertInfoByArn(ctx, s.ident.ID)
}

// Renew renews a certificate by re-importing or re-requesting
// This is an additional helper method not in the interface
func (s *certService) Renew(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[AWS] Cert.Renew: id=%s", s.ident.ID)

	if err := validateCertArn(s.ident.ID); err != nil {
		return nil, err
	}

	// For ACM managed certificates, renewal is automatic
	// We just need to check the status
	cert, err := s.getCertificate(ctx, s.ident.ID)
	if err != nil {
		return nil, err
	}

	// If certificate is expired or validation timed out, request a new one
	if cert.Certificate.Status == acmtypes.CertificateStatusExpired ||
		cert.Certificate.Status == acmtypes.CertificateStatusValidationTimedOut ||
		cert.Certificate.Status == acmtypes.CertificateStatusFailed {

		log.GetLogger().InfoF("aws: certificate %s needs renewal, status: %s", s.ident.ID, cert.Certificate.Status)

		// Request new certificate
		newCert, err := s.Apply(ctx)
		if err != nil {
			return nil, err
		}
		return newCert, nil
	}

	// Certificate is still valid or pending validation
	return buildCertInfo(cert), nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// validateCertArn validates certificate ARN is not empty
func validateCertArn(arn string) error {
	if arn == "" {
		return fmt.Errorf("certificate arn is empty")
	}
	return nil
}

// getCertificate retrieves certificate details with retry logic for validation records
func (s *certService) getCertificate(ctx context.Context, arn string) (*acm.DescribeCertificateOutput, error) {
	const maxRetries = 30
	const retryDelay = time.Second * 2

	log.GetLogger().DebugF("aws: getting certificate, arn: %s", arn)

	for attempt := 0; attempt < maxRetries; attempt++ {
		cert, err := s.client.DescribeCertificate(ctx, &acm.DescribeCertificateInput{
			CertificateArn: aws.String(arn),
		})
		if err != nil {
			log.GetLogger().ErrorF("aws: failed to describe certificate: %s", err)
			return nil, fmt.Errorf("aws: failed to describe certificate: %s", err)
		}

		// Check if validation records are available
		detail := cert.Certificate
		if hasValidValidationRecords(detail.DomainValidationOptions) {
			log.GetLogger().DebugF("aws: got certificate with validation records, status: %s", detail.Status)
			return cert, nil
		}

		// Wait and retry if certificate is still being validated
		if detail.Status == acmtypes.CertificateStatusPendingValidation {
			if attempt < maxRetries-1 {
				log.GetLogger().DebugF("aws: waiting for validation records, attempt %d/%d", attempt+1, maxRetries)
				time.Sleep(retryDelay)
				continue
			}
		}

		// Return immediately for non-pending statuses
		log.GetLogger().DebugF("aws: got certificate without validation records, status: %s", detail.Status)
		return cert, nil
	}

	return nil, fmt.Errorf("aws: timeout waiting for certificate validation records")
}

// hasValidValidationRecords checks if validation records are available
func hasValidValidationRecords(options []acmtypes.DomainValidation) bool {
	for _, option := range options {
		if option.ResourceRecord != nil &&
			aws.ToString(option.ResourceRecord.Name) != "" &&
			aws.ToString(option.ResourceRecord.Value) != "" {
			return true
		}
	}
	return false
}

// parseCertificateStatus converts AWS ACM status to internal enum
func parseCertificateStatus(status acmtypes.CertificateStatus) enums.CertificateStatusType {
	switch status {
	case acmtypes.CertificateStatusIssued:
		return enums.CertificateStatusTypeIssued
	case acmtypes.CertificateStatusInactive:
		return enums.CertificateStatusTypeInactive
	case acmtypes.CertificateStatusExpired:
		return enums.CertificateStatusTypeExpired
	case acmtypes.CertificateStatusFailed:
		return enums.CertificateStatusTypeFailed
	case acmtypes.CertificateStatusPendingValidation:
		return enums.CertificateStatusTypePendingValidation
	case acmtypes.CertificateStatusValidationTimedOut:
		return enums.CertificateStatusTypeValidationTimedOut
	case acmtypes.CertificateStatusRevoked:
		return enums.CertificateStatusTypeRevoked
	default:
		return enums.CertificateStatusTypePendingValidation
	}
}

// extractValidationRecords extracts CNAME validation records from domain validation options
func extractValidationRecords(options []acmtypes.DomainValidation) (cnameName, cnameValue *string) {
	for _, option := range options {
		if option.ResourceRecord != nil {
			name := aws.ToString(option.ResourceRecord.Name)
			value := aws.ToString(option.ResourceRecord.Value)
			if name != "" && value != "" {
				return aws.String(name), aws.String(value)
			}
		}
	}
	return nil, nil
}

// splitCertificateChain splits a PEM-encoded certificate string into certificate and chain
// AWS ACM requires the certificate and chain to be passed separately
func splitCertificateChain(certPEM string) (certificate string, chain string) {
	// Split by certificate boundaries
	const certBoundary = "-----END CERTIFICATE-----"
	parts := strings.Split(certPEM, certBoundary)

	if len(parts) <= 1 {
		// Only one certificate, no chain
		return strings.TrimSpace(certPEM), ""
	}

	// First certificate is the end-entity certificate
	certificate = parts[0] + certBoundary
	certificate = strings.TrimSpace(certificate)

	// Remaining certificates form the chain
	var chainBuilder strings.Builder
	for i := 1; i < len(parts); i++ {
		// Reconstruct the full certificate with boundary
		chainBuilder.WriteString(parts[i])
		chainBuilder.WriteString(certBoundary)
		chainBuilder.WriteString("\n")
	}

	chain = strings.TrimSpace(chainBuilder.String())
	return certificate, chain
}

// buildCertInfo builds CertInfo from AWS certificate description
func buildCertInfo(cert *acm.DescribeCertificateOutput) *sdk.CertInfo {
	detail := cert.Certificate
	notBefore := aws.ToTime(detail.NotBefore).Format("2006-01-02 15:04:05")
	notAfter := aws.ToTime(detail.NotAfter).Format("2006-01-02 15:04:05")

	cnameName, cnameValue := extractValidationRecords(detail.DomainValidationOptions)

	return &sdk.CertInfo{
		ID:                      detail.CertificateArn,
		Name:                    detail.DomainName,
		Comment:                 nil,
		Serial:                  detail.Serial,
		NotBefore:               &notBefore,
		NotAfter:                &notAfter,
		CommonName:              detail.DomainName,
		SubjectAlternativeNames: detail.SubjectAlternativeNames,
		CNAMEName:               cnameName,
		CNAMEValue:              cnameValue,
		CertificateStatus:       parseCertificateStatus(detail.Status),
	}
}

// listCertificates retrieves certificates with optional filtering
func (s *certService) listCertificates(ctx context.Context, statuses []acmtypes.CertificateStatus) ([]*sdk.CertInfo, error) {
	input := &acm.ListCertificatesInput{
		MaxItems: aws.Int32(100),
	}

	// Filter by statuses if provided
	if len(statuses) > 0 {
		// Note: ACM ListCertificates doesn't support status filtering directly
		// We'll filter the results after retrieval
	}

	log.GetLogger().DebugF("aws: listing certificates")

	var certInfos []*sdk.CertInfo
	paginator := acm.NewListCertificatesPaginator(s.client, input)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			log.GetLogger().ErrorF("aws: failed to list certificates: %s", err)
			return nil, fmt.Errorf("aws: failed to list certificates: %s", err)
		}

		for _, summary := range page.CertificateSummaryList {
			// Filter by status if needed
			if len(statuses) > 0 && !slices.Contains(statuses, summary.Status) {
				continue
			}

			// Get full certificate details
			if summary.CertificateArn != nil {
				certInfo, err := s.getCertInfoByArn(ctx, *summary.CertificateArn)
				if err != nil {
					log.GetLogger().WarnF("aws: failed to get certificate %s: %s", *summary.CertificateArn, err)
					continue
				}
				certInfos = append(certInfos, certInfo)
			}
		}
	}

	log.GetLogger().InfoF("aws: listed %d certificates", len(certInfos))
	return certInfos, nil
}

// getCertInfoByArn retrieves certificate info by ARN
func (s *certService) getCertInfoByArn(ctx context.Context, arn string) (*sdk.CertInfo, error) {
	log.GetLogger().DebugF("aws: getting certificate info, arn: %s", arn)
	cert, err := s.getCertificate(ctx, arn)
	if err != nil {
		return nil, err
	}
	return buildCertInfo(cert), nil
}
