package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"

	"tokenmanager/database"
	"tokenmanager/models"
	"tokenmanager/proxy"
	"tokenmanager/repository"
	"tokenmanager/transform"

	"github.com/gin-gonic/gin"
)

// ProxyHandler 是代理请求的核心处理器。
// 职责：解析请求 → 路由到上游供应商 → 格式翻译（如需要）→ 转发 → 记录用量。
// DB 用于用量记录，Breaker 提供熔断保护，repo 延迟初始化以复用连接。
type ProxyHandler struct {
	DB              *database.DB
	Breaker         *proxy.CircuitBreaker
	CacheInvalidate func() // 供应商 CRUD 后调用，清除缓存
	repo            *repository.CachedProviderRepository
	repoOnce        sync.Once
}

func (h *ProxyHandler) getRepo() *repository.CachedProviderRepository {
	h.repoOnce.Do(func() {
		h.repo = repository.NewCachedProviderRepository(
			repository.NewProviderRepository(h.DB.DB),
			30*time.Second,
		)
		h.CacheInvalidate = h.repo.Invalidate
	})
	return h.repo
}

// HandleMessages POST /v1/messages (Anthropic format)
func (h *ProxyHandler) HandleMessages(c *gin.Context) {
	h.handleMessagesInternal(c, "")
}

// HandleChatCompletions POST /v1/chat/completions (OpenAI format)
func (h *ProxyHandler) HandleChatCompletions(c *gin.Context) {
	h.handleChatCompletionsInternal(c, "")
}

// HandleMessagesByProvider POST /:provider/v1/messages
func (h *ProxyHandler) HandleMessagesByProvider(c *gin.Context) {
	h.handleMessagesInternal(c, c.Param("provider"))
}

// HandleChatCompletionsByProvider POST /:provider/v1/chat/completions
func (h *ProxyHandler) HandleChatCompletionsByProvider(c *gin.Context) {
	h.handleChatCompletionsInternal(c, c.Param("provider"))
}

// handleMessagesInternal 处理 Anthropic Messages API 请求的完整流程。
// 当上游是 OpenAI 格式时自动翻译请求/响应；格式一致时透传。
func (h *ProxyHandler) handleMessagesInternal(c *gin.Context, providerName string) {
	startTime := time.Now()
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
		return
	}

	var req models.AnthropicRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	slog.Info("inbound request",
		"method", c.Request.Method, "path", c.Request.URL.Path,
		"provider", providerName, "model", req.Model, "from", c.ClientIP())

	provider, resolvedModel, resolveErr := resolveProviderFromContext(c, h.getRepo(), req.Model, providerName)
	if resolveErr != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": resolveErr.Error()})
		return
	}
	req.Model = resolvedModel

	h.doMessagesProxy(c, provider, &req, bodyBytes, startTime)
}

// handleChatCompletionsInternal 处理 OpenAI Chat Completions API 请求的完整流程。
// 当上游是 Anthropic 格式时自动翻译请求/响应；格式一致时透传。
func (h *ProxyHandler) handleChatCompletionsInternal(c *gin.Context, providerName string) {
	startTime := time.Now()
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
		return
	}

	var req models.OpenAIRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}
	slog.Info("inbound request",
		"method", c.Request.Method, "path", c.Request.URL.Path,
		"provider", providerName, "model", req.Model, "from", c.ClientIP())

	provider, resolvedModel, resolveErr := resolveProviderFromContext(c, h.getRepo(), req.Model, providerName)
	if resolveErr != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": resolveErr.Error()})
		return
	}
	req.Model = resolvedModel

	h.doChatCompletionsProxy(c, provider, &req, bodyBytes, startTime)
}

// doMessagesProxy 执行 /v1/messages 的实际代理逻辑。
// 决策树：needsTransform → 翻译请求体 → 流式走 SSE 翻译 / 非流式走 ForwardWithRetry。
func (h *ProxyHandler) doMessagesProxy(c *gin.Context, provider *models.Provider, req *models.AnthropicRequest, bodyBytes []byte, startTime time.Time) {
	needsTransform := provider.APIFormat != models.APIFormatAnthropic
	forwardBody := bodyBytes
	endpoint := "/v1/messages"

	if needsTransform {
		openaiReq, transErr := transform.AnthropicToOpenAI(req)
		if transErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "请求翻译失败"})
			return
		}
		forwardBody, _ = json.Marshal(openaiReq)
		endpoint = "/v1/chat/completions"
	}

	if req.Stream && needsTransform {
		h.handleStreamingTranslation(c, *provider, endpoint, forwardBody, req, startTime)
		return
	}

	if req.Stream {
		h.streamPassthrough(c, provider, endpoint, forwardBody, req.Model, req.Model, startTime)
		return
	}

	result, err := proxy.ForwardWithRetry(toProxyInfos([]models.Provider{*provider}), h.Breaker, func(p proxy.ProviderInfo) (*proxy.ForwardResult, error) {
		resp, fErr := proxy.ForwardRequest(c.Request.Context(), p.BaseURL, p.APIToken, endpoint, forwardBody, c.Request.Header)
		if fErr != nil {
			return nil, fErr
		}
		return &proxy.ForwardResult{Response: resp, ProviderID: p.ID, NeedsTransform: needsTransform}, nil
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "上游服务不可用"})
		return
	}

	resp := result.Response
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	latency := time.Since(startTime).Milliseconds()

	if result.NeedsTransform && resp.StatusCode == http.StatusOK {
		var openaiResp models.OpenAIResponse
		if err := json.Unmarshal(respBody, &openaiResp); err != nil {
			slog.Error("parse openai response failed", "err", err, "body_prefix", string(respBody[:min(500, len(respBody))]))
			copyHeaders(c, resp.Header)
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
			return
		}
		anthropicResp, transErr := transform.OpenAIToAnthropic(&openaiResp, req.Model, "")
		if transErr != nil {
			slog.Error("translation failed", "err", transErr)
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
			return
		}
		anthropicResp.Upstream = respBody
		slog.Info("proxy completed", "endpoint", "/v1/messages", "provider", provider.Name, "model", req.Model, "latency_ms", latency, "mode", "translated")
		LogUsage(h.DB, &models.UsageLog{
			RequestID:           openaiResp.ID,
			ProviderID:          provider.ID,
			UserID:              provider.UserID,
			Model:               openaiResp.Model,
			RequestModel:        req.Model,
			InputTokens:         int64(openaiResp.Usage.PromptTokens),
			OutputTokens:        int64(openaiResp.Usage.CompletionTokens),
			CacheReadTokens:     cacheReadFromOpenAI(openaiResp.Usage),
			CacheCreationTokens: cacheCreateFromOpenAI(openaiResp.Usage),
			LatencyMs:           latency,
			IsStreaming:         false,
			StatusCode:          resp.StatusCode,
		})
		c.JSON(http.StatusOK, anthropicResp)
		return
	}

	h.passthroughResponse(c, provider, resp, respBody, req.Model, req.Model, latency)
	slog.Info("proxy completed", "endpoint", "/v1/messages", "provider", provider.Name, "latency_ms", latency, "status", resp.StatusCode, "mode", "passthrough")
}

// doChatCompletionsProxy 执行 /v1/chat/completions 的实际代理逻辑。
// 当上游是 Anthropic 格式时，将 OpenAI 请求翻译为 Anthropic 格式后转发。
func (h *ProxyHandler) doChatCompletionsProxy(c *gin.Context, provider *models.Provider, req *models.OpenAIRequest, bodyBytes []byte, startTime time.Time) {
	endpoint := "/v1/chat/completions"
	forwardBody := bodyBytes
	needsTransform := provider.APIFormat == models.APIFormatAnthropic

	if needsTransform {
		anthReq, transErr := transform.OpenAIToAnthropicReq(req)
		if transErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "请求翻译失败"})
			return
		}
		forwardBody, _ = json.Marshal(anthReq)
		endpoint = "/v1/messages"
	}

	if req.Stream && needsTransform {
		resp, fErr := proxy.ForwardRequest(c.Request.Context(), provider.BaseURL, provider.APIToken, endpoint, forwardBody, c.Request.Header)
		if fErr != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", fErr)})
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
			return
		}
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Status(http.StatusOK)
		if flusher, ok := c.Writer.(http.Flusher); ok {
			flusher.Flush()
		}
		var inTok, outTok, cacheReadTok, cacheCreateTok int64
		if err := transform.AnthropicSSEToOpenAI(resp.Body, c.Writer, req.Model, &inTok, &outTok, &cacheReadTok, &cacheCreateTok); err != nil {
			slog.Error("anthropic SSE translation failed", "err", err)
		}
		latency := time.Since(startTime).Milliseconds()
		slog.Info("proxy completed", "endpoint", "/v1/chat/completions", "provider", provider.Name, "model", req.Model, "latency_ms", latency, "mode", "stream_translated")
		LogUsage(h.DB, &models.UsageLog{
			RequestID:           fmt.Sprintf("%d", startTime.UnixNano()),
			ProviderID:          provider.ID,
			UserID:              provider.UserID,
			Model:               req.Model,
			RequestModel:        req.Model,
			InputTokens:         inTok,
			OutputTokens:        outTok,
			CacheReadTokens:     cacheReadTok,
			CacheCreationTokens: cacheCreateTok,
			LatencyMs:           latency,
			IsStreaming:         true,
			StatusCode:          200,
		})
		return
	}

	if req.Stream {
		h.streamPassthrough(c, provider, endpoint, forwardBody, req.Model, req.Model, startTime)
		return
	}

	result, err := proxy.ForwardWithRetry(toProxyInfos([]models.Provider{*provider}), h.Breaker, func(p proxy.ProviderInfo) (*proxy.ForwardResult, error) {
		resp, fErr := proxy.ForwardRequest(c.Request.Context(), p.BaseURL, p.APIToken, endpoint, forwardBody, c.Request.Header)
		if fErr != nil {
			return nil, fErr
		}
		return &proxy.ForwardResult{Response: resp, ProviderID: p.ID, NeedsTransform: needsTransform}, nil
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "上游服务不可用"})
		return
	}

	resp := result.Response
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	latency := time.Since(startTime).Milliseconds()

	if result.NeedsTransform && resp.StatusCode == http.StatusOK {
		var anthResp models.AnthropicResponse
		if err := json.Unmarshal(respBody, &anthResp); err != nil {
			slog.Error("parse anthropic response failed", "err", err, "body_prefix", string(respBody[:min(500, len(respBody))]))
			copyHeaders(c, resp.Header)
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
			return
		}
		openaiResp, _ := transform.AnthropicToOpenAIResp(&anthResp)
		slog.Info("proxy completed", "endpoint", "/v1/chat/completions", "provider", provider.Name, "model", req.Model, "latency_ms", latency, "mode", "translated")
		LogUsage(h.DB, &models.UsageLog{
			RequestID:           anthResp.ID,
			ProviderID:          provider.ID,
			UserID:              provider.UserID,
			Model:               anthResp.Model,
			RequestModel:        req.Model,
			InputTokens:         int64(anthResp.Usage.InputTokens),
			OutputTokens:        int64(anthResp.Usage.OutputTokens),
			CacheReadTokens:     cacheReadFromAnthropic(anthResp.Usage),
			CacheCreationTokens: cacheCreateFromAnthropic(anthResp.Usage),
			LatencyMs:           latency,
			IsStreaming:         false,
			StatusCode:          resp.StatusCode,
		})
		c.JSON(http.StatusOK, openaiResp)
		return
	}

	h.passthroughResponse(c, provider, resp, respBody, req.Model, req.Model, latency)
	slog.Info("proxy completed", "endpoint", "/v1/chat/completions", "provider", provider.Name, "model", req.Model, "latency_ms", latency, "status", resp.StatusCode, "mode", "passthrough")
}

// handleStreamingTranslation 处理 /v1/messages 到 OpenAI 上游的流式翻译。
// 将 OpenAI SSE 事件流实时翻译为 Anthropic SSE 格式写回客户端。
func (h *ProxyHandler) handleStreamingTranslation(c *gin.Context, provider models.Provider, endpoint string, body []byte, req *models.AnthropicRequest, startTime time.Time) {
	resp, err := proxy.ForwardRequest(c.Request.Context(), provider.BaseURL, provider.APIToken, endpoint, body, c.Request.Header)
	if err != nil || resp == nil {
		slog.Error("stream forward failed", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", err)})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		var openaiResp models.OpenAIResponse
		if json.Unmarshal(respBody, &openaiResp) == nil {
			anthropicResp, transErr := transform.OpenAIToAnthropic(&openaiResp, req.Model, "")
			if transErr == nil {
				anthropicResp.Upstream = respBody
				c.JSON(resp.StatusCode, anthropicResp)
				return
			}
		}
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Status(http.StatusOK)
	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	var inTok, outTok, cacheReadTok, cacheCreateTok int64
	if err := transform.OpenAISSEToAnthropic(resp.Body, c.Writer, req.Model, &inTok, &outTok, &cacheReadTok, &cacheCreateTok); err != nil {
		slog.Error("SSE translation failed", "err", err)
	}

	latency := time.Since(startTime).Milliseconds()
	slog.Info("proxy completed", "endpoint", "/v1/messages", "provider", provider.Name, "model", req.Model, "latency_ms", latency, "mode", "stream_translated")
	LogUsage(h.DB, &models.UsageLog{
		RequestID:           fmt.Sprintf("%d", startTime.UnixNano()),
		ProviderID:          provider.ID,
		UserID:              provider.UserID,
		Model:               req.Model,
		RequestModel:        req.Model,
		InputTokens:         inTok,
		OutputTokens:        outTok,
		CacheReadTokens:     cacheReadTok,
		CacheCreationTokens: cacheCreateTok,
		LatencyMs:           latency,
		IsStreaming:         true,
		StatusCode:          200,
	})
}

// streamPassthrough 处理格式一致时的 SSE 透传。
// 逐事件读取上游 SSE 流并原样写回客户端，同时从事件中提取 token 用量信息。
func (h *ProxyHandler) streamPassthrough(c *gin.Context, provider *models.Provider, endpoint string, body []byte, model, requestModel string, startTime time.Time) {
	// OpenAI 格式透传时注入 stream_options.include_usage，确保上游返回 usage chunk
	if provider.APIFormat == models.APIFormatOpenAIChat {
		body = ensureStreamOptionsIncludeUsage(body)
	}

	resp, err := proxy.ForwardRequest(c.Request.Context(), provider.BaseURL, provider.APIToken, endpoint, body, c.Request.Header)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", err)})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Status(http.StatusOK)
	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	var inTok, outTok, cacheReadTok, cacheCreateTok int64
	reader := transform.NewSSEReader(resp.Body)
	for {
		ev, readErr := reader.ReadEvent()
		if readErr != nil {
			break
		}
		if ev.Event != "" {
			fmt.Fprintf(c.Writer, "event: %s\n", ev.Event)
		}
		fmt.Fprintf(c.Writer, "data: %s\n\n", ev.Data)

		if ev.Data != "" && ev.Data != "[DONE]" {
			extractTokenUsage(ev.Data, provider.APIFormat, &inTok, &outTok, &cacheReadTok, &cacheCreateTok)
		}
		if fl, ok := c.Writer.(http.Flusher); ok {
			fl.Flush()
		}
	}

	lat := time.Since(startTime).Milliseconds()
	slog.Info("proxy completed", "endpoint", endpoint, "provider", provider.Name, "model", model, "latency_ms", lat, "mode", "stream_passthrough")
	LogUsage(h.DB, &models.UsageLog{
		RequestID:           fmt.Sprintf("%d", time.Now().UnixNano()),
		ProviderID:          provider.ID,
		UserID:              provider.UserID,
		Model:               model,
		RequestModel:        requestModel,
		InputTokens:         inTok,
		OutputTokens:        outTok,
		CacheReadTokens:     cacheReadTok,
		CacheCreationTokens: cacheCreateTok,
		LatencyMs:           lat,
		IsStreaming:         true,
		StatusCode:          resp.StatusCode,
	})
}

// ---- 图片和通用代理处理器 ----
// 图片端点使用 longClient（5min 超时）因为图片生成耗时较长。
// 通用代理（/v1/responses）原样透传，不做格式翻译。

func (h *ProxyHandler) HandleImageGenerations(c *gin.Context) {
	h.handleImageProxy(c, "generations", "")
}

func (h *ProxyHandler) HandleImageEdits(c *gin.Context) {
	h.handleImageProxy(c, "edits", "")
}

func (h *ProxyHandler) HandleImageGenerationsByProvider(c *gin.Context) {
	h.handleImageProxy(c, "generations", c.Param("provider"))
}

func (h *ProxyHandler) HandleImageEditsByProvider(c *gin.Context) {
	h.handleImageProxy(c, "edits", c.Param("provider"))
}

func (h *ProxyHandler) handleImageProxy(c *gin.Context, action, providerName string) {
	startTime := time.Now()
	repo := h.getRepo()

	provider := h.resolveImageProvider(c, repo, providerName)
	if provider == nil || !provider.IsEnabled {
		c.JSON(http.StatusBadGateway, gin.H{"error": "没有可用的供应商"})
		return
	}

	endpoint := "/v1/images/" + action
	isMultipart := action == "edits"
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
		return
	}

	imageModel := extractImageModel(bodyBytes, isMultipart, c.Request.Header.Get("Content-Type"))

	contentType := "application/json"
	if isMultipart {
		contentType = c.Request.Header.Get("Content-Type")
	}

	resp, err := proxy.ForwardRequestLong(c.Request.Context(), provider.BaseURL, provider.APIToken, endpoint, bodyBytes, c.Request.Header, contentType)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", err)})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	latency := time.Since(startTime).Milliseconds()

	slog.Info("proxy completed", "endpoint", fmt.Sprintf("/v1/images/%s", action), "provider", provider.Name, "latency_ms", latency, "status", resp.StatusCode)
	LogUsage(h.DB, &models.UsageLog{
		RequestID:  fmt.Sprintf("%d", startTime.UnixNano()),
		UserID:     provider.UserID,
		ProviderID: provider.ID,
		Model:      imageModel,
		LatencyMs:  latency,
		StatusCode: resp.StatusCode,
	})

	copyHeaders(c, resp.Header)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

// HandleResponses POST /v1/responses（透传，不做格式翻译）
func (h *ProxyHandler) HandleResponses(c *gin.Context) {
	h.handleGenericProxy(c, "/v1/responses", "")
}

func (h *ProxyHandler) HandleResponsesByProvider(c *gin.Context) {
	h.handleGenericProxy(c, "/v1/responses", c.Param("provider"))
}

// HandleModels GET /v1/models — 透传上游模型列表
func (h *ProxyHandler) HandleModels(c *gin.Context) {
	h.handleModelsProxy(c, "")
}

// HandleModelsByProvider GET /:provider/v1/models — 指定供应商的模型列表
func (h *ProxyHandler) HandleModelsByProvider(c *gin.Context) {
	h.handleModelsProxy(c, c.Param("provider"))
}

func (h *ProxyHandler) handleModelsProxy(c *gin.Context, providerName string) {
	repo := h.getRepo()
	provider := h.resolveImageProvider(c, repo, providerName)
	if provider == nil || !provider.IsEnabled {
		c.JSON(http.StatusBadGateway, gin.H{"error": "没有可用的供应商"})
		return
	}

	resp, err := proxy.ForwardGET(c.Request.Context(), provider.BaseURL, provider.APIToken, provider.APIFormat, "/v1/models")
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", err)})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	copyHeaders(c, resp.Header)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

func (h *ProxyHandler) handleGenericProxy(c *gin.Context, endpoint, providerName string) {
	startTime := time.Now()
	repo := h.getRepo()

	provider := h.resolveImageProvider(c, repo, providerName)
	if provider == nil || !provider.IsEnabled {
		c.JSON(http.StatusBadGateway, gin.H{"error": "没有可用的供应商"})
		return
	}

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
		return
	}

	modelName := ""
	var modelReq struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(bodyBytes, &modelReq) == nil {
		modelName = modelReq.Model
	}

	resp, err := proxy.ForwardRequestLong(c.Request.Context(), provider.BaseURL, provider.APIToken, endpoint, bodyBytes, c.Request.Header, "application/json")
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("上游连接失败: %v", err)})
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	latency := time.Since(startTime).Milliseconds()

	tokens := transform.ExtractTokens(respBody, models.APIFormatOpenAIResponses)
	slog.Info("proxy completed", "endpoint", endpoint, "provider", provider.Name, "model", modelName, "latency_ms", latency, "status", resp.StatusCode)
	LogUsage(h.DB, &models.UsageLog{
		RequestID:           fmt.Sprintf("%d", startTime.UnixNano()),
		UserID:              provider.UserID,
		ProviderID:          provider.ID,
		Model:               modelName,
		RequestModel:        modelName,
		InputTokens:         tokens.InputTokens,
		OutputTokens:        tokens.OutputTokens,
		CacheReadTokens:     tokens.CacheReadTokens,
		CacheCreationTokens: tokens.CacheCreationTokens,
		LatencyMs:           latency,
		StatusCode:          resp.StatusCode,
	})

	copyHeaders(c, resp.Header)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

// ---- 辅助函数 ----

// resolveImageProvider 为图片/通用端点解析供应商（仅支持 Bearer token 和 URL 路径两种路由）。
func (h *ProxyHandler) resolveImageProvider(c *gin.Context, repo *repository.CachedProviderRepository, providerName string) *models.Provider {
	if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimPrefix(auth, "Bearer ")
		if p, err := repo.FindByToken(token); err == nil {
			return p
		}
	}
	if providerName != "" {
		if p, err := repo.FindByName(providerName); err == nil {
			return p
		}
	}
	return nil
}

func extractImageModel(bodyBytes []byte, isMultipart bool, contentTypeHeader string) string {
	if !isMultipart {
		var req struct {
			Model string `json:"model"`
		}
		if json.Unmarshal(bodyBytes, &req) == nil {
			return req.Model
		}
		return ""
	}
	if _, params, err := mime.ParseMediaType(contentTypeHeader); err == nil {
		if bound, ok := params["boundary"]; ok {
			mr := multipart.NewReader(bytes.NewReader(bodyBytes), bound)
			for {
				part, partErr := mr.NextPart()
				if partErr != nil {
					break
				}
				if part.FormName() == "model" {
					if data, readErr := io.ReadAll(part); readErr == nil {
						part.Close()
						return string(data)
					}
				}
				part.Close()
			}
		}
	}
	return ""
}

// extractTokenUsage 从 SSE 透传事件的 data 字段中提取 token 用量。
// 根据 apiFormat 解析不同格式：Anthropic 在 message_start/message_delta 中携带 usage，
// OpenAI 在最后一个 chunk 的 usage 字段中携带。
func extractTokenUsage(data, apiFormat string, inTok, outTok, cacheReadTok, cacheCreateTok *int64) {
	switch apiFormat {
	case models.APIFormatAnthropic:
		var payload map[string]interface{}
		if json.Unmarshal([]byte(data), &payload) != nil {
			return
		}
		extract := func(m map[string]interface{}) {
			if u, ok := m["usage"].(map[string]interface{}); ok {
				if v, ok := u["input_tokens"].(float64); ok {
					*inTok = int64(v)
				}
				if v, ok := u["output_tokens"].(float64); ok {
					*outTok = int64(v)
				}
				if v, ok := u["cache_read_input_tokens"].(float64); ok {
					*cacheReadTok = int64(v)
				}
				if v, ok := u["cache_creation_input_tokens"].(float64); ok {
					*cacheCreateTok = int64(v)
				}
			}
		}
		switch payload["type"] {
		case "message_start":
			if msg, ok := payload["message"].(map[string]interface{}); ok {
				extract(msg)
			}
		case "message_delta":
			extract(payload)
		}
	case models.APIFormatOpenAIChat:
		var chunk models.OpenAIStreamChunk
		if json.Unmarshal([]byte(data), &chunk) == nil && chunk.Usage != nil {
			*inTok = int64(chunk.Usage.PromptTokens)
			*outTok = int64(chunk.Usage.CompletionTokens)
			*cacheReadTok = cacheReadFromOpenAI(*chunk.Usage)
			*cacheCreateTok = cacheCreateFromOpenAI(*chunk.Usage)
		}
	}
}

// ensureStreamOptionsIncludeUsage 确保 OpenAI 格式请求体中包含 stream_options.include_usage=true，
// 以便上游在流式响应的最后一个 chunk 中返回 token 用量。
func ensureStreamOptionsIncludeUsage(body []byte) []byte {
	var raw map[string]json.RawMessage
	if json.Unmarshal(body, &raw) != nil {
		return body
	}
	if so, exists := raw["stream_options"]; exists {
		var opts map[string]interface{}
		if json.Unmarshal(so, &opts) == nil {
			if v, ok := opts["include_usage"].(bool); ok && v {
				return body
			}
		}
	}
	raw["stream_options"] = json.RawMessage(`{"include_usage":true}`)
	patched, err := json.Marshal(raw)
	if err != nil {
		return body
	}
	return patched
}

func cacheReadFromOpenAI(u models.OpenAIUsage) int64 {
	if u.PromptCacheHitTokens != nil {
		return int64(*u.PromptCacheHitTokens)
	}
	if u.PromptTokensDetails != nil {
		return int64(u.PromptTokensDetails.CachedTokens)
	}
	return 0
}

func cacheCreateFromOpenAI(u models.OpenAIUsage) int64 {
	if u.PromptCacheMissTokens != nil {
		return int64(*u.PromptCacheMissTokens)
	}
	total := int64(0)
	if u.ClaudeCacheCreation5MTokens != nil {
		total += int64(*u.ClaudeCacheCreation5MTokens)
	}
	if u.ClaudeCacheCreation1HTokens != nil {
		total += int64(*u.ClaudeCacheCreation1HTokens)
	}
	return total
}

func cacheReadFromAnthropic(u models.AnthropicUsage) int64 {
	if u.CacheReadInputTokens != nil {
		return int64(*u.CacheReadInputTokens)
	}
	return 0
}

func cacheCreateFromAnthropic(u models.AnthropicUsage) int64 {
	if u.CacheCreationInputTokens != nil {
		return int64(*u.CacheCreationInputTokens)
	}
	return 0
}

func toProxyInfos(providers []models.Provider) []proxy.ProviderInfo {
	result := make([]proxy.ProviderInfo, 0, len(providers))
	for _, p := range providers {
		result = append(result, proxy.ProviderInfo{
			ID:        p.ID,
			Name:      p.Name,
			BaseURL:   p.BaseURL,
			APIToken:  p.APIToken,
			APIFormat: p.APIFormat,
		})
	}
	return result
}

func copyHeaders(c *gin.Context, header http.Header) {
	for key, values := range header {
		for _, v := range values {
			c.Header(key, v)
		}
	}
}

// passthroughResponse 处理非流式透传响应：提取 token 用量、记录日志、原样返回响应体。
// 独立函数版本供外部调用（如 ProviderHandler 的测试代理），方法版本供 ProxyHandler 内部使用。
func passthroughResponse(c *gin.Context, provider *models.Provider, resp *http.Response, respBody []byte, model, requestModel string, latency int64, db *database.DB) {
	inTok, outTok, cacheRead, cacheCreate := int64(0), int64(0), int64(0), int64(0)
	if provider.APIFormat == models.APIFormatAnthropic {
		var ar models.AnthropicResponse
		if err := json.Unmarshal(respBody, &ar); err == nil {
			inTok = int64(ar.Usage.InputTokens)
			outTok = int64(ar.Usage.OutputTokens)
			if ar.Usage.CacheReadInputTokens != nil {
				cacheRead = int64(*ar.Usage.CacheReadInputTokens)
			}
			if ar.Usage.CacheCreationInputTokens != nil {
				cacheCreate = int64(*ar.Usage.CacheCreationInputTokens)
			}
			if b, err := json.Marshal(ar); err == nil {
				respBody = b
			}
		}
	} else {
		var or models.OpenAIResponse
		if err := json.Unmarshal(respBody, &or); err == nil {
			inTok = int64(or.Usage.PromptTokens)
			outTok = int64(or.Usage.CompletionTokens)
			cacheRead = cacheReadFromOpenAI(or.Usage)
			cacheCreate = cacheCreateFromOpenAI(or.Usage)
		}
	}
	LogUsage(db, &models.UsageLog{
		RequestID:           fmt.Sprintf("%d", time.Now().UnixNano()),
		ProviderID:          provider.ID,
		UserID:              provider.UserID,
		Model:               model,
		RequestModel:        requestModel,
		InputTokens:         inTok,
		OutputTokens:        outTok,
		CacheReadTokens:     cacheRead,
		CacheCreationTokens: cacheCreate,
		LatencyMs:           latency,
		IsStreaming:         false,
		StatusCode:          resp.StatusCode,
	})
	copyHeaders(c, resp.Header)
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
}

func (h *ProxyHandler) passthroughResponse(c *gin.Context, provider *models.Provider, resp *http.Response, respBody []byte, model, requestModel string, latency int64) {
	passthroughResponse(c, provider, resp, respBody, model, requestModel, latency, h.DB)
}
