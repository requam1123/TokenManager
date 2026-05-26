package transform

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"tokenmanager/models"
)

// TestAnthropicSSEToOpenAIBasic 验证基本的文本 SSE 流翻译
func TestAnthropicSSEToOpenAIBasic(t *testing.T) {
	input := strings.Join([]string{
		`event: message_start`,
		`data: {"type":"message_start","message":{"id":"msg_001","model":"claude-3","usage":{"input_tokens":50}}}`,
		``,
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		``,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}`,
		``,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" world"}}`,
		``,
		`event: content_block_stop`,
		`data: {"type":"content_block_stop","index":0}`,
		``,
		`event: message_delta`,
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":10,"input_tokens":50}}`,
		``,
		`event: message_stop`,
		`data: {"type":"message_stop"}`,
		``,
	}, "\n")

	var buf bytes.Buffer
	var inTok, outTok, cacheRead, cacheCreate int64

	err := AnthropicSSEToOpenAI(
		strings.NewReader(input),
		&buf,
		"claude-3",
		&inTok, &outTok, &cacheRead, &cacheCreate,
	)
	if err != nil {
		t.Fatalf("AnthropicSSEToOpenAI 失败: %v", err)
	}

	if inTok != 50 {
		t.Errorf("input_tokens = %d, want 50", inTok)
	}
	if outTok != 10 {
		t.Errorf("output_tokens = %d, want 10", outTok)
	}

	output := buf.String()
	if !strings.Contains(output, `"content":"Hello"`) {
		t.Error("输出应包含 Hello delta")
	}
	if !strings.Contains(output, `"content":" world"`) {
		t.Error("输出应包含 world delta")
	}
	if !strings.Contains(output, `"finish_reason":"stop"`) {
		t.Error("输出应包含 finish_reason stop")
	}
	if !strings.Contains(output, "[DONE]") {
		t.Error("输出应包含 [DONE]")
	}
}

// TestAnthropicSSEToOpenAIToolUse 验证 tool_use SSE 流翻译
func TestAnthropicSSEToOpenAIToolUse(t *testing.T) {
	input := strings.Join([]string{
		`event: message_start`,
		`data: {"type":"message_start","message":{"id":"msg_002","model":"claude-3"}}`,
		``,
		`event: content_block_start`,
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"call_1","name":"search"}}`,
		``,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"q\":"}}`,
		``,
		`event: content_block_delta`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"\"test\"}"}}`,
		``,
		`event: content_block_stop`,
		`data: {"type":"content_block_stop","index":0}`,
		``,
		`event: message_delta`,
		`data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":5}}`,
		``,
		`event: message_stop`,
		`data: {"type":"message_stop"}`,
		``,
	}, "\n")

	var buf bytes.Buffer
	var inTok, outTok, cacheRead, cacheCreate int64

	err := AnthropicSSEToOpenAI(
		strings.NewReader(input),
		&buf,
		"claude-3",
		&inTok, &outTok, &cacheRead, &cacheCreate,
	)
	if err != nil {
		t.Fatalf("AnthropicSSEToOpenAI 失败: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"tool_calls"`) {
		t.Error("输出应包含 tool_calls")
	}
	if !strings.Contains(output, `"finish_reason":"tool_calls"`) {
		t.Error("输出应包含 finish_reason tool_calls")
	}
}

// TestAnthropicSSEToOpenAICacheTokens 验证缓存 token 通过指针返回
func TestAnthropicSSEToOpenAICacheTokens(t *testing.T) {
	input := strings.Join([]string{
		`event: message_start`,
		`data: {"type":"message_start","message":{"id":"msg_003","model":"claude-3"}}`,
		``,
		`event: message_delta`,
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":100,"output_tokens":20,"cache_read_input_tokens":30,"cache_creation_input_tokens":10}}`,
		``,
		`event: message_stop`,
		`data: {"type":"message_stop"}`,
		``,
	}, "\n")

	var buf bytes.Buffer
	var inTok, outTok, cacheRead, cacheCreate int64

	err := AnthropicSSEToOpenAI(
		strings.NewReader(input),
		&buf,
		"claude-3",
		&inTok, &outTok, &cacheRead, &cacheCreate,
	)
	if err != nil {
		t.Fatalf("AnthropicSSEToOpenAI 失败: %v", err)
	}

	if cacheRead != 30 {
		t.Errorf("cache_read = %d, want 30", cacheRead)
	}
	if cacheCreate != 10 {
		t.Errorf("cache_create = %d, want 10", cacheCreate)
	}
}

// TestAnthropicSSEToOpenAIInvalidJSON 验证无效 JSON 事件被跳过
func TestAnthropicSSEToOpenAIInvalidJSON(t *testing.T) {
	input := "event: content_block_delta\ndata: not-json\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"

	var buf bytes.Buffer
	err := AnthropicSSEToOpenAI(
		strings.NewReader(input),
		&buf,
		"claude-3",
		nil, nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("无效 JSON 不应该导致错误: %v", err)
	}
}

// TestAnthropicSSEToOpenAIEmptyInput 验证空输入不 panic
func TestAnthropicSSEToOpenAIEmptyInput(t *testing.T) {
	var buf bytes.Buffer
	err := AnthropicSSEToOpenAI(
		strings.NewReader(""),
		&buf,
		"claude-3",
		nil, nil, nil, nil,
	)
	if err != nil {
		t.Fatalf("空输入不应该返回错误: %v", err)
	}
}

// TestMapReasonReverse 验证 Anthropic → OpenAI SSE stop reason 映射
func TestMapReasonReverse(t *testing.T) {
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
		got := mapReasonReverse(tt.input)
		if got != tt.want {
			t.Errorf("mapReasonReverse(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// TestOpenAISSEToAnthropicBasic 验证基本的 OpenAI SSE → Anthropic 翻译
func TestOpenAISSEToAnthropicBasic(t *testing.T) {
	chunk1 := models.OpenAIStreamChunk{
		ID:    "chatcmpl-1",
		Model: "gpt-4",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{Role: "assistant", Content: "Hi"}},
		},
	}
	chunk2 := models.OpenAIStreamChunk{
		ID:    "chatcmpl-1",
		Model: "gpt-4",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{Content: " there"}},
		},
	}
	stopStr := "stop"
	chunk3 := models.OpenAIStreamChunk{
		ID:    "chatcmpl-1",
		Model: "gpt-4",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{}, FinishReason: &stopStr},
		},
		Usage: &models.OpenAIUsage{PromptTokens: 40, CompletionTokens: 8},
	}

	data1, _ := json.Marshal(chunk1)
	data2, _ := json.Marshal(chunk2)
	data3, _ := json.Marshal(chunk3)

	input := "data: " + string(data1) + "\n\n" +
		"data: " + string(data2) + "\n\n" +
		"data: " + string(data3) + "\n\ndata: [DONE]\n\n"

	var buf bytes.Buffer
	var inTok, outTok int64

	err := OpenAISSEToAnthropic(
		strings.NewReader(input),
		&buf,
		"gpt-4",
		&inTok, &outTok, nil, nil,
	)
	if err != nil && err != io.EOF {
		t.Fatalf("OpenAISSEToAnthropic 失败: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "message_start") {
		t.Error("输出应包含 message_start 事件")
	}
	if !strings.Contains(output, "text_delta") {
		t.Error("输出应包含 text_delta 事件")
	}
	if !strings.Contains(output, "message_stop") {
		t.Error("输出应包含 message_stop 事件")
	}
	if inTok != 40 {
		t.Errorf("input_tokens = %d, want 40", inTok)
	}
	if outTok != 8 {
		t.Errorf("output_tokens = %d, want 8", outTok)
	}
}

// TestOpenAISSEToAnthropicReasoning 验证 reasoning_content → thinking delta
func TestOpenAISSEToAnthropicReasoning(t *testing.T) {
	chunk := models.OpenAIStreamChunk{
		ID:    "chatcmpl-r",
		Model: "deepseek-r1",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{ReasoningContent: "thinking step"}},
		},
	}
	stopStr := "stop"
	finishChunk := models.OpenAIStreamChunk{
		ID:    "chatcmpl-r",
		Model: "deepseek-r1",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{}, FinishReason: &stopStr},
		},
		Usage: &models.OpenAIUsage{PromptTokens: 10, CompletionTokens: 5},
	}

	data1, _ := json.Marshal(chunk)
	data2, _ := json.Marshal(finishChunk)

	input := "data: " + string(data1) + "\n\ndata: " + string(data2) + "\n\ndata: [DONE]\n\n"

	var buf bytes.Buffer
	var inTok, outTok int64

	err := OpenAISSEToAnthropic(
		strings.NewReader(input),
		&buf,
		"deepseek-r1",
		&inTok, &outTok, nil, nil,
	)
	if err != nil && err != io.EOF {
		t.Fatalf("OpenAISSEToAnthropic 失败: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "thinking_delta") {
		t.Error("输出应包含 thinking_delta 事件")
	}
}

// TestOpenAISSEToAnthropicToolCalls 验证 tool_calls delta → tool_use blocks
func TestOpenAISSEToAnthropicToolCalls(t *testing.T) {
	chunk := models.OpenAIStreamChunk{
		ID:    "chatcmpl-tc",
		Model: "gpt-4",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{
				ToolCalls: []models.OpenAIDeltaToolCall{
					{Index: 0, ID: "call_1", Type: "function", Function: models.OpenAIDeltaFunction{Name: "search", Arguments: `{"q":"test"}`}},
				},
			}},
		},
	}
	stopStr := "tool_calls"
	finishChunk := models.OpenAIStreamChunk{
		ID:    "chatcmpl-tc",
		Model: "gpt-4",
		Choices: []models.OpenAIStreamChoice{
			{Index: 0, Delta: models.OpenAIStreamDelta{}, FinishReason: &stopStr},
		},
		Usage: &models.OpenAIUsage{PromptTokens: 20, CompletionTokens: 10},
	}

	data1, _ := json.Marshal(chunk)
	data2, _ := json.Marshal(finishChunk)

	input := "data: " + string(data1) + "\n\ndata: " + string(data2) + "\n\ndata: [DONE]\n\n"

	var buf bytes.Buffer
	var inTok, outTok int64

	err := OpenAISSEToAnthropic(
		strings.NewReader(input),
		&buf,
		"gpt-4",
		&inTok, &outTok, nil, nil,
	)
	if err != nil && err != io.EOF {
		t.Fatalf("OpenAISSEToAnthropic 失败: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "tool_use") {
		t.Error("输出应包含 tool_use content_block_start")
	}
	if !strings.Contains(output, "input_json_delta") {
		t.Error("输出应包含 input_json_delta")
	}
}
