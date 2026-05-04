package cdnetworks

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"strconv"
	"time"

	"github.com/cloud-speed/csm-service-resource/sdk"
	"github.com/cloud-speed/csm-service-resource/sdk/vendors/cdnetworks/internal"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident  sdk.CertIdent
	client *internal.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Cert.Upload - name: %s", cert.Name)

	// 验证必填参数
	if cert.Name == "" {
		return nil, fmt.Errorf("certificate name is required")
	}
	if cert.Certificate == "" {
		return nil, fmt.Errorf("certificate content is required")
	}

	// 构建上传请求
	uploadReq := &internal.CreateCertificateV2Request{
		Name:        &cert.Name,
		Certificate: &cert.Certificate,
		PrivateKey:  &cert.PrivateKey,
		Comment:     &cert.Comment,
	}

	// 如果有 CsrId，转换为 int
	if cert.CsrId != "" {
		csrId, err := strconv.Atoi(cert.CsrId)
		if err == nil {
			uploadReq.CsrId = &csrId
		}
	}

	// 发送 API 请求：POST /api/certificate
	response := &internal.CreateCertificateV2Response{}
	location, err := s.client.PostAndGetLocation(ctx, "/api/certificate", uploadReq, response)
	if err != nil {
		return nil, s.buildErrorFromStruct(response.Code, response.Message, "failed to upload certificate")
	}

	// 从 location 中提取证书 ID
	cId, err := utils.ExtractIDFromURL(location)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to extract id from url: %w", err)
	}

	s.ident.ID = fmt.Sprintf("%d", cId)
	log.GetLogger().InfoF("[CDNetworks] Cert.Upload success - id: %s", s.ident.ID)
	return s.Get(ctx)
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Cert.Update - id: %s, name: %s", s.ident.ID, cert.Name)

	if s.ident.ID == "" {
		return nil, fmt.Errorf("certificate ID is required for update")
	}

	if cert.Name == "" {
		return nil, fmt.Errorf("certificate name is required")
	}

	updateReq := internal.CertificateRequest{
		Name:        cert.Name,
		Certificate: cert.Certificate,
		PrivateKey:  cert.PrivateKey,
		CsrId:       cert.CsrId,
		Comment:     cert.Comment,
	}

	uri := fmt.Sprintf("/api/certificate/%s", s.ident.ID)
	response := map[string]string{}

	_, err := s.client.Put(ctx, uri, updateReq, &response)
	if err != nil {
		return nil, s.buildError(response, "failed to update certificate")
	}

	log.GetLogger().InfoF("[CDNetworks] Cert.Update success - id: %s", s.ident.ID)
	return s.Get(ctx)
}

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Cert.Get - id: %s", s.ident.ID)

	id := s.ident.ID
	type responseStruct struct {
		Code    *string       `json:"code"`
		Message *string       `json:"message"`
		Data    *sdk.CertInfo `json:"data"`
	}
	var res = &responseStruct{}
	_, err := s.client.Get(ctx, "/api/certificate/"+id, res)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to get certificate: %w", err)
	}

	if res.Code != nil && *res.Code != "0" {
		msg := "failed to get certificate"
		if res.Message != nil {
			msg = *res.Message
		}
		return nil, fmt.Errorf("cdnetworks: code=%s, message=%s", *res.Code, msg)
	}

	data := res.Data
	if data == nil {
		return nil, fmt.Errorf("certificate not found")
	}

	var status enums.CertificateStatusType
	parse, err := time.Parse("2006-01-02 15:04:05", *data.NotAfter)
	if err == nil {
		parse = time.Now()
	}
	status = enums.CertificateStatusTypeExpired
	if parse.After(time.Now()) {
		status = enums.CertificateStatusTypeIssued
	} else {
		status = enums.CertificateStatusTypeExpired
	}
	data.CertificateStatus = status

	log.GetLogger().InfoF("[CDNetworks] Cert.Get success - id: %s", id)
	return data, nil
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[CDNetworks] Cert.Delete - id: %s", s.ident.ID)

	id := s.ident.ID
	response := internal.GenericResponse[string]{}
	_, err := s.client.Delete(ctx, "/api/certificate/"+id, response)
	if err != nil {
		msg := err.Error()
		if response.Message != nil && *response.Message != "" {
			msg = *response.Message
		}
		return fmt.Errorf("cdnetworks: failed to delete certificate: %s", msg)
	}

	if response.Code != nil {
		msg := "failed to delete certificate"
		if response.Message != nil {
			msg = *response.Message
		}
		return fmt.Errorf("cdnetworks: code=%d, message=%s", *response.Code, msg)
	}

	log.GetLogger().InfoF("[CDNetworks] Cert.Delete success - id: %s", id)
	return nil
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Cert.List - listing certificates")

	response := &internal.QueryCertificateListResponse{}
	_, err := s.client.Get(ctx, "/api/ssl/certificate", response)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to list certificates: %w", err)
	}

	certs := make([]*sdk.CertInfo, 0)
	for _, cert := range response.SslCertificates {
		status := enums.CertificateStatusTypeIssued
		if cert.CertificateValidityTo != nil {
			parse, err := time.Parse("2006-01-02 15:04:05", *cert.CertificateValidityTo)
			if err == nil && time.Now().After(parse) {
				status = enums.CertificateStatusTypeExpired
			}
		}

		certs = append(certs, &sdk.CertInfo{
			ID:                      cert.CertificateId,
			Name:                    cert.Name,
			Comment:                 cert.Comment,
			NotBefore:               cert.CertificateValidityFrom,
			NotAfter:                cert.CertificateValidityTo,
			CommonName:              &cert.DnsNames[0],
			SubjectAlternativeNames: cert.DnsNames,
			Issuer:                  cert.CertificateIssuer,
			CertificateStatus:       status,
		})
	}

	log.GetLogger().InfoF("[CDNetworks] Cert.List success - count: %d", len(certs))
	return certs, nil
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[CDNetworks] Cert.Apply - name: %s", s.ident.Name)

	domain := s.ident.Name
	if domain == "" {
		return nil, fmt.Errorf("cdnetworks: domain name is required for certificate application")
	}

	certificateBrand := sdk.GetOptionValueOrDefault(opts, "certificateBrand", "LE")
	certificateSpec := sdk.GetOptionValueOrDefault(opts, "certificateSpec", "LetsEncryptDVFree")
	validateMethod := sdk.GetOptionValueOrDefault(opts, "validateMethod", "DNS")

	validityDays := 90
	request := &internal.CreateCertificateApplicationOrderRequest{
		CertificateName:  &domain,
		Description:      sdk.StringToPointer("Auto applied certificate for " + domain),
		AutoRenew:        sdk.StringToPointer("false"),
		CertificateBrand: &certificateBrand,
		CertificateSpec:  &certificateSpec,
		CertificateType:  sdk.StringToPointer("DV"),
		Algorithm:        sdk.StringToPointer("RSA2048"),
		AutoValidate:     sdk.StringToPointer("true"),
		ValidateMethod:   &validateMethod,
		AutoDeploy:       sdk.StringToPointer("true"),
		ValidityDays:     &validityDays,
		IdentificationInfo: &internal.CreateCertificateApplicationOrderRequestIdentificationInfo{
			Country:                 sdk.StringToPointer("CN"),
			CommonName:              &domain,
			SubjectAlternativeNames: []*string{&domain},
		},
	}

	if email := sdk.GetOptionValue(opts, "email"); email != "" {
		request.IdentificationInfo.Email = &email
	}

	if validateMethod == "DNS" {
		if code := sdk.GetOptionValue(opts, "dnsProviderCode"); code != "" {
			if apiAccess := sdk.GetOptionValue(opts, "dnsApiAccess"); apiAccess != "" {
				request.DnsProviderInfos = []*internal.CreateCertificateApplicationOrderRequestDnsProviderInfos{
					{
						Domain:          &domain,
						DnsProviderCode: &code,
						DnsApiAccess:    &apiAccess,
					},
				}
			}
		}
	}

	response := &internal.CreateCertificateApplicationOrderResponse{}
	_, err := s.client.Post(ctx, "/api/ssl/certificate/apply/order", request, response)
	if err != nil {
		return nil, fmt.Errorf("cdnetworks: failed to apply certificate: %w", err)
	}

	if response.Code == nil || *response.Code != "0" {
		msg := "failed to apply certificate"
		if response.Message != nil {
			msg = *response.Message
		}
		return nil, fmt.Errorf("cdnetworks: code=%v, message=%s", response.Code, msg)
	}

	log.GetLogger().InfoF("[CDNetworks] Cert.Apply success - order_id: %s, name: %s", *response.Data.OrderId, domain)

	return &sdk.CertInfo{
		Name:                    &domain,
		CertType:                enums.CertificateTypeApply,
		OrderID:                 response.Data.OrderId,
		Comment:                 sdk.StringToPointer("Applied via API"),
		CommonName:              &domain,
		SubjectAlternativeNames: []string{domain},
		CertificateStatus:       enums.CertificateStatusTypePendingValidation,
	}, nil
}

// buildError 构建统一错误响应
func (s *certService) buildError(response map[string]string, defaultMsg string) error {
	if response == nil {
		return fmt.Errorf("cdnetworks: %s", defaultMsg)
	}

	code := response["code"]
	msg := response["message"]

	if code == "" && msg == "" {
		return fmt.Errorf("cdnetworks: %s", defaultMsg)
	}

	if msg == "" {
		msg = defaultMsg
	}

	return fmt.Errorf("cdnetworks: code: %s, message: %s", code, msg)
}

// buildErrorFromStruct 从结构体响应构建错误（用于 CreateCertificateV2Response 等）
func (s *certService) buildErrorFromStruct(code *string, message *string, defaultMsg string) error {
	codeStr := ""
	if code != nil {
		codeStr = *code
	}
	msg := ""
	if message != nil {
		msg = *message
	}

	if codeStr == "" && msg == "" {
		return fmt.Errorf("cdnetworks: %s", defaultMsg)
	}

	if msg == "" {
		msg = defaultMsg
	}

	return fmt.Errorf("cdnetworks: code: %s, message: %s", codeStr, msg)
}
