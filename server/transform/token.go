package transform

import (
	"bytes"
	"encoding/json"

	"tokenmanager/models"
)

// TokenResult 从响应体中提取到的 token 统计
type TokenResult struct {
	InputTokens          int64
	OutputTokens         int64
	CacheReadTokens      int64 // 缓存命中读取
	CacheCreationTokens  int64 // 缓存创建写入
}

// ExtractTokens 从响应体中提取 token 数
// 支持三种格式：
//   - anthropic: AnthropicResponse JSON 或 SSE 流
//   - openai_chat: OpenAIResponse JSON 或 SSE 流
//   - openai_responses: Responses API JSON 或 SSE 流
//
// 先尝试解析为完整 JSON 响应，失败后回退到 SSE 流解析。
func ExtractTokens(body []byte, format string) TokenResult {
	switch format {
	case models.APIFormatAnthropic:
		var r models.AnthropicResponse
		if json.Unmarshal(body, &r) == nil {
			cacheRead := int64(0)
			cacheCreate := int64(0)
			if r.Usage.CacheReadInputTokens != nil {
				cacheRead = int64(*r.Usage.CacheReadInputTokens)
			}
			if r.Usage.CacheCreationInputTokens != nil {
				cacheCreate = int64(*r.Usage.CacheCreationInputTokens)
			}
			return TokenResult{
				InputTokens:         int64(r.Usage.InputTokens),
				OutputTokens:        int64(r.Usage.OutputTokens),
				CacheReadTokens:     cacheRead,
				CacheCreationTokens: cacheCreate,
			}
		}
		in, out, cacheRead, cacheCreate := extractFromAnthropicSSE(body)
		return TokenResult{InputTokens: in, OutputTokens: out, CacheReadTokens: cacheRead, CacheCreationTokens: cacheCreate}

	case models.APIFormatOpenAIResponses:
		var r struct {
			Usage struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
				InputDetails struct {
					CachedTokens int `json:"cached_tokens"`
				} `json:"input_tokens_details"`
			} `json:"usage"`
		}
		if json.Unmarshal(body, &r) == nil {
			return TokenResult{
				InputTokens:     int64(r.Usage.InputTokens),
				OutputTokens:    int64(r.Usage.OutputTokens),
				CacheReadTokens: int64(r.Usage.InputDetails.CachedTokens),
			}
		}
		in, out, cache := extractFromResponsesSSE(body)
		return TokenResult{InputTokens: in, OutputTokens: out, CacheReadTokens: cache}

	case models.APIFormatOpenAIChat:
		var r models.OpenAIResponse
		if json.Unmarshal(body, &r) == nil {
			cacheRead := int64(0)
			cacheCreate := int64(0)
			if r.Usage.PromptCacheHitTokens != nil {
				cacheRead = int64(*r.Usage.PromptCacheHitTokens)
			} else if r.Usage.PromptTokensDetails != nil {
				cacheRead = int64(r.Usage.PromptTokensDetails.CachedTokens)
			}
			if r.Usage.PromptCacheMissTokens != nil {
				cacheCreate = int64(*r.Usage.PromptCacheMissTokens)
			} else {
				if r.Usage.ClaudeCacheCreation5MTokens != nil {
					cacheCreate += int64(*r.Usage.ClaudeCacheCreation5MTokens)
				}
				if r.Usage.ClaudeCacheCreation1HTokens != nil {
					cacheCreate += int64(*r.Usage.ClaudeCacheCreation1HTokens)
				}
			}
			return TokenResult{
				InputTokens:         int64(r.Usage.PromptTokens),
				OutputTokens:        int64(r.Usage.CompletionTokens),
				CacheReadTokens:     cacheRead,
				CacheCreationTokens: cacheCreate,
			}
		}
		in, out := extractFromOpenAISSE(body)
		return TokenResult{InputTokens: in, OutputTokens: out}
	}
	return TokenResult{}
}

// extractFromAnthropicSSE 从缓存的 Anthropic SSE 流中解析 token 数
// 读取 message_start.message.usage 和 message_delta.usage 中的计数值。
func extractFromAnthropicSSE(body []byte) (int64, int64, int64, int64) {
	var inTok, outTok, cacheReadTok, cacheCreateTok int64
	reader := NewSSEReader(bytes.NewReader(body))
	for {
		ev, err := reader.ReadEvent()
		if err != nil {
			break
		}
		if ev.Data == "" || ev.Data == "[DONE]" {
			continue
		}
		var payload map[string]interface{}
		if json.Unmarshal([]byte(ev.Data), &payload) == nil {
			extract := func(m map[string]interface{}) {
				if u, ok := m["usage"].(map[string]interface{}); ok {
					if v, ok := u["input_tokens"].(float64); ok { inTok = int64(v) }
					if v, ok := u["output_tokens"].(float64); ok { outTok = int64(v) }
					if v, ok := u["cache_read_input_tokens"].(float64); ok { cacheReadTok = int64(v) }
					if v, ok := u["cache_creation_input_tokens"].(float64); ok { cacheCreateTok = int64(v) }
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
		}
	}
	return inTok, outTok, cacheReadTok, cacheCreateTok
}

// extractFromOpenAISSE 从缓存的 OpenAI SSE 流中解析 token 数
// OpenAI 流式响应的最后一个 chunk 通常包含完整 usage 信息。
func extractFromOpenAISSE(body []byte) (int64, int64) {
	var inTok, outTok int64
	reader := NewSSEReader(bytes.NewReader(body))
	for {
		ev, err := reader.ReadEvent()
		if err != nil {
			break
		}
		if ev.Data == "" || ev.Data == "[DONE]" {
			continue
		}
		var chunk models.OpenAIStreamChunk
		if json.Unmarshal([]byte(ev.Data), &chunk) == nil && chunk.Usage != nil {
			inTok = int64(chunk.Usage.PromptTokens)
			outTok = int64(chunk.Usage.CompletionTokens)
		}
	}
	return inTok, outTok
}

// extractFromResponsesSSE 从 OpenAI Responses API SSE 流中解析 token 数
// Responses API 的 usage 可能在顶层或 response.usage 中。
func extractFromResponsesSSE(body []byte) (int64, int64, int64) {
	var inTok, outTok, cacheTok int64
	reader := NewSSEReader(bytes.NewReader(body))
	for {
		ev, err := reader.ReadEvent()
		if err != nil {
			break
		}
		if ev.Data == "" || ev.Data == "[DONE]" {
			continue
		}
		var topLevel struct {
			Usage *struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
				InputDetails *struct {
					CachedTokens int `json:"cached_tokens"`
				} `json:"input_tokens_details"`
			} `json:"usage"`
			Response struct {
				Usage *struct {
					InputTokens  int `json:"input_tokens"`
					OutputTokens int `json:"output_tokens"`
					InputDetails *struct {
						CachedTokens int `json:"cached_tokens"`
					} `json:"input_tokens_details"`
				} `json:"usage"`
			} `json:"response"`
		}
		if json.Unmarshal([]byte(ev.Data), &topLevel) == nil {
			u := topLevel.Usage
			d := u
			if u == nil { u = topLevel.Response.Usage; d = topLevel.Response.Usage }
			if u != nil {
				inTok = int64(u.InputTokens)
				outTok = int64(u.OutputTokens)
				if d != nil && d.InputDetails != nil {
					cacheTok = int64(d.InputDetails.CachedTokens)
				}
			}
		}
	}
	return inTok, outTok, cacheTok
}
