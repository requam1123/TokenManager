package transform

import (
	"testing"

	"tokenmanager/models"
)

// TestAnthropicToOpenAIBasic 验证基本文本消息转换
func TestAnthropicToOpenAIBasic(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 1024,
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: "Hello"},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if result.Model != "claude-3" {
		t.Errorf("model = %q, want 'claude-3'", result.Model)
	}
	if result.MaxTokens == nil || *result.MaxTokens != 1024 {
		t.Error("max_tokens 应该为 1024")
	}
	if len(result.Messages) != 1 {
		t.Fatalf("消息数 = %d, want 1", len(result.Messages))
	}
	if result.Messages[0].Role != "user" {
		t.Errorf("role = %q, want 'user'", result.Messages[0].Role)
	}
}

// TestAnthropicToOpenAIWithSystem 验证 system 消息转换
func TestAnthropicToOpenAIWithSystem(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		System:    "You are a helpful assistant.",
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: "Hi"},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if len(result.Messages) != 2 {
		t.Fatalf("消息数 = %d, want 2 (system + user)", len(result.Messages))
	}
	if result.Messages[0].Role != "system" {
		t.Errorf("第一条消息 role = %q, want 'system'", result.Messages[0].Role)
	}
	if result.Messages[0].Content != "You are a helpful assistant." {
		t.Errorf("system content = %v", result.Messages[0].Content)
	}
}

// TestAnthropicToOpenAIStream 验证流式请求设置 stream_options
func TestAnthropicToOpenAIStream(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Stream:    true,
		Messages:  []models.AnthropicMessage{{Role: "user", Content: "Hi"}},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if !result.Stream {
		t.Error("stream 应该为 true")
	}
	if result.StreamOptions == nil || !result.StreamOptions.IncludeUsage {
		t.Error("stream_options.include_usage 应该为 true")
	}
}

// TestAnthropicToOpenAIThinking 验证 thinking.budget_tokens → reasoning_effort 映射
func TestAnthropicToOpenAIThinking(t *testing.T) {
	tests := []struct {
		budget int
		want   string
	}{
		{512, "low"},
		{1024, "low"},
		{2048, "medium"},
		{4096, "medium"},
		{8192, "high"},
		{16384, "high"},
		{32768, "xhigh"},
	}

	for _, tt := range tests {
		req := &models.AnthropicRequest{
			Model:     "claude-3",
			MaxTokens: 100,
			Thinking:  &models.AnthropicThinking{Type: "enabled", BudgetTokens: tt.budget},
			Messages:  []models.AnthropicMessage{{Role: "user", Content: "Hi"}},
		}
		result, err := AnthropicToOpenAI(req)
		if err != nil {
			t.Fatalf("budget=%d: %v", tt.budget, err)
		}
		if result.ReasoningEffort != tt.want {
			t.Errorf("budget=%d: reasoning_effort = %q, want %q", tt.budget, result.ReasoningEffort, tt.want)
		}
	}
}

// TestAnthropicToOpenAITools 验证工具定义转换
func TestAnthropicToOpenAITools(t *testing.T) {
	schema := map[string]interface{}{"type": "object", "properties": map[string]interface{}{}}
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Tools: []models.AnthropicTool{
			{Name: "get_weather", Description: "Get weather", InputSchema: schema},
		},
		Messages: []models.AnthropicMessage{{Role: "user", Content: "Hi"}},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if len(result.Tools) != 1 {
		t.Fatalf("tools 数量 = %d, want 1", len(result.Tools))
	}
	if result.Tools[0].Function.Name != "get_weather" {
		t.Errorf("tool name = %q, want 'get_weather'", result.Tools[0].Function.Name)
	}
	if result.Tools[0].Type != "function" {
		t.Errorf("tool type = %q, want 'function'", result.Tools[0].Type)
	}
}

// TestOpenAIToAnthropicReqBasic 验证基本 OpenAI → Anthropic 请求转换
func TestOpenAIToAnthropicReqBasic(t *testing.T) {
	maxTok := 500
	req := &models.OpenAIRequest{
		Model:     "gpt-4",
		MaxTokens: &maxTok,
		Messages: []models.OpenAIMessage{
			{Role: "system", Content: "You are helpful."},
			{Role: "user", Content: "Hello"},
		},
	}

	result, err := OpenAIToAnthropicReq(req)
	if err != nil {
		t.Fatalf("OpenAIToAnthropicReq 失败: %v", err)
	}

	if result.Model != "gpt-4" {
		t.Errorf("model = %q, want 'gpt-4'", result.Model)
	}
	if result.MaxTokens != 500 {
		t.Errorf("max_tokens = %d, want 500", result.MaxTokens)
	}
	if result.System == nil {
		t.Error("system 不应该为 nil")
	}
	if len(result.Messages) != 1 {
		t.Fatalf("消息数 = %d, want 1 (只有 user)", len(result.Messages))
	}
	if result.Messages[0].Role != "user" {
		t.Errorf("role = %q, want 'user'", result.Messages[0].Role)
	}
}

// TestOpenAIToAnthropicReqReasoningEffort 验证 reasoning_effort → thinking 映射
func TestOpenAIToAnthropicReqReasoningEffort(t *testing.T) {
	tests := []struct {
		effort string
		want   int
	}{
		{"low", 1024},
		{"medium", 4096},
		{"high", 16384},
		{"xhigh", 32768},
	}

	for _, tt := range tests {
		req := &models.OpenAIRequest{
			Model:           "gpt-4",
			ReasoningEffort: tt.effort,
			Messages:        []models.OpenAIMessage{{Role: "user", Content: "Hi"}},
		}
		result, err := OpenAIToAnthropicReq(req)
		if err != nil {
			t.Fatalf("effort=%s: %v", tt.effort, err)
		}
		if result.Thinking == nil {
			t.Fatalf("effort=%s: thinking 不应该为 nil", tt.effort)
		}
		if result.Thinking.BudgetTokens != tt.want {
			t.Errorf("effort=%s: budget = %d, want %d", tt.effort, result.Thinking.BudgetTokens, tt.want)
		}
	}
}

// TestOpenAIToAnthropicReqToolMessage 验证 tool 消息转为 tool_result block
func TestOpenAIToAnthropicReqToolMessage(t *testing.T) {
	req := &models.OpenAIRequest{
		Model: "gpt-4",
		Messages: []models.OpenAIMessage{
			{Role: "user", Content: "What's the weather?"},
			{Role: "tool", ToolCallID: "call_123", Content: "Sunny, 25°C"},
		},
	}

	result, err := OpenAIToAnthropicReq(req)
	if err != nil {
		t.Fatalf("OpenAIToAnthropicReq 失败: %v", err)
	}

	if len(result.Messages) != 2 {
		t.Fatalf("消息数 = %d, want 2", len(result.Messages))
	}

	// tool 消息应该转为 user 角色 + tool_result block
	toolMsg := result.Messages[1]
	if toolMsg.Role != "user" {
		t.Errorf("tool 消息转换后 role = %q, want 'user'", toolMsg.Role)
	}
}

// TestExtractText 验证从不同格式中提取文本
func TestExtractText(t *testing.T) {
	tests := []struct {
		name    string
		content interface{}
		want    string
	}{
		{"纯字符串", "hello", "hello"},
		{"text blocks", []interface{}{
			map[string]interface{}{"type": "text", "text": "hello "},
			map[string]interface{}{"type": "text", "text": "world"},
		}, "hello world"},
		{"nil", nil, ""},
		{"数字", 42, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractText(tt.content)
			if got != tt.want {
				t.Errorf("extractText = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestSystemToString 验证 system 字段的不同格式解析
func TestSystemToString(t *testing.T) {
	tests := []struct {
		name   string
		system interface{}
		want   string
	}{
		{"纯字符串", "Be helpful", "Be helpful"},
		{"content blocks", []interface{}{
			map[string]interface{}{"type": "text", "text": "Line 1"},
			map[string]interface{}{"type": "text", "text": "Line 2"},
		}, "Line 1\nLine 2"},
		{"nil", nil, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := systemToString(tt.system)
			if got != tt.want {
				t.Errorf("systemToString = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestInferMediaType 验证从 data URL 提取 MIME 类型
func TestInferMediaType(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"data:image/png;base64,abc123", "image/png"},
		{"data:image/jpeg;base64,xyz", "image/jpeg"},
		{"https://example.com/img.png", "image/png"}, // 非 data URL 默认 png
	}

	for _, tt := range tests {
		got := inferMediaType(tt.url)
		if got != tt.want {
			t.Errorf("inferMediaType(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

// TestExtractBase64 验证从 data URL 提取 base64 数据
func TestExtractBase64(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"data:image/png;base64,abc123", "abc123"},
		{"data:image/jpeg;base64,xyz==", "xyz=="},
		{"nocomma", "nocomma"}, // 无逗号时返回原字符串
	}

	for _, tt := range tests {
		got := extractBase64(tt.url)
		if got != tt.want {
			t.Errorf("extractBase64(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

// TestAnthropicToOpenAIAssistantMessage 验证带 tool_use 的 assistant 消息转换
func TestAnthropicToOpenAIAssistantMessage(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: "What's the weather?"},
			{Role: "assistant", Content: []interface{}{
				map[string]interface{}{"type": "text", "text": "Let me check."},
				map[string]interface{}{
					"type":  "tool_use",
					"id":    "call_1",
					"name":  "get_weather",
					"input": map[string]interface{}{"city": "Tokyo"},
				},
			}},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if len(result.Messages) != 2 {
		t.Fatalf("消息数 = %d, want 2", len(result.Messages))
	}

	assistantMsg := result.Messages[1]
	if assistantMsg.Role != "assistant" {
		t.Errorf("role = %q, want 'assistant'", assistantMsg.Role)
	}
	if assistantMsg.Content != "Let me check." {
		t.Errorf("content = %v, want 'Let me check.'", assistantMsg.Content)
	}
	if len(assistantMsg.ToolCalls) != 1 {
		t.Fatalf("tool_calls 数量 = %d, want 1", len(assistantMsg.ToolCalls))
	}
	if assistantMsg.ToolCalls[0].Function.Name != "get_weather" {
		t.Errorf("function.name = %q, want 'get_weather'", assistantMsg.ToolCalls[0].Function.Name)
	}
}

// TestAnthropicToOpenAIImageMessage 验证图片消息转换
func TestAnthropicToOpenAIImageMessage(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: []interface{}{
				map[string]interface{}{"type": "text", "text": "What's in this image?"},
				map[string]interface{}{
					"type": "image",
					"source": map[string]interface{}{
						"type":       "base64",
						"media_type": "image/png",
						"data":       "iVBORw0KGgo=",
					},
				},
			}},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if len(result.Messages) != 1 {
		t.Fatalf("消息数 = %d, want 1", len(result.Messages))
	}

	// content 应该是 []OpenAIContentPart 类型（多格式内容）
	parts, ok := result.Messages[0].Content.([]models.OpenAIContentPart)
	if !ok {
		t.Fatalf("content 应该是 []OpenAIContentPart 类型, got %T", result.Messages[0].Content)
	}
	if len(parts) != 2 {
		t.Fatalf("content parts = %d, want 2 (text + image)", len(parts))
	}
	if parts[0].Type != "text" {
		t.Errorf("parts[0].type = %q, want 'text'", parts[0].Type)
	}
	if parts[1].Type != "image_url" {
		t.Errorf("parts[1].type = %q, want 'image_url'", parts[1].Type)
	}
	if parts[1].ImageURL == nil {
		t.Fatal("image_url 不应为 nil")
	}
	if parts[1].ImageURL.URL != "data:image/png;base64,iVBORw0KGgo=" {
		t.Errorf("image url = %q", parts[1].ImageURL.URL)
	}
}

// TestAnthropicToOpenAIToolResultMessage 验证 tool_result block → tool 消息
func TestAnthropicToOpenAIToolResultMessage(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: []interface{}{
				map[string]interface{}{
					"type":        "tool_result",
					"tool_use_id": "call_abc",
					"content":     "Sunny, 25°C",
				},
			}},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	if len(result.Messages) != 1 {
		t.Fatalf("消息数 = %d, want 1", len(result.Messages))
	}
	toolMsg := result.Messages[0]
	if toolMsg.Role != "tool" {
		t.Errorf("role = %q, want 'tool'", toolMsg.Role)
	}
	if toolMsg.ToolCallID != "call_abc" {
		t.Errorf("tool_call_id = %q, want 'call_abc'", toolMsg.ToolCallID)
	}
	if toolMsg.Content != "Sunny, 25°C" {
		t.Errorf("content = %v, want 'Sunny, 25°C'", toolMsg.Content)
	}
}

// TestAnthropicToOpenAIAssistantThinking 验证 assistant thinking block → reasoning_content
func TestAnthropicToOpenAIAssistantThinking(t *testing.T) {
	req := &models.AnthropicRequest{
		Model:     "claude-3",
		MaxTokens: 100,
		Messages: []models.AnthropicMessage{
			{Role: "user", Content: "Hi"},
			{Role: "assistant", Content: []interface{}{
				map[string]interface{}{"type": "thinking", "thinking": "Hmm, let me ponder..."},
				map[string]interface{}{"type": "text", "text": "Hello!"},
			}},
		},
	}

	result, err := AnthropicToOpenAI(req)
	if err != nil {
		t.Fatalf("AnthropicToOpenAI 失败: %v", err)
	}

	assistantMsg := result.Messages[1]
	if assistantMsg.ReasoningContent != "Hmm, let me ponder..." {
		t.Errorf("reasoning_content = %q, want 'Hmm, let me ponder...'", assistantMsg.ReasoningContent)
	}
	if assistantMsg.Content != "Hello!" {
		t.Errorf("content = %v, want 'Hello!'", assistantMsg.Content)
	}
}

// TestOpenAIToAnthropicReqImageContent 验证 OpenAI 图片消息 → Anthropic image block
func TestOpenAIToAnthropicReqImageContent(t *testing.T) {
	req := &models.OpenAIRequest{
		Model: "gpt-4-vision",
		Messages: []models.OpenAIMessage{
			{Role: "user", Content: []interface{}{
				map[string]interface{}{"type": "text", "text": "Describe this"},
				map[string]interface{}{
					"type": "image_url",
					"image_url": map[string]interface{}{
						"url": "data:image/jpeg;base64,/9j/4AAQ",
					},
				},
			}},
		},
	}

	result, err := OpenAIToAnthropicReq(req)
	if err != nil {
		t.Fatalf("OpenAIToAnthropicReq 失败: %v", err)
	}

	if len(result.Messages) != 1 {
		t.Fatalf("消息数 = %d, want 1", len(result.Messages))
	}
	msg := result.Messages[0]
	blocks, ok := msg.Content.([]interface{})
	if !ok {
		t.Fatalf("content 应该是 []interface{}, got %T", msg.Content)
	}
	if len(blocks) != 2 {
		t.Fatalf("content blocks = %d, want 2", len(blocks))
	}

	imgBlock, ok := blocks[1].(map[string]interface{})
	if !ok {
		t.Fatalf("blocks[1] 应该是 map, got %T", blocks[1])
	}
	if imgBlock["type"] != "image" {
		t.Errorf("type = %v, want 'image'", imgBlock["type"])
	}
	source, ok := imgBlock["source"].(map[string]interface{})
	if !ok {
		t.Fatal("source 不应为 nil")
	}
	if source["media_type"] != "image/jpeg" {
		t.Errorf("media_type = %v, want 'image/jpeg'", source["media_type"])
	}
	if source["data"] != "/9j/4AAQ" {
		t.Errorf("data = %v, want '/9j/4AAQ'", source["data"])
	}
}
