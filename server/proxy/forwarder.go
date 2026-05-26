// Package proxy 实现上游 API 请求的转发、重试和连接池管理。
package proxy

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// 超时配置：
// - defaultTimeout: 普通文本/聊天请求（含流式首字节等待）
// - longTimeout: 图片生成等耗时操作
const defaultTimeout = 120 * time.Second
const longTimeout = 5 * time.Minute

// sharedTransport 是全局共享的 HTTP 连接池。
// 所有代理请求复用此 Transport 以避免频繁 TCP/TLS 握手。
// MaxIdleConnsPerHost=20 确保高频访问的上游（如 OpenAI）保持足够的长连接。
var sharedTransport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   20,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

var defaultClient = &http.Client{
	Transport: sharedTransport,
	Timeout:   defaultTimeout,
}

var longClient = &http.Client{
	Transport: sharedTransport,
	Timeout:   longTimeout,
}

// probeClient 用于模型列表查询和连通性测试等轻量级探测请求
var probeClient = &http.Client{
	Transport: sharedTransport,
	Timeout:   10 * time.Second,
}

// ForwardResult 包含转发结果和元数据，供 ForwardWithRetry 的回调返回。
type ForwardResult struct {
	Response       *http.Response
	ProviderID     string
	NeedsTransform bool // 标记响应是否需要格式翻译
}

// ForwardRequest 向上游发送标准 JSON 请求（120s 超时）。
// ctx 绑定客户端连接——客户端断开时自动取消上游请求，释放 4GB 服务器的宝贵内存。
func ForwardRequest(ctx context.Context, providerBaseURL, providerToken, endpoint string, body []byte, headers http.Header) (*http.Response, error) {
	return doForward(ctx, defaultClient, providerBaseURL, providerToken, endpoint, body, headers, "application/json")
}

// ForwardRequestLong 用于图片生成等耗时操作（5min 超时），支持自定义 Content-Type（如 multipart）。
func ForwardRequestLong(ctx context.Context, providerBaseURL, providerToken, endpoint string, body []byte, headers http.Header, contentType string) (*http.Response, error) {
	return doForward(ctx, longClient, providerBaseURL, providerToken, endpoint, body, headers, contentType)
}

// ForwardGET 向上游发送 GET 请求（10s 超时），用于模型列表查询和连通性测试。
// apiFormat 决定认证方式：Anthropic 用 x-api-key，其他用 Bearer。
func ForwardGET(ctx context.Context, baseURL, apiToken, apiFormat, endpoint string) (*http.Response, error) {
	fullURL, err := buildURL(baseURL, endpoint)
	if err != nil {
		return nil, fmt.Errorf("构建 URL 失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	if apiFormat == "anthropic" {
		req.Header.Set("x-api-key", apiToken)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("Authorization", "Bearer "+apiToken)
	}

	return probeClient.Do(req)
}

func doForward(ctx context.Context, client *http.Client, providerBaseURL, providerToken, endpoint string, body []byte, headers http.Header, contentType string) (*http.Response, error) {
	fullURL, err := buildURL(providerBaseURL, endpoint)
	if err != nil {
		return nil, fmt.Errorf("构建 URL 失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+providerToken)
	copyForwardHeaders(req, headers)

	return client.Do(req)
}

// ForwardWithRetry 按供应商列表顺序尝试转发，配合熔断器跳过不健康的供应商。
// 当某个供应商成功时立即返回；全部失败时返回最后一个错误。
// breaker 为 nil 时不进行熔断检查（向后兼容）。
func ForwardWithRetry(
	providers []ProviderInfo,
	breaker *CircuitBreaker,
	fn func(provider ProviderInfo) (*ForwardResult, error),
) (*ForwardResult, error) {
	if len(providers) == 0 {
		return nil, fmt.Errorf("没有可用的供应商")
	}

	var lastErr error
	for _, p := range providers {
		if breaker != nil && !breaker.Allow(p.ID) {
			continue
		}

		result, err := fn(p)
		if err != nil {
			if breaker != nil {
				breaker.RecordFailure(p.ID)
			}
			lastErr = err
			continue
		}

		if breaker != nil {
			breaker.RecordSuccess(p.ID)
		}
		return result, nil
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("所有供应商均不可用")
}

// ProviderInfo 是传递给 ForwardWithRetry 回调的供应商摘要信息。
// 从 models.Provider 提取关键字段，避免在 proxy 包中依赖完整 model。
type ProviderInfo struct {
	ID        string
	Name      string
	BaseURL   string
	APIToken  string
	APIFormat string
}

// copyForwardHeaders 将客户端请求头透传给上游，跳过代理层需要覆盖或不应转发的头。
// 跳过规则：host/authorization（由代理重新设置）、Cloudflare 注入头、编码协商头等。
func copyForwardHeaders(req *http.Request, headers http.Header) {
	skipHeaders := map[string]bool{
		"host": true, "content-length": true, "transfer-encoding": true,
		"authorization": true, "x-api-key": true, "content-type": true,
		"anthropic-version": true, "anthropic-dangerous-direct-browser-access": true,
		"x-real-ip": true, "x-forwarded-for": true, "x-forwarded-proto": true,
		"accept": true, "accept-encoding": true, "user-agent": true,
		"cdn-loop": true, "cf-connecting-ip": true, "cf-ipcountry": true,
		"cf-ray": true, "cf-visitor": true,
	}
	for key, values := range headers {
		if skipHeaders[strings.ToLower(key)] {
			continue
		}
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}
}

// buildURL 拼接 baseURL 和 endpoint，并智能处理版本号段重复。
// 例如 baseURL="https://api.openai.com/v1" + endpoint="/v1/chat/completions"
// 结果为 "https://api.openai.com/v1/chat/completions" 而非重复的 "/v1/v1/"。
func buildURL(baseURL, endpoint string) (string, error) {
	base := strings.TrimRight(baseURL, "/")
	ep := strings.TrimLeft(endpoint, "/")

	if epParts := strings.SplitN(ep, "/", 2); len(epParts) == 2 && isVersionSegment(epParts[0]) {
		epFirst := epParts[0]
		epRest := epParts[1]
		if strings.HasSuffix(base, "/"+epFirst) {
			ep = epRest
		} else {
			for _, part := range strings.Split(base, "/") {
				if isVersionSegment(part) && part != epFirst {
					ep = epRest
					break
				}
			}
		}
	}

	return base + "/" + ep, nil
}

func isVersionSegment(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
