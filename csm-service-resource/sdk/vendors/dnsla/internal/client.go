// Package internal provides HTTP client for DNSLA API.
package internal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"csm-common/csm_cfg"

	sdkhttp "github.com/cloud-speed/csm-service-resource/sdk/http"
)

const (
	defaultTimeout = 30 * time.Second
	endpoint       = "https://api.dns.la"
)

// Client DNSLA HTTP 客户端
type Client struct {
	ApiID       string
	APISecret   string
	rateLimiter *sdkhttp.RateLimiter
	Client      *http.Client
}

// NewClient 创建新的 DNSLA 客户端（使用配置管理器的限流配置）
func NewClient(apiID, apiSecret string) *Client {
	rateLimitConfig := csm_cfg.GetHTTPRateLimitConfig("dnsla")

	return &Client{
		ApiID:       apiID,
		APISecret:   apiSecret,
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

	url := endpoint + req.URI

	var reqBody io.Reader
	if req.Body != nil && (req.Method == "POST" || req.Method == "PUT" || req.Method == "PATCH") {
		bodyBytes, err := json.Marshal(req.Body)
		if err != nil {
			return nil, sdkhttp.WrapError(err, sdkhttp.ErrMarshalFailed, "failed to marshal request body")
		}
		reqBody = strings.NewReader(string(bodyBytes))
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.Method, url, reqBody)
	if err != nil {
		return nil, sdkhttp.WrapError(err, sdkhttp.ErrUnknown, "failed to create request")
	}

	// 设置 Basic Auth
	auth := c.authorization()
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("x-cnc-auth-method", "AKSK")
	httpReq.Header.Set("Authorization", auth)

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
		return nil, sdkhttp.FromHTTPResponse(resp.StatusCode, body, req.Method, url)
	}

	return body, nil
}

// authorization 生成 Basic Auth 头
func (c *Client) authorization() string {
	str := c.ApiID + ":" + c.APISecret
	token := base64.StdEncoding.EncodeToString([]byte(str))
	return "Basic " + token
}

// Get 执行 GET 请求
func (c *Client) Get(ctx context.Context, path string, response interface{}) error {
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
