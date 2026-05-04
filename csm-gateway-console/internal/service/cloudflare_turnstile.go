package service

import (
	"context"
	"csm-common/errorx"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"csm-common/csm_cfg"
	"csm-common/log"

	"github.com/cloud-speed/csm-gateway-console/internal/dto"
	"go.uber.org/zap"
)

const (
	// DefaultVerifyURL Cloudflare Turnstile 默认验证地址
	DefaultVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	// DefaultTimeout HTTP 请求超时时间
	DefaultTimeout = 10 * time.Second
)

// TurnstileService Cloudflare Turnstile 验证服务
type TurnstileService struct {
	secret string
	client *http.Client
}

// NewTurnstileService 创建 Turnstile 服务实例
// 从配置文件中读取配置，如果缺失则返回错误
func NewTurnstileService() (*TurnstileService, error) {
	cfg := csm_cfg.GetConfig()
	secret := cfg.Turnstile.Secret
	if secret == "" {
		return nil, errorx.New(errorx.CodeInternalError, "turnstile secret key is not configured")
	}

	verifyURL := cfg.Turnstile.VerifyUrl
	if verifyURL == "" {
		verifyURL = DefaultVerifyURL
	}

	return &TurnstileService{
		secret: secret,
		client: &http.Client{
			Timeout: DefaultTimeout,
		},
	}, nil
}

// Close 关闭服务（释放 HTTP 客户端连接池）
func (t *TurnstileService) Close() error {
	if t.client != nil {
		t.client.CloseIdleConnections()
	}
	return nil
}

// VerifyTurnstile 向 Cloudflare 发起二次校验
// responseToken: 前端传回来的 cf-turnstile-response
// remoteIP: 用户 IP（可选，用于增强安全性）
func (t *TurnstileService) VerifyTurnstile(responseToken string, remoteIP ...string) (*dto.VerifyResult, error) {
	if responseToken == "" {
		return nil, fmt.Errorf("response token is required")
	}

	// 构建验证请求
	data := url.Values{}
	data.Set("secret", t.secret)
	data.Set("response", responseToken)

	// 添加用户 IP（增强安全性）
	if len(remoteIP) > 0 && remoteIP[0] != "" {
		data.Set("remoteip", remoteIP[0])
	}

	// 发起验证请求
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, DefaultVerifyURL, strings.NewReader(data.Encode()))
	if err != nil {
		log.GetLogger().Error("Failed to create turnstile request", zap.Error(err))
		return nil, fmt.Errorf("failed to create turnstile request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := t.client.Do(req)
	if err != nil {
		log.GetLogger().Error("Failed to verify turnstile token",
			zap.Error(err),
			zap.String("verify_url", DefaultVerifyURL))
		return nil, fmt.Errorf("failed to verify turnstile token: %w", err)
	}
	body := resp.Body

	defer body.Close()

	str, err := io.ReadAll(resp.Body)
	if err != nil {
		log.GetLogger().Error("Failed to read turnstile response", zap.Error(err))
		return nil, fmt.Errorf("failed to read turnstile response: %w", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		log.GetLogger().Error("Turnstile verification returned non-200 status",
			zap.Int("status_code", resp.StatusCode))
		return nil, fmt.Errorf("turnstile verification failed with status: %d", resp.StatusCode)
	}

	// 解析响应
	var cfResp dto.TurnstileResponse
	err = json.Unmarshal(str, &cfResp)
	if err != nil {
		log.GetLogger().Error("Failed to parse turnstile response", zap.Error(err))
		return nil, fmt.Errorf("failed to parse turnstile response: %w", err)
	}

	// 记录验证结果
	result := &dto.VerifyResult{
		Success:    cfResp.Success,
		ErrorCodes: cfResp.ErrorCodes,
		Hostname:   cfResp.Hostname,
		Timestamp:  cfResp.ChallengeTS,
	}

	if !cfResp.Success {
		log.GetLogger().Warn("Turnstile verification failed",
			zap.Strings("error_codes", cfResp.ErrorCodes),
			zap.String("hostname", cfResp.Hostname))
		return result, nil
	}

	log.GetLogger().Debug("Turnstile verification succeeded",
		zap.String("hostname", cfResp.Hostname),
		zap.Time("challenge_ts", cfResp.ChallengeTS))

	return result, nil
}
