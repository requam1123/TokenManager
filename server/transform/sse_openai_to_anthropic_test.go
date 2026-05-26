package transform

import (
	"bytes"
	"strings"
	"testing"
)

// TestOpenAISSEToAnthropicCache 验证流式翻译时 cache token 从最后一个 chunk 的 usage 中提取
func TestOpenAISSEToAnthropicCache(t *testing.T) {
	// 模拟 DeepSeek 风格的 SSE 流：最后 chunk 带 prompt_cache_hit_tokens
	input := `data: {"id":"chunk1","object":"chat.completion.chunk","model":"deepseek-v4-flash","choices":[{"index":0,"delta":{"role":"assistant","content":"Hello"}}]}

data: {"id":"chunk2","object":"chat.completion.chunk","model":"deepseek-v4-flash","choices":[{"index":0,"delta":{"content":" world"}}]}

data: {"id":"chunk3","object":"chat.completion.chunk","model":"deepseek-v4-flash","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15,"prompt_cache_hit_tokens":8,"prompt_cache_miss_tokens":2}}

data: [DONE]
`
	var inTok, outTok, cacheReadTok, cacheCreateTok int64
	err := OpenAISSEToAnthropic(
		strings.NewReader(input),
		bytes.NewBuffer(nil),
		"deepseek-v4-flash",
		&inTok, &outTok, &cacheReadTok, &cacheCreateTok,
	)
	if err != nil {
		t.Fatalf("OpenAISSEToAnthropic failed: %v", err)
	}

	if inTok != 10 {
		t.Errorf("input_tokens = %d, want 10", inTok)
	}
	if outTok != 5 {
		t.Errorf("output_tokens = %d, want 5", outTok)
	}
	if cacheReadTok != 8 {
		t.Errorf("cache_read = %d, want 8", cacheReadTok)
	}
	if cacheCreateTok != 2 {
		t.Errorf("cache_create = %d, want 2", cacheCreateTok)
	}
}

// TestOpenAISSEToAnthropicNoCache 验证无 cache 字段的 SSE 流（如 GPT-5.5）不会报错，cache 为 0
func TestOpenAISSEToAnthropicNoCache(t *testing.T) {
	input := `data: {"id":"chunk1","object":"chat.completion.chunk","model":"gpt-5.5","choices":[{"index":0,"delta":{"role":"assistant","content":"Hi"}}]}

data: {"id":"chunk2","object":"chat.completion.chunk","model":"gpt-5.5","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":2,"total_tokens":7}}

data: [DONE]
`
	var inTok, outTok, cacheReadTok, cacheCreateTok int64
	err := OpenAISSEToAnthropic(
		strings.NewReader(input),
		bytes.NewBuffer(nil),
		"gpt-5.5",
		&inTok, &outTok, &cacheReadTok, &cacheCreateTok,
	)
	if err != nil {
		t.Fatalf("OpenAISSEToAnthropic failed: %v", err)
	}
	if inTok != 5 {
		t.Errorf("input_tokens = %d, want 5", inTok)
	}
	if outTok != 2 {
		t.Errorf("output_tokens = %d, want 2", outTok)
	}
	if cacheReadTok != 0 {
		t.Errorf("cache_read = %d, want 0 (no cache field)", cacheReadTok)
	}
	if cacheCreateTok != 0 {
		t.Errorf("cache_create = %d, want 0 (no cache field)", cacheCreateTok)
	}
}
