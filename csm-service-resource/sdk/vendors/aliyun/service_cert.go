package aliyun

import (
	"context"
	"csm-common/enums"
	"csm-common/log"
	"csm-common/utils"
	"fmt"
	"strconv"
	"strings"

	cas20200407 "github.com/alibabacloud-go/cas-20200407/v3/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// Cert Service 实现
// ============================================================================

type certService struct {
	ident     sdk.CertIdent
	casClient *cas20200407.Client
}

func (s *certService) Upload(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Cert.Upload - id: %s, name: %s", s.ident.ID, s.ident.Name)

	// TODO: 使用 UploadUserCertificate API 上传证书
	// 需要证书名称、证书内容和私钥

	return nil, fmt.Errorf("Cert.Upload not implemented")
}

func (s *certService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	id := s.ident.ID
	log.GetLogger().InfoF("[Aliyun] Cert.Get - id: %s, name: %s", id, s.ident.Name)

	if id == "" {
		return nil, fmt.Errorf("aliyun: certificate ID cannot be empty")
	}

	client := s.casClient

	var certInfo *sdk.CertInfo
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		certId, parseErr := parseCertIdToInt64(id)
		if parseErr != nil {
			return fmt.Errorf("aliyun: invalid certificate ID format: %v", parseErr)
		}

		req := &cas20200407.GetUserCertificateDetailRequest{
			CertId: tea.Int64(certId),
		}

		runtime := &util.RuntimeOptions{}

		resp, _err := client.GetUserCertificateDetailWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}
		var status enums.CertificateStatusType
		if *body.Expired {
			status = enums.CertificateStatusTypeExpired
		} else {
			status = enums.CertificateStatusTypeIssued
		}
		// 解析证书信息
		certInfo = &sdk.CertInfo{
			ID:                &id,
			Name:              body.Name,
			Serial:            body.SerialNo,
			NotBefore:         body.StartDate,
			NotAfter:          body.EndDate,
			CommonName:        body.Common,
			CNAMEName:         nil,
			CNAMEValue:        nil,
			CertificateStatus: status,
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] Cert.Get failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] Cert.Get success - name: %s, status: %s", *certInfo.CommonName, string(certInfo.CertificateStatus))
	return certInfo, nil
}

func (s *certService) Update(ctx context.Context, cert *sdk.CertificateRequest, opts ...sdk.Option) (*sdk.CertInfo, error) {
	//TODO implement me
	panic("implement me")
}

func (s *certService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] Cert.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	if s.ident.ID == "" {
		return fmt.Errorf("aliyun: certificate ID cannot be empty")
	}

	client := s.casClient

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		certId, parseErr := parseCertIdToInt64(s.ident.ID)
		if parseErr != nil {
			return fmt.Errorf("aliyun: invalid certificate ID format: %v", parseErr)
		}

		req := &cas20200407.DeleteUserCertificateRequest{
			CertId: tea.Int64(certId),
		}

		runtime := &util.RuntimeOptions{}

		_, _err := client.DeleteUserCertificateWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] Cert.Delete failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] Cert.Delete success - id: %s", s.ident.ID)
	return nil
}

func (s *certService) List(ctx context.Context, opts ...sdk.Option) ([]*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Cert.List - id: %s, name: %s", s.ident.ID, s.ident.Name)

	client := s.casClient

	var certs []*sdk.CertInfo
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		req := &cas20200407.ListUserCertificateOrderRequest{
			CurrentPage: tea.Int64(1),
			ShowSize:    tea.Int64(50),
			OrderType:   tea.String("CERT"), // 查询证书（不是订单）
		}

		runtime := &util.RuntimeOptions{}

		resp, _err := client.ListUserCertificateOrderWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		// 解析证书列表
		if body.CertificateOrderList != nil && len(body.CertificateOrderList) > 0 {
			for _, item := range body.CertificateOrderList {
				if item != nil && item.CertificateId != nil {
					var status enums.CertificateStatusType
					if *item.Expired {
						status = enums.CertificateStatusTypeExpired
					} else {
						status = enums.CertificateStatusTypeIssued
					}
					certs = append(certs, &sdk.CertInfo{
						ID:                utils.StringToPointer(strconv.FormatInt(*item.CertificateId, 10)),
						Name:              item.Name,
						Serial:            item.SerialNo,
						NotBefore:         item.StartDate,
						NotAfter:          item.EndDate,
						CommonName:        item.CommonName,
						CNAMEName:         nil,
						CNAMEValue:        nil,
						CertificateStatus: status,
					})
				}
			}
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] Cert.List failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] Cert.List success - count: %d", len(certs))
	return certs, nil
}

func (s *certService) Apply(ctx context.Context, opts ...sdk.Option) (*sdk.CertInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Cert.Apply - id: %s, name: %s", s.ident.ID, s.ident.Name)

	domain := s.ident.Name
	client := s.casClient

	if domain == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 从 opts 中取出申请人信息
	email := sdk.GetOptionValue(opts, "email")
	phone := sdk.GetOptionValue(opts, "phone")
	userName := sdk.GetOptionValue(opts, "userName")
	productCode := sdk.GetOptionValueOrDefault(opts, "productCode", "symantec-free-1-free")
	validateType := sdk.GetOptionValueOrDefault(opts, "validateType", "DNS")

	var orderId string
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		// 创建免费证书申请
		req := &cas20200407.CreateCertificateRequestRequest{
			Domain:       tea.String(domain),
			Email:        tea.String(email),        // 示例邮箱
			Phone:        tea.String(phone),        // 示例手机号
			ProductCode:  tea.String(productCode),  // 免费证书
			Username:     tea.String(userName),     // 申请人姓名
			ValidateType: tea.String(validateType), // DNS 验证方式
		}

		runtime := &util.RuntimeOptions{}

		resp, _err := client.CreateCertificateRequestWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		orderId = fmt.Sprintf("%d", tea.Int64Value(body.OrderId))

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] Cert.Apply failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] Cert.Apply success - order_id: %s, name: %s", orderId, domain)

	// 返回证书信息
	return &sdk.CertInfo{
		ID:                      nil,
		CertType:                enums.CertificateTypeApply,
		OrderID:                 utils.StringToPointer(orderId),
		Name:                    &domain,
		Comment:                 utils.StringToPointer("Apply for a free certificate"),
		CommonName:              &domain,
		SubjectAlternativeNames: strings.Split(domain, ""),
		CertificateStatus:       enums.CertificateStatusTypePendingValidation,
	}, nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// parseCertIdToInt64 解析证书 ID 为 int64
func parseCertIdToInt64(certId string) (int64, error) {
	if certId == "" {
		return 0, fmt.Errorf("empty certificate ID")
	}

	// 尝试直接转换为 int64
	var id int64
	_, err := fmt.Sscanf(certId, "%d", &id)
	if err != nil {
		return 0, err
	}

	return id, nil
}
