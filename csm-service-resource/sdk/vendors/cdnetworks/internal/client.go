// Package internal provides HTTP client for CDNetworks API.
package internal

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"csm-common/csm_cfg"

	sdkhttp "github.com/cloud-speed/csm-service-resource/sdk/http"
)

const (
	defaultTimeout       = 30 * time.Second
	endpoint             = "api.cdnetworks.com"
	headSignAlgorithm    = "CA-HMAC-SHA256"
	defaultSignedHeaders = "content-type;host"
)

// Client CDNetworks HTTP 客户端
type Client struct {
	AccessKey   string
	SecretKey   string
	ContractID  string
	ItemID      string
	rateLimiter *sdkhttp.RateLimiter
	Client      *http.Client
}

// NewClient 创建新的 CDNetworks 客户端（使用配置管理器的限流配置）
func NewClient(accessKey, secretKey, contractID, itemID string) *Client {
	rateLimitConfig := csm_cfg.GetHTTPRateLimitConfig("cdnetworks")

	return &Client{
		AccessKey:   accessKey,
		SecretKey:   secretKey,
		ContractID:  contractID,
		ItemID:      itemID,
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
	Method        string
	URI           string
	Body          interface{}
	CustomHeaders map[string]string
}

// Do 执行 API 调用
func (c *Client) Do(ctx context.Context, req *Request, response interface{}, headerKey string) (string, error) {
	// 限流控制
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return "", sdkhttp.WrapError(err, sdkhttp.ErrRateLimited, "rate limiter wait failed")
	}

	method := req.Method
	var requestMsg = transferRequestMsg(req.URI, method, defaultSignedHeaders)
	requestBody := req.Body

	// 处理请求体
	if method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE" {
		if requestBody != nil {
			bodyStr, err := json.Marshal(requestBody)
			if err != nil {
				return "", fmt.Errorf("cdnetworks: json.Marshal error: %v", err)
			}
			requestMsg.Body = string(bodyStr)
		}
	}

	// 设置请求头
	timeStamp := getCurrentTimeSeconds()
	requestMsg.Headers[HeadSignTimeStamp] = timeStamp
	requestMsg.Headers["Host"] = requestMsg.Host
	requestMsg.Headers[ContentType] = ApplicationJson
	requestMsg.Headers[HeadSignAccessKey] = c.AccessKey
	requestMsg.Headers[XCncAuthMethod] = AKSK
	requestMsg.Headers[ACCEPT] = ApplicationJson

	for k, v := range req.CustomHeaders {
		requestMsg.Headers[k] = v
	}

	// 生成签名
	signature := getSignature(requestMsg, c.SecretKey, timeStamp)
	requestMsg.Headers[Authorization] = genAuthorization(c.AccessKey, requestMsg.SignedHeaders, signature)

	// 创建 HTTP 请求
	newRequest, err := http.NewRequest(requestMsg.Method, requestMsg.Url, strings.NewReader(requestMsg.Body))
	if err != nil {
		return "", err
	}
	for key := range requestMsg.Headers {
		newRequest.Header[key] = []string{requestMsg.Headers[key]}
	}

	// 执行请求
	resp, callError := c.Client.Do(newRequest)

	var reqId string
	if resp != nil {
		reqId = resp.Header.Get(headerKey)
	}

	// 处理调用错误
	if callError != nil {
		var bodyStr string
		if resp != nil {
			body, bodyReadError := io.ReadAll(resp.Body)
			if bodyReadError == nil {
				bodyStr = string(body)
			}
		}
		return reqId, sdkhttp.WrapError(callError, sdkhttp.ErrCallFailed, "failed to call API, response body:"+bodyStr)
	}

	// 处理非 2xx 状态码
	if resp != nil && (resp.StatusCode < 200 || resp.StatusCode >= 300) {
		body, bodyReadError := io.ReadAll(resp.Body)
		if bodyReadError != nil {
			return reqId, sdkhttp.WrapError(bodyReadError, sdkhttp.ErrUnmarshalFailed, "failed to read response body")
		}
		return reqId, fmt.Errorf("unexpected HTTP status code: %d, response body: %s", resp.StatusCode, string(body))
	}

	if resp == nil {
		return reqId, sdkhttp.NewError(sdkhttp.ErrCallFailed, "failed to call API")
	}

	// 读取并解析响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return reqId, sdkhttp.WrapError(err, sdkhttp.ErrUnmarshalFailed, "failed to read response body")
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return reqId, sdkhttp.WrapError(err, sdkhttp.ErrUnmarshalFailed, "failed to unmarshal response body")
	}

	return reqId, nil
}

type HttpRequestMsg struct {
	Uri           string
	Url           string
	Method        string
	Host          string
	Params        map[string]string
	Headers       map[string]string
	Body          string
	SignedHeaders string
	Msg           string
}

func getCurrentTimeSeconds() string {
	timeStamp := time.Now().UTC().Unix()
	return strconv.FormatInt(timeStamp, 10)
}

func transferRequestMsg(uri, method, signedHeaders string) HttpRequestMsg {
	var requestMsg = HttpRequestMsg{Params: map[string]string{}, Headers: map[string]string{}}
	requestMsg.Uri = uri
	requestMsg.Method = method
	requestMsg.Host = endpoint
	requestMsg.Url = "https://" + endpoint + uri
	requestMsg.SignedHeaders = getSignedHeaders(signedHeaders)
	return requestMsg
}

// 获取并排序参与签名计算的头部
func getSignedHeaders(signedHeaders string) string {
	if len(signedHeaders) == 0 {
		return "content-type;host"
	}
	headers := strings.Split(strings.ToLower(signedHeaders), ";")
	sort.Strings(headers)
	return strings.Join(headers, ";")
}

// 拼接最后签名
func genAuthorization(accessKey string, signedHeaders string, signature string) string {
	var build strings.Builder
	build.WriteString(HeadSignAlgorithm)
	build.WriteString(" ")
	build.WriteString("Credential=")
	build.WriteString(accessKey)
	build.WriteString(", ")
	build.WriteString("SignedHeaders=")
	build.WriteString(signedHeaders)
	build.WriteString(", ")
	build.WriteString("Signature=")
	build.WriteString(signature)
	return build.String()
}

func getSignature(requestMsg HttpRequestMsg, secretKey string, timeStamp string) string {
	var bodyStr = requestMsg.Body
	if len(requestMsg.Body) == 0 || "GET" == requestMsg.Method {
		bodyStr = ""
	}
	hashedRequestPayload := hmacSha256(bodyStr)
	canonicalRequest := requestMsg.Method + "\n" +
		getRequestUri(requestMsg) + "\n" +
		getQueryString(requestMsg) + "\n" +
		getCanonicalHeaders(requestMsg.Headers, requestMsg.SignedHeaders) + "\n" +
		getSignedHeaders(requestMsg.SignedHeaders) + "\n" +
		hashedRequestPayload
	stringToSign := HeadSignAlgorithm + "\n" + timeStamp + "\n" + hmacSha256(canonicalRequest)
	return hmac256(secretKey, stringToSign)
}

/**  获取uri  */
func getRequestUri(requestMsg HttpRequestMsg) string {
	indexOfQueryStringSeparator := strings.Index(requestMsg.Uri, "?")
	if indexOfQueryStringSeparator == -1 {
		return requestMsg.Uri
	}
	return string([]rune(requestMsg.Uri)[:indexOfQueryStringSeparator])
}

// 获取k-v字符串
func getCanonicalHeaders(headerMap map[string]string, signedHeaders string) string {
	keys := strings.Split(signedHeaders, ";")
	var headers = make(map[string]string)
	for k, v := range headerMap {
		headers[strings.ToLower(k)] = v
	}
	var build strings.Builder
	for i := 0; i < len(keys); i++ {
		build.WriteString(keys[i])
		build.WriteString(":")
		build.WriteString(strings.ToLower(headers[keys[i]]))
		build.WriteString("\n")
	}
	return build.String()
}

// 获取uri参数
func getQueryString(requestMsg HttpRequestMsg) string {
	indexOfQueryStringSeparator := strings.Index(requestMsg.Uri, "?")
	if "POST" == requestMsg.Method || indexOfQueryStringSeparator == -1 {
		return ""
	}
	s, err := url.QueryUnescape(requestMsg.Uri[indexOfQueryStringSeparator:len(requestMsg.Uri)])
	if err != nil {
		return ""
	}
	return s
}

// sha256Hash 计算 SHA256 哈希
func sha256Hash(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

// hmac256 计算 HMAC-SHA256
func hmac256(key, data string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return strings.ToLower(hex.EncodeToString(mac.Sum(nil)))
}

// 加密算法
func hmacSha256(str string) string {
	hash := sha256.New()
	hash.Write([]byte(str))
	hashCode := hash.Sum(nil)
	result := hex.EncodeToString(hashCode)
	return strings.ToLower(result)
}

// Get 执行 GET 请求
func (c *Client) Get(ctx context.Context, uri string, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "GET",
		URI:    uri,
	}, response, requestId)
}

// Post 执行 POST 请求
func (c *Client) Post(ctx context.Context, uri string, body interface{}, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "POST",
		URI:    uri,
		Body:   body,
	}, response, requestId)
}

// PostAndGetLocation 执行 POST 请求 并且获取 location 值
func (c *Client) PostAndGetLocation(ctx context.Context, uri string, body interface{}, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "POST",
		URI:    uri,
		Body:   body,
	}, response, location)
}

// Put 执行 PUT 请求
func (c *Client) Put(ctx context.Context, uri string, body interface{}, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "PUT",
		URI:    uri,
		Body:   body,
	}, response, requestId)
}

// PutAndGetLocation 执行 PUT 请求 并且获取 location 值
func (c *Client) PutAndGetLocation(ctx context.Context, uri string, body interface{}, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "PUT",
		URI:    uri,
		Body:   body,
	}, response, location)
}

// Delete 执行 DELETE 请求
func (c *Client) Delete(ctx context.Context, uri string, response interface{}) (string, error) {
	return c.Do(ctx, &Request{
		Method: "DELETE",
		URI:    uri,
	}, response, requestId)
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
