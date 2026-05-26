package transform

import (
	"testing"

	"tokenmanager/models"
)

// TestAnthropicToOpenAIRespBasic 验证基本文本响应转换
func TestAnthropicToOpenAIRespBasic(t *testing.T) {
	resp := &models.AnthropicResponse{
		ID:         "msg_123",
		Model:      "claude-3",
		StopReason: "end_turn",
		Content: []models.AnthropicContentBlock{
			{Type: "text", Text: "Hello world"},
		},
		Usage: models.AnthropicUsage{
			InputTokens:  100,
			OutputTokens: 50,
		},
	}

	result, err := AnthropicToOpenAIResp(resp)
	if err != nil {
		t.Fatalf("AnthropicToOpenAIResp 失败: %v", err)
	}

	if result.ID != "msg_123" {
		t.Errorf("id = %q, want 'msg_123'", result.ID)
	}
	if result.Object != "chat.completion" {
		t.Errorf("object = %q, want 'chat.completion'", result.Object)
	}
	if result.Model != "claude-3" {
		t.Errorf("model = %q, want 'claude-3'", result.Model)
	}
	if len(result.Choices) != 1 {
		t.Fatalf("choices 数量 = %d, want 1", len(result.Choices))
	}

	choice := result.Choices[0]
	if choice.FinishReason != "stop" {
		t.Errorf("finish_reason = %q, want 'stop'", choice.FinishReason)
	}
	if choice.Message.Content != "Hello world" {
		t.Errorf("content = %v, want 'Hello world'", choice.Message.Content)
	}
	if result.Usage.PromptTokens != 100 {
		t.Errorf("prompt_tokens = %d, want 100", result.Usage.PromptTokens)
	}
	if result.Usage.CompletionTokens != 50 {
		t.Errorf("completion_tokens = %d, want 50", result.Usage.CompletionTokens)
	}
	if result.Usage.TotalTokens != 150 {
		t.Errorf("total_tokens = %d, want 150", result.Usage.TotalTokens)
	}
}

// TestAnthropicToOpenAIRespThinking 验证 thinking block → reasoning_content
func TestAnthropicToOpenAIRespThinking(t *testing.T) {
	resp := &models.AnthropicResponse{
		ID:         "msg_456",
		Model:      "claude-3",
		StopReason: "end_turn",
		Content: []models.AnthropicContentBlock{
			{Type: "thinking", Thinking: "Let me think..."},
			{Type: "text", Text: "The answer is 42"},
		},
		Usage: models.AnthropicUsage{InputTokens: 10, OutputTokens: 20},
	}

	result, err := AnthropicToOpenAIResp(resp)
	if err != nil {
		t.Fatalf("AnthropicToOpenAIResp 失败: %v", err)
	}

	msg := result.Choices[0].Message
	if msg.ReasoningContent != "Let me think..." {
		t.Errorf("reasoning_content = %q, want 'Let me think...'", msg.ReasoningContent)
	}
	if msg.Content != "The answer is 42" {
		t.Errorf("content = %v, want 'The answer is 42'", msg.Content)
	}
}

// TestAnthropicToOpenAIRespToolUse 验证 tool_use blocks → tool_calls
func TestAnthropicToOpenAIRespToolUse(t *testing.T) {
	resp := &models.AnthropicResponse{
		ID:         "msg_789",
		Model:      "claude-3",
		StopReason: "tool_use",
		Content: []models.AnthropicContentBlock{
			{Type: "text", Text: "I'll check the weather."},
			{
				Type:  "tool_use",
				ID:    "call_abc",
				Name:  "get_weather",
				Input: map[string]interface{}{"city": "Tokyo"},
			},
		},
		Usage: models.AnthropicUsage{InputTokens: 30, OutputTokens: 40},
	}

	result, err := AnthropicToOpenAIResp(resp)
	if err != nil {
		t.Fatalf("AnthropicToOpenAIResp 失败: %v", err)
	}

	choice := result.Choices[0]
	if choice.FinishReason != "tool_calls" {
		t.Errorf("finish_reason = %q, want 'tool_calls'", choice.FinishReason)
	}
	if len(choice.Message.ToolCalls) != 1 {
		t.Fatalf("tool_calls 数量 = %d, want 1", len(choice.Message.ToolCalls))
	}

	tc := choice.Message.ToolCalls[0]
	if tc.ID != "call_abc" {
		t.Errorf("tool_call id = %q, want 'call_abc'", tc.ID)
	}
	if tc.Type != "function" {
		t.Errorf("tool_call type = %q, want 'function'", tc.Type)
	}
	if tc.Function.Name != "get_weather" {
		t.Errorf("function name = %q, want 'get_weather'", tc.Function.Name)
	}
}

// TestOpenAIToAnthropicBasic 验证基本 OpenAI 响应 → Anthropic 响应
func TestOpenAIToAnthropicBasic(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:     "chatcmpl-123",
		Object: "chat.completion",
		Model:  "gpt-4",
		Choices: []models.OpenAIChoice{
			{
				Index: 0,
				Message: models.OpenAIMessage{
					Role:    "assistant",
					Content: "Hello!",
				},
				FinishReason: "stop",
			},
		},
		Usage: models.OpenAIUsage{
			PromptTokens:     50,
			CompletionTokens: 10,
			TotalTokens:      60,
		},
	}

	result, err := OpenAIToAnthropic(resp, "gpt-4", "req-001")
	if err != nil {
		t.Fatalf("OpenAIToAnthropic 失败: %v", err)
	}

	if result.ID != "chatcmpl-123" {
		t.Errorf("id = %q, want 'chatcmpl-123'", result.ID)
	}
	if result.Type != "message" {
		t.Errorf("type = %q, want 'message'", result.Type)
	}
	if result.Role != "assistant" {
		t.Errorf("role = %q, want 'assistant'", result.Role)
	}
	if result.StopReason != "end_turn" {
		t.Errorf("stop_reason = %q, want 'end_turn'", result.StopReason)
	}
	if result.Usage.InputTokens != 50 {
		t.Errorf("input_tokens = %d, want 50", result.Usage.InputTokens)
	}
	if result.Usage.OutputTokens != 10 {
		t.Errorf("output_tokens = %d, want 10", result.Usage.OutputTokens)
	}

	if len(result.Content) != 1 {
		t.Fatalf("content blocks = %d, want 1", len(result.Content))
	}
	if result.Content[0].Type != "text" {
		t.Errorf("content[0].type = %q, want 'text'", result.Content[0].Type)
	}
	if result.Content[0].Text != "Hello!" {
		t.Errorf("content[0].text = %q, want 'Hello!'", result.Content[0].Text)
	}
}

// TestOpenAIToAnthropicWithReasoning 验证 reasoning_content → thinking block
func TestOpenAIToAnthropicWithReasoning(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:    "chatcmpl-456",
		Model: "deepseek-r1",
		Choices: []models.OpenAIChoice{
			{
				Message: models.OpenAIMessage{
					Role:             "assistant",
					Content:          "42",
					ReasoningContent: "The answer to life...",
				},
				FinishReason: "stop",
			},
		},
		Usage: models.OpenAIUsage{PromptTokens: 10, CompletionTokens: 5},
	}

	result, err := OpenAIToAnthropic(resp, "deepseek-r1", "req-002")
	if err != nil {
		t.Fatalf("OpenAIToAnthropic 失败: %v", err)
	}

	if len(result.Content) != 2 {
		t.Fatalf("content blocks = %d, want 2 (thinking + text)", len(result.Content))
	}
	if result.Content[0].Type != "thinking" {
		t.Errorf("content[0].type = %q, want 'thinking'", result.Content[0].Type)
	}
	if result.Content[0].Thinking != "The answer to life..." {
		t.Errorf("thinking = %q", result.Content[0].Thinking)
	}
	if result.Content[1].Type != "text" {
		t.Errorf("content[1].type = %q, want 'text'", result.Content[1].Type)
	}
	if result.Content[1].Text != "42" {
		t.Errorf("text = %q, want '42'", result.Content[1].Text)
	}
}

// TestOpenAIToAnthropicToolCalls 验证 tool_calls → tool_use blocks
func TestOpenAIToAnthropicToolCalls(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:    "chatcmpl-789",
		Model: "gpt-4",
		Choices: []models.OpenAIChoice{
			{
				Message: models.OpenAIMessage{
					Role:    "assistant",
					Content: "",
					ToolCalls: []models.OpenAIToolCall{
						{
							ID:   "call_xyz",
							Type: "function",
							Function: models.OpenAIToolFunction{
								Name:      "search",
								Arguments: `{"query":"weather"}`,
							},
						},
					},
				},
				FinishReason: "tool_calls",
			},
		},
		Usage: models.OpenAIUsage{PromptTokens: 20, CompletionTokens: 15},
	}

	result, err := OpenAIToAnthropic(resp, "gpt-4", "req-003")
	if err != nil {
		t.Fatalf("OpenAIToAnthropic 失败: %v", err)
	}

	if result.StopReason != "tool_use" {
		t.Errorf("stop_reason = %q, want 'tool_use'", result.StopReason)
	}
	if len(result.Content) != 1 {
		t.Fatalf("content blocks = %d, want 1 (tool_use only, empty text skipped)", len(result.Content))
	}
	block := result.Content[0]
	if block.Type != "tool_use" {
		t.Errorf("type = %q, want 'tool_use'", block.Type)
	}
	if block.ID != "call_xyz" {
		t.Errorf("id = %q, want 'call_xyz'", block.ID)
	}
	if block.Name != "search" {
		t.Errorf("name = %q, want 'search'", block.Name)
	}
}

// TestOpenAIToAnthropicEmptyChoices 验证空 choices 返回错误
func TestOpenAIToAnthropicEmptyChoices(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:      "chatcmpl-empty",
		Model:   "gpt-4",
		Choices: []models.OpenAIChoice{},
	}

	_, err := OpenAIToAnthropic(resp, "gpt-4", "req-004")
	if err == nil {
		t.Error("空 choices 应该返回错误")
	}
}

// TestOpenAIToAnthropicEmptyContent 验证空内容时生成空 text block
func TestOpenAIToAnthropicEmptyContent(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:    "chatcmpl-empty2",
		Model: "gpt-4",
		Choices: []models.OpenAIChoice{
			{
				Message:      models.OpenAIMessage{Role: "assistant", Content: ""},
				FinishReason: "stop",
			},
		},
		Usage: models.OpenAIUsage{PromptTokens: 5, CompletionTokens: 0},
	}

	result, err := OpenAIToAnthropic(resp, "gpt-4", "req-005")
	if err != nil {
		t.Fatalf("OpenAIToAnthropic 失败: %v", err)
	}

	if len(result.Content) != 1 {
		t.Fatalf("空内容应该生成 1 个空 text block，得到 %d", len(result.Content))
	}
	if result.Content[0].Type != "text" {
		t.Errorf("type = %q, want 'text'", result.Content[0].Type)
	}
}

// TestOpenAIToAnthropicFallbackID 验证空 ID 时使用 requestID 生成
func TestOpenAIToAnthropicFallbackID(t *testing.T) {
	resp := &models.OpenAIResponse{
		ID:    "",
		Model: "gpt-4",
		Choices: []models.OpenAIChoice{
			{
				Message:      models.OpenAIMessage{Role: "assistant", Content: "hi"},
				FinishReason: "stop",
			},
		},
	}

	result, err := OpenAIToAnthropic(resp, "gpt-4", "fallback-id")
	if err != nil {
		t.Fatalf("OpenAIToAnthropic 失败: %v", err)
	}

	if result.ID != "msg_fallback-id" {
		t.Errorf("id = %q, want 'msg_fallback-id'", result.ID)
	}
}

// TestMapStopReason 验证 OpenAI → Anthropic stop reason 映射
func TestMapStopReason(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"stop", "end_turn"},
		{"tool_calls", "tool_use"},
		{"length", "max_tokens"},
		{"content_filter", "end_turn"},
		{"unknown", "end_turn"},
	}

	for _, tt := range tests {
		got := mapStopReason(tt.input)
		if got != tt.want {
			t.Errorf("mapStopReason(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestMapStopReasonReverse 验证 Anthropic → OpenAI stop reason 映射
func TestMapStopReasonReverse(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"end_turn", "stop"},
		{"tool_use", "tool_calls"},
		{"max_tokens", "length"},
		{"unknown", "stop"},
	}

	for _, tt := range tests {
		got := mapStopReasonReverse(tt.input)
		if got != tt.want {
			t.Errorf("mapStopReasonReverse(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestMapUsageDeepSeekCache 验证 DeepSeek 风格缓存字段映射
func TestMapUsageDeepSeekCache(t *testing.T) {
	hit := 500
	miss := 200
	usage := models.OpenAIUsage{
		PromptTokens:          1000,
		CompletionTokens:      300,
		PromptCacheHitTokens:  &hit,
		PromptCacheMissTokens: &miss,
	}

	result := mapUsage(usage)
	if result.InputTokens != 1000 {
		t.Errorf("input_tokens = %d, want 1000", result.InputTokens)
	}
	if result.OutputTokens != 300 {
		t.Errorf("output_tokens = %d, want 300", result.OutputTokens)
	}
	if result.CacheReadInputTokens == nil || *result.CacheReadInputTokens != 500 {
		t.Errorf("cache_read = %v, want 500", result.CacheReadInputTokens)
	}
	if result.CacheCreationInputTokens == nil || *result.CacheCreationInputTokens != 200 {
		t.Errorf("cache_creation = %v, want 200", result.CacheCreationInputTokens)
	}
}

// TestMapUsageOpenAIStandard 验证 OpenAI 标准 prompt_tokens_details 映射
func TestMapUsageOpenAIStandard(t *testing.T) {
	usage := models.OpenAIUsage{
		PromptTokens:     800,
		CompletionTokens: 200,
		PromptTokensDetails: &models.OpenAIPromptTokensDetails{
			CachedTokens: 300,
		},
	}

	result := mapUsage(usage)
	if result.CacheReadInputTokens == nil || *result.CacheReadInputTokens != 300 {
		t.Errorf("cache_read = %v, want 300", result.CacheReadInputTokens)
	}
}

// TestMapUsageBLTCYCache 验证 BLTCY 风格 claude_cache_creation 字段求和
func TestMapUsageBLTCYCache(t *testing.T) {
	c5m := 100
	c1h := 50
	usage := models.OpenAIUsage{
		PromptTokens:                800,
		CompletionTokens:            200,
		ClaudeCacheCreation5MTokens: &c5m,
		ClaudeCacheCreation1HTokens: &c1h,
	}

	result := mapUsage(usage)
	if result.CacheCreationInputTokens == nil || *result.CacheCreationInputTokens != 150 {
		t.Errorf("cache_creation = %v, want 150 (100+50)", result.CacheCreationInputTokens)
	}
}
