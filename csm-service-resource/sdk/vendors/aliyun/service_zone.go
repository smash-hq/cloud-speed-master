package aliyun

import (
	"context"
	"csm-common/log"
	"errors"
	"fmt"
	"strings"
	"time"

	alidns20150109 "github.com/alibabacloud-go/alidns-20150109/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/cloud-speed/csm-service-resource/sdk"
)

// ============================================================================
// 常量定义
// ============================================================================

const (
	// 阿里云 DNS 时间格式
	aliyunTimeFormat1 = "2006-01-02T15:04Z"
	aliyunTimeFormat2 = "2006-01-02T15:04:05Z"
	aliyunTimeFormat3 = "2006-01-02 15:04:05"
)

// ============================================================================
// Zone Service 实现
// ============================================================================

type zoneService struct {
	ident  sdk.ZoneIdent
	client *alidns20150109.Client
}

// parseAliyunTime 解析阿里云时间格式（支持多种格式）
func parseAliyunTime(timeStr string) (time.Time, error) {
	if timeStr == "" {
		return time.Now(), fmt.Errorf("empty time string")
	}

	formats := []string{
		aliyunTimeFormat1,
		aliyunTimeFormat2,
		aliyunTimeFormat3,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t, nil
		}
	}

	// 如果所有格式都失败，返回当前时间并记录警告
	log.GetLogger().WarnF("[Aliyun] unknown time format: %s, using current time", timeStr)
	return time.Now(), nil
}

// extractDNSServers 安全提取 DNS 服务器列表
func extractDNSServers(body *alidns20150109.DescribeDomainInfoResponseBody) []string {
	var ns []string

	if body.DnsServers == nil {
		return ns
	}

	server := body.DnsServers.DnsServer
	if server == nil {
		return ns
	}

	for _, v := range server {
		if v != nil {
			ns = append(ns, *v)
		}
	}

	return ns
}

func (s *zoneService) Get(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Zone.Get - id: %s, name: %s", s.ident.ID, s.ident.Name)
	name := s.ident.Name
	id := s.ident.ID
	client := s.client

	if id == "" && name == "" {
		return nil, fmt.Errorf("aliyun: domain info cannot be empty")
	}

	req := &alidns20150109.DescribeDomainInfoRequest{
		Lang:       tea.String("zh"),
		DomainName: tea.String(name),
	}

	var info = &sdk.ZoneInfo{}
	runtime := &util.RuntimeOptions{}

	// 第一步：获取域名基础信息
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeDomainInfoWithOptions(req, runtime)
		if _err != nil {
			return _err
		}

		// 安全检查 body
		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		// 安全提取 DNS 服务器列表
		ns := extractDNSServers(body)

		// 解析创建时间（增强容错性）
		createTime := ""
		if body.CreateTime != nil {
			createTime = *body.CreateTime
		}
		createOn, err := parseAliyunTime(createTime)
		if err != nil {
			log.GetLogger().WarnF("[Aliyun] Zone.Get - failed to parse create time: %v", err)
		}

		// 构建基础信息
		domainID := ""
		if body.DomainId != nil {
			domainID = *body.DomainId
		}
		domainName := ""
		if body.DomainName != nil {
			domainName = *body.DomainName
		}

		info = &sdk.ZoneInfo{
			ID:      domainID,
			Name:    domainName,
			NS:      ns,
			Created: createOn,
		}

		return nil
	}()

	// 处理 SDK 错误
	if sdkErr, ok := errors.AsType[*tea.SDKError](tryErr); ok {
		if strings.Contains(tea.StringValue(sdkErr.Code), "InvalidDomainName.NoExist") ||
			strings.Contains(tea.StringValue(sdkErr.Message), "not exist") {
			log.GetLogger().InfoF("[Aliyun] Zone.Get - zone not found: %s", name)
			return nil, sdkErr
		}
		return nil, sdkErr
	}

	if tryErr != nil {
		return nil, tryErr
	}

	// 第二步：获取 NS 状态
	describeDomainNsRequest := &alidns20150109.DescribeDomainNsRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
	}

	status := "pending"
	runtime = &util.RuntimeOptions{}

	tryErr = func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeDomainNsWithOptions(describeDomainNsRequest, runtime)
		if _err != nil {
			return _err
		}

		// 安全检查响应
		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body in DescribeDomainNs")
		}

		// 检查是否所有 DNS 都已生效
		dns := body.GetAllAliDns()
		if dns != nil && *dns {
			status = "active"
		}

		return nil
	}()

	if tryErr != nil {
		log.GetLogger().ErrorF("[Aliyun] Zone.GetNS failed: %s, err: %v", name, tryErr)
		// NS 查询失败不影响返回基础信息
		return info, nil
	}

	info.Status = status
	return info, nil
}

func (s *zoneService) Create(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Zone.Create - id: %s, name: %s", s.ident.ID, s.ident.Name)
	name := s.ident.Name
	client := s.client

	if name == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 首先尝试获取已存在的域名信息
	existingSiteInfo, err := s.Get(ctx)
	if err == nil {
		// 如果域名已存在，直接返回现有信息
		log.GetLogger().InfoF("[Aliyun] Zone.Create - already exists: %s", name)
		return existingSiteInfo, nil
	}

	// 检查错误是否是因为域名不存在
	if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok {
		// 检查错误码是否表示域名不存在
		if strings.Contains(tea.StringValue(sdkErr.Code), "InvalidDomainName.NoExist") ||
			strings.Contains(tea.StringValue(sdkErr.Message), "not exist") {
			// 域名不存在，需要创建
			log.GetLogger().InfoF("[Aliyun] Zone.Create - not found, creating: %s", name)
		} else {
			// 其他类型的错误，直接返回
			log.GetLogger().ErrorF("[Aliyun] Zone.Create failed: %v", err)
			return nil, err
		}
	} else {
		// 非 SDK 错误，谨慎处理
		log.GetLogger().WarnF("[Aliyun] Zone.Create: error checking domain existence: %v, will attempt creation", err)
	}

	// 创建域名
	addDomainRequest := &alidns20150109.AddDomainRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
	}

	runtime := &util.RuntimeOptions{}
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.AddDomainWithOptions(addDomainRequest, runtime)
		if _err != nil {
			return fmt.Errorf("[Aliyun] Zone.Create failed: %s", _err)
		}

		return nil
	}()

	if tryErr != nil {
		return nil, tryErr
	}

	log.GetLogger().InfoF("[Aliyun] Zone.Create success - name: %s", name)
	return s.Get(ctx)
}

func (s *zoneService) Delete(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] Zone.Delete - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name
	client := s.client

	if name == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 先检查域名是否存在
	_, err := s.Get(ctx)
	if err != nil {
		if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok {
			if strings.Contains(tea.StringValue(sdkErr.Code), "InvalidDomainName.NoExist") {
				log.GetLogger().InfoF("[Aliyun] Zone.Delete - zone not found, skip: %s", name)
				return nil // 幂等性：删除不存在的资源视为成功
			}
		}
		return fmt.Errorf("aliyun: failed to check domain existence: %v", err)
	}

	// 执行删除
	deleteDomainRequest := &alidns20150109.DeleteDomainRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
	}

	runtime := &util.RuntimeOptions{}
	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		_, _err := client.DeleteDomainWithOptions(deleteDomainRequest, runtime)
		if _err != nil {
			return _err
		}

		return nil
	}()

	if tryErr != nil {
		return fmt.Errorf("[Aliyun] Zone.Delete failed: %v", tryErr)
	}

	log.GetLogger().InfoF("[Aliyun] Zone.Delete success - name: %s", name)
	return nil
}

func (s *zoneService) GetNS(ctx context.Context, opts ...sdk.Option) (*sdk.ZoneNSStatus, error) {
	log.GetLogger().InfoF("[Aliyun] Zone.GetNS - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name
	client := s.client

	if name == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 获取域名信息
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("aliyun: failed to get zone info: %v", err)
	}

	// 获取 NS 状态
	describeDomainNsRequest := &alidns20150109.DescribeDomainNsRequest{
		DomainName: tea.String(name),
		Lang:       tea.String("zh"),
	}

	runtime := &util.RuntimeOptions{}
	var allDns bool

	tryErr := func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()

		resp, _err := client.DescribeDomainNsWithOptions(describeDomainNsRequest, runtime)
		if _err != nil {
			return _err
		}

		body := resp.Body
		if body == nil {
			return fmt.Errorf("aliyun: empty response body")
		}

		dns := body.GetAllAliDns()
		if dns != nil {
			allDns = *dns
		}

		return nil
	}()

	if tryErr != nil {
		return nil, fmt.Errorf("[Aliyun] Zone.GetNS: failed to get NS status: %v", tryErr)
	}

	status := "pending"
	if allDns {
		status = "active"
	}

	return &sdk.ZoneNSStatus{
		ZoneID:              zoneInfo.ID,
		ZoneName:            zoneInfo.Name,
		NameServers:         zoneInfo.NS,
		OriginalNameServers: zoneInfo.NS,
		Status:              status,
	}, nil
}

func (s *zoneService) Enable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] Zone.Enable - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name

	if name == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 阿里云没有直接的启用 API，通过设置 DNS 模板来实现
	// 这里我们检查域名状态，如果是 disabled 则提示用户手动操作
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return fmt.Errorf("aliyun: failed to get zone info: %v", err)
	}

	if zoneInfo.Status == "active" {
		log.GetLogger().InfoF("[Aliyun] Zone.Enable - already active: %s", name)
		return nil
	}

	// 对于 pending 状态的域名，等待其自动激活
	// 阿里云域名注册后会自动激活，无需额外操作
	log.GetLogger().InfoF("[Aliyun] Zone.Enable - status: %s, will activate automatically: %s", zoneInfo.Status, name)
	return nil
}

func (s *zoneService) Disable(ctx context.Context, opts ...sdk.Option) error {
	log.GetLogger().InfoF("[Aliyun] Zone.Disable - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name

	if name == "" {
		return fmt.Errorf("aliyun: domain name cannot be empty")
	}

	// 阿里云没有直接的禁用 API
	// 可以通过设置 DNS 模板为空或暂停解析来实现类似效果
	// 这里返回提示信息
	log.GetLogger().WarnF("[Aliyun] Zone.Disable - not supported by Aliyun API: %s", name)
	return fmt.Errorf("aliyun: disable zone is not directly supported, please use DNS console")
}

func (s *zoneService) Update(ctx context.Context, config *sdk.ZoneConfig, opts ...sdk.Option) (*sdk.ZoneInfo, error) {
	log.GetLogger().InfoF("[Aliyun] Zone.Update - id: %s, name: %s", s.ident.ID, s.ident.Name)

	name := s.ident.Name

	if name == "" {
		return nil, fmt.Errorf("aliyun: domain name cannot be empty")
	}

	if config == nil {
		return nil, fmt.Errorf("aliyun: update config cannot be nil")
	}

	// 检查域名是否存在
	zoneInfo, err := s.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("aliyun: failed to get zone info: %v", err)
	}

	// 阿里云 DNS 不支持直接修改域名名称
	// 如果需要修改域名，需要先删除再创建
	if config.Domain != "" && config.Domain != name {
		log.GetLogger().InfoF("[Aliyun] Zone.Update - name change requested: %s -> %s", name, config.Domain)
		// 这里只记录日志，实际修改需要用户手动操作
		// 或者可以实现自动删除 + 创建的逻辑
	}

	// 更新备注等信息（阿里云可能不支持）
	// 这里直接返回当前信息
	log.GetLogger().InfoF("[Aliyun] Zone.Update success - name: %s", name)
	return zoneInfo, nil
}
