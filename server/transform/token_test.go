package transform

import (
	"encoding/json"
	"fmt"
	"testing"

	"tokenmanager/models"
)

// TestExtractTokensAnthropicJSON 验证从 Anthropic JSON 响应提取 token
func TestExtractTokensAnthropicJSON(t *testing.T) {
	cacheRead := 200
	cacheCreate := 50
	resp := models.AnthropicResponse{
		Usage: models.AnthropicUsage{
			InputTokens:              1000,
			OutputTokens:             500,
			CacheReadInputTokens:     &cacheRead,
			CacheCreationInputTokens: &cacheCreate,
		},
	}
	body, _ := json.Marshal(resp)

	result := ExtractTokens(body, models.APIFormatAnthropic)
	if result.InputTokens != 1000 {
		t.Errorf("input = %d, want 1000", result.InputTokens)
	}
	if result.OutputTokens != 500 {
		t.Errorf("output = %d, want 500", result.OutputTokens)
	}
	if result.CacheReadTokens != 200 {
		t.Errorf("cache_read = %d, want 200", result.CacheReadTokens)
	}
	if result.CacheCreationTokens != 50 {
		t.Errorf("cache_creation = %d, want 50", result.CacheCreationTokens)
	}
}

// TestExtractTokensAnthropicNilCache 验证无缓存字段时返回 0
func TestExtractTokensAnthropicNilCache(t *testing.T) {
	resp := models.AnthropicResponse{
		Usage: models.AnthropicUsage{
			InputTokens:  100,
			OutputTokens: 50,
		},
	}
	body, _ := json.Marshal(resp)

	result := ExtractTokens(body, models.APIFormatAnthropic)
	if result.CacheReadTokens != 0 {
		t.Errorf("cache_read = %d, want 0", result.CacheReadTokens)
	}
	if result.CacheCreationTokens != 0 {
		t.Errorf("cache_creation = %d, want 0", result.CacheCreationTokens)
	}
}

// TestExtractTokensAnthropicSSE 验证从 Anthropic SSE 流提取 token
func TestExtractTokensAnthropicSSE(t *testing.T) {
	sse := "event: message_start\n" +
		`data: {"type":"message_start","message":{"usage":{"input_tokens":800,"output_tokens":0,"cache_read_input_tokens":100,"cache_creation_input_tokens":30}}}` + "\n\n" +
		"event: message_delta\n" +
		`data: {"type":"message_delta","usage":{"input_tokens":800,"output_tokens":200,"cache_read_input_tokens":100,"cache_creation_input_tokens":30}}` + "\n\n" +
		"event: message_stop\n" +
		`data: {"type":"message_stop"}` + "\n\n"

	result := ExtractTokens([]byte(sse), models.APIFormatAnthropic)
	if result.InputTokens != 800 {
		t.Errorf("input = %d, want 800", result.InputTokens)
	}
	if result.OutputTokens != 200 {
		t.Errorf("output = %d, want 200", result.OutputTokens)
	}
	if result.CacheReadTokens != 100 {
		t.Errorf("cache_read = %d, want 100", result.CacheReadTokens)
	}
	if result.CacheCreationTokens != 30 {
		t.Errorf("cache_creation = %d, want 30", result.CacheCreationTokens)
	}
}

// TestExtractTokensOpenAIChatJSON 验证从 OpenAI JSON 响应提取 token
func TestExtractTokensOpenAIChatJSON(t *testing.T) {
	hit := 300
	resp := models.OpenAIResponse{
		Usage: models.OpenAIUsage{
			PromptTokens:         1000,
			CompletionTokens:     400,
			PromptCacheHitTokens: &hit,
		},
	}
	body, _ := json.Marshal(resp)

	result := ExtractTokens(body, models.APIFormatOpenAIChat)
	if result.InputTokens != 1000 {
		t.Errorf("input = %d, want 1000", result.InputTokens)
	}
	if result.OutputTokens != 400 {
		t.Errorf("output = %d, want 400", result.OutputTokens)
	}
	if result.CacheReadTokens != 300 {
		t.Errorf("cache_read = %d, want 300", result.CacheReadTokens)
	}
}

// TestExtractTokensOpenAIChatDetails 验证 prompt_tokens_details.cached_tokens 回退
func TestExtractTokensOpenAIChatDetails(t *testing.T) {
	resp := models.OpenAIResponse{
		Usage: models.OpenAIUsage{
			PromptTokens:     500,
			CompletionTokens: 100,
			PromptTokensDetails: &models.OpenAIPromptTokensDetails{
				CachedTokens: 150,
			},
		},
	}
	body, _ := json.Marshal(resp)

	result := ExtractTokens(body, models.APIFormatOpenAIChat)
	if result.CacheReadTokens != 150 {
		t.Errorf("cache_read = %d, want 150", result.CacheReadTokens)
	}
}

// TestExtractTokensOpenAIChatBLTCY 验证 BLTCY 风格缓存字段求和
func TestExtractTokensOpenAIChatBLTCY(t *testing.T) {
	c5m := 80
	c1h := 20
	resp := models.OpenAIResponse{
		Usage: models.OpenAIUsage{
			PromptTokens:                600,
			CompletionTokens:            200,
			ClaudeCacheCreation5MTokens: &c5m,
			ClaudeCacheCreation1HTokens: &c1h,
		},
	}
	body, _ := json.Marshal(resp)

	result := ExtractTokens(body, models.APIFormatOpenAIChat)
	if result.CacheCreationTokens != 100 {
		t.Errorf("cache_creation = %d, want 100 (80+20)", result.CacheCreationTokens)
	}
}

// TestExtractTokensOpenAIChatSSE 验证从 OpenAI SSE 流提取 token（最后一个 chunk 带 usage）
func TestExtractTokensOpenAIChatSSE(t *testing.T) {
	chunk := models.OpenAIStreamChunk{
		ID:    "chatcmpl-1",
		Usage: &models.OpenAIUsage{PromptTokens: 700, CompletionTokens: 250},
	}
	chunkJSON, _ := json.Marshal(chunk)

	sse := fmt.Sprintf("data: %s\n\ndata: [DONE]\n\n", string(chunkJSON))

	result := ExtractTokens([]byte(sse), models.APIFormatOpenAIChat)
	if result.InputTokens != 700 {
		t.Errorf("input = %d, want 700", result.InputTokens)
	}
	if result.OutputTokens != 250 {
		t.Errorf("output = %d, want 250", result.OutputTokens)
	}
}

// TestExtractTokensResponsesJSON 验证从 Responses API JSON 提取 token
func TestExtractTokensResponsesJSON(t *testing.T) {
	body := []byte(`{
		"usage": {
			"input_tokens": 900,
			"output_tokens": 350,
			"input_tokens_details": {"cached_tokens": 400}
		}
	}`)

	result := ExtractTokens(body, models.APIFormatOpenAIResponses)
	if result.InputTokens != 900 {
		t.Errorf("input = %d, want 900", result.InputTokens)
	}
	if result.OutputTokens != 350 {
		t.Errorf("output = %d, want 350", result.OutputTokens)
	}
	if result.CacheReadTokens != 400 {
		t.Errorf("cache_read = %d, want 400", result.CacheReadTokens)
	}
}

// TestExtractTokensResponsesSSE 验证从 Responses API SSE 流提取 token
func TestExtractTokensResponsesSSE(t *testing.T) {
	sse := `data: {"usage":{"input_tokens":600,"output_tokens":180,"input_tokens_details":{"cached_tokens":250}}}` + "\n\n" +
		"data: [DONE]\n\n"

	result := ExtractTokens([]byte(sse), models.APIFormatOpenAIResponses)
	if result.InputTokens != 600 {
		t.Errorf("input = %d, want 600", result.InputTokens)
	}
	if result.OutputTokens != 180 {
		t.Errorf("output = %d, want 180", result.OutputTokens)
	}
	if result.CacheReadTokens != 250 {
		t.Errorf("cache_read = %d, want 250", result.CacheReadTokens)
	}
}

// TestExtractTokensResponsesSSENestedUsage 验证 response.usage 嵌套路径
func TestExtractTokensResponsesSSENestedUsage(t *testing.T) {
	sse := `data: {"response":{"usage":{"input_tokens":450,"output_tokens":120,"input_tokens_details":{"cached_tokens":100}}}}` + "\n\n"

	result := ExtractTokens([]byte(sse), models.APIFormatOpenAIResponses)
	if result.InputTokens != 450 {
		t.Errorf("input = %d, want 450", result.InputTokens)
	}
	if result.OutputTokens != 120 {
		t.Errorf("output = %d, want 120", result.OutputTokens)
	}
	if result.CacheReadTokens != 100 {
		t.Errorf("cache_read = %d, want 100", result.CacheReadTokens)
	}
}

// TestExtractTokensUnknownFormat 验证未知格式返回零值
func TestExtractTokensUnknownFormat(t *testing.T) {
	result := ExtractTokens([]byte(`{"usage":{"input_tokens":100}}`), "unknown_format")
	if result.InputTokens != 0 || result.OutputTokens != 0 {
		t.Errorf("未知格式应该返回零值，得到 input=%d output=%d", result.InputTokens, result.OutputTokens)
	}
}

// TestExtractTokensEmptyBody 验证空 body 不 panic
func TestExtractTokensEmptyBody(t *testing.T) {
	formats := []string{models.APIFormatAnthropic, models.APIFormatOpenAIChat, models.APIFormatOpenAIResponses}
	for _, f := range formats {
		result := ExtractTokens([]byte{}, f)
		if result.InputTokens != 0 {
			t.Errorf("format=%s: 空 body 应该返回 0，得到 %d", f, result.InputTokens)
		}
	}
}
