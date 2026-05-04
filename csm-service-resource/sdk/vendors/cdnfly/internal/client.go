// Package internal provides HTTP client for CDNfly API.
package internal

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"csm-common/csm_cfg"

	sdkhttp "github.com/cloud-speed/csm-service-resource/sdk/http"
)

const (
	defaultTimeout = 30 * time.Second
)

// Client CDNfly HTTP 客户端
type Client struct {
	Endpoint    string
	ApiKey      string
	ApiSecret   string
	PackageID   int
	Client      *http.Client
	rateLimiter *sdkhttp.RateLimiter
}

// NewClient 创建新的 CDNfly 客户端（使用配置管理器的限流配置）
func NewClient(endpoint, apiKey, apiSecret string, packageID int) *Client {
	rateLimitConfig := csm_cfg.GetHTTPRateLimitConfig("cdnfly")

	return &Client{
		Endpoint:    strings.TrimSuffix(endpoint, "/"),
		ApiKey:      apiKey,
		ApiSecret:   apiSecret,
		PackageID:   packageID,
		rateLimiter: sdkhttp.NewRateLimiter(rateLimitConfig),
		Client: &http.Client{
			Timeout: defaultTimeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

// Request 通用请求结构
type Request struct {
	Method string
	URI    string
	Body   interface{}
}

// Do 执行 API 调用
func (c *Client) Do(ctx context.Context, req *Request) ([]byte, error) {
	// 限流控制
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, sdkhttp.WrapError(err, sdkhttp.ErrRateLimited, "rate limiter wait failed")
	}

	var reqBody io.Reader
	if req.Body != nil {
		bodyBytes, err := json.Marshal(req.Body)
		if err != nil {
			return nil, sdkhttp.WrapError(err, sdkhttp.ErrMarshalFailed, "failed to marshal request body")
		}
		reqBody = bytes.NewReader(bodyBytes)
	}

	fullURL := c.Endpoint + req.URI
	if !strings.HasPrefix(fullURL, "http://") {
		fullURL = "http://" + fullURL
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, fullURL, reqBody)
	if err != nil {
		return nil, sdkhttp.WrapError(err, sdkhttp.ErrUnknown, "failed to create request")
	}

	// 设置认证头
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	signature := c.generateSignature(req.Method, req.URI, timestamp, req.Body)

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Api-Key", c.ApiKey)
	httpReq.Header.Set("Api-Secret", c.ApiSecret)
	httpReq.Header.Set("Timestamp", timestamp)
	httpReq.Header.Set("Signature", signature)

	resp, err := c.Client.Do(httpReq)
	if err != nil {
		return nil, sdkhttp.WrapError(err, sdkhttp.ErrRequestFailed, "failed to execute request")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, sdkhttp.WrapError(err, sdkhttp.ErrUnmarshalFailed, "failed to read response body")
	}

	// 检查响应状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, sdkhttp.FromHTTPResponse(resp.StatusCode, body, req.Method, fullURL)
	}

	return body, nil
}

// generateSignature 生成 API 签名
func (c *Client) generateSignature(method, path, timestamp string, body interface{}) string {
	var bodyStr string
	if body != nil {
		data, _ := json.Marshal(body)
		bodyStr = string(data)
	}

	strToSign := method + "\n" + path + "\n" + timestamp + "\n" + bodyStr
	h := hmac.New(sha256.New, []byte(c.ApiSecret))
	h.Write([]byte(strToSign))
	return hex.EncodeToString(h.Sum(nil))
}

// Get 执行 GET 请求
func (c *Client) Get(ctx context.Context, path string, response any) error {
	resBytes, err := c.Do(ctx, &Request{
		Method: "GET",
		URI:    path,
	})
	if err != nil {
		return sdkhttp.WrapError(err, sdkhttp.ErrRequestFailed, "failed to execute request")
	}
	bodyReadError := json.Unmarshal(resBytes, &response)
	if bodyReadError != nil {
		return sdkhttp.WrapError(bodyReadError, sdkhttp.ErrUnmarshalFailed, "failed to unmarshal response body")
	}
	return err
}

// Post 执行 POST 请求
func (c *Client) Post(ctx context.Context, path string, body interface{}, response interface{}) error {
	resBytes, err := c.Do(ctx, &Request{
		Method: "POST",
		URI:    path,
		Body:   body,
	})
	if err != nil {
		return sdkhttp.WrapError(err, sdkhttp.ErrRequestFailed, "failed to execute request")
	}
	bodyReadError := json.Unmarshal(resBytes, &response)
	if bodyReadError != nil {
		return sdkhttp.WrapError(bodyReadError, sdkhttp.ErrUnmarshalFailed, "failed to unmarshal response body")
	}
	return err
}

// Put 执行 PUT 请求
func (c *Client) Put(ctx context.Context, path string, body interface{}, response interface{}) error {
	resBytes, err := c.Do(ctx, &Request{
		Method: "PUT",
		URI:    path,
		Body:   body,
	})
	if err != nil {
		return sdkhttp.WrapError(err, sdkhttp.ErrRequestFailed, "failed to execute request")
	}
	bodyReadError := json.Unmarshal(resBytes, &response)
	if bodyReadError != nil {
		return sdkhttp.WrapError(bodyReadError, sdkhttp.ErrUnmarshalFailed, "failed to unmarshal response body")
	}
	return err
}

// Delete 执行 DELETE 请求
func (c *Client) Delete(ctx context.Context, path string, response interface{}) error {
	resBytes, err := c.Do(ctx, &Request{
		Method: "DELETE",
		URI:    path,
	})
	if err != nil {
		return sdkhttp.WrapError(err, sdkhttp.ErrRequestFailed, "failed to execute request")
	}
	bodyReadError := json.Unmarshal(resBytes, &response)
	if bodyReadError != nil {
		return sdkhttp.WrapError(bodyReadError, sdkhttp.ErrUnmarshalFailed, "failed to unmarshal response body")
	}
	return err
}

// GetRateLimiter 获取限流器
func (c *Client) GetRateLimiter() *sdkhttp.RateLimiter {
	return c.rateLimiter
}

// UpdateRateLimitConfig 动态更新限流配置
func (c *Client) UpdateRateLimitConfig(config sdkhttp.RateLimiterConfig) {
	if c.rateLimiter != nil {
		c.rateLimiter.UpdateConfig(config)
	}
}
