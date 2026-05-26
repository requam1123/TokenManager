package transform

import (
	"encoding/json"
	"fmt"

	"tokenmanager/models"
)

// OpenAIToAnthropic 将 OpenAI Chat Completions 响应转为 Anthropic Messages 响应
// 转换映射：
//
//	OpenAI response.choices[0].message → Anthropic content blocks（thinking + text + tool_use）
//	OpenAI reasoning_content → Anthropic type:"thinking" block
//	OpenAI finish_reason → Anthropic stop_reason
//	OpenAI usage.prompt_tokens → input_tokens
//	OpenAI usage.completion_tokens → output_tokens
//
// 缓存字段从 DeepSeek（prompt_cache_hit/miss）或 OpenAI 标准（prompt_tokens_details）
// 中提取，见 mapUsage 实现。
func OpenAIToAnthropic(openaiResp *models.OpenAIResponse, requestModel string, requestID string) (*models.AnthropicResponse, error) {
	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("OpenAI 响应没有 choices")
	}

	choice := openaiResp.Choices[0]
	msg := choice.Message

	msgID := openaiResp.ID
	if msgID == "" {
		msgID = fmt.Sprintf("msg_%s", requestID)
	}

	resp := &models.AnthropicResponse{
		ID:           msgID,
		Type:         "message",
		Role:         "assistant",
		Model:        openaiResp.Model,
		Content:      make([]models.AnthropicContentBlock, 0),
		StopReason:   mapStopReason(choice.FinishReason),
		StopSequence: nil,
		Usage:        mapUsage(openaiResp.Usage),
	}

	// reasoning_content -> thinking block
	if msg.ReasoningContent != "" {
		resp.Content = append(resp.Content, models.AnthropicContentBlock{
			Type:     "thinking",
			Thinking: msg.ReasoningContent,
		})
	}
	// content -> text block
	if contentStr, ok := msg.Content.(string); ok && contentStr != "" {
		resp.Content = append(resp.Content, models.AnthropicContentBlock{
			Type: "text",
			Text: contentStr,
		})
	}

	// tool_calls → tool_use blocks
	for _, tc := range msg.ToolCalls {
		var input interface{}
		json.Unmarshal([]byte(tc.Function.Arguments), &input)
		resp.Content = append(resp.Content, models.AnthropicContentBlock{
			Type:  "tool_use",
			ID:    tc.ID,
			Name:  tc.Function.Name,
			Input: input,
		})
	}

	if len(resp.Content) == 0 {
		resp.Content = append(resp.Content, models.AnthropicContentBlock{
			Type: "text",
			Text: "",
		})
	}

	return resp, nil
}

// mapStopReason OpenAI finish_reason → Anthropic stop_reason
func mapStopReason(reason string) string {
	switch reason {
	case "stop":
		return "end_turn"
	case "tool_calls":
		return "tool_use"
	case "length":
		return "max_tokens"
	case "content_filter":
		return "end_turn"
	default:
		return "end_turn"
	}
}

// mapUsage OpenAI usage → Anthropic usage
// 从多家供应商的不同字段名中提取缓存 token：
//
//	CacheRead:     prompt_cache_hit_tokens (DeepSeek) > prompt_tokens_details.cached_tokens (OpenAI)
//	CacheCreation: prompt_cache_miss_tokens (DeepSeek) > claude_cache_creation_* (BLTCY)
func mapUsage(usage models.OpenAIUsage) models.AnthropicUsage {
	result := models.AnthropicUsage{
		InputTokens:  usage.PromptTokens,
		OutputTokens: usage.CompletionTokens,
	}

	// 缓存读取（CacheRead）：DeepSeek 风格优先，回退到 OpenAI 标准
	switch {
	case usage.PromptCacheHitTokens != nil:
		v := *usage.PromptCacheHitTokens
		result.CacheReadInputTokens = &v
	case usage.PromptTokensDetails != nil:
		v := usage.PromptTokensDetails.CachedTokens
		result.CacheReadInputTokens = &v
	}

	// 缓存写入（CacheCreation）：DeepSeek 风格 > BLTCY 风格（求和）
	switch {
	case usage.PromptCacheMissTokens != nil:
		v := *usage.PromptCacheMissTokens
		result.CacheCreationInputTokens = &v
	case usage.ClaudeCacheCreation5MTokens != nil || usage.ClaudeCacheCreation1HTokens != nil:
		total := 0
		if usage.ClaudeCacheCreation5MTokens != nil {
			total += *usage.ClaudeCacheCreation5MTokens
		}
		if usage.ClaudeCacheCreation1HTokens != nil {
			total += *usage.ClaudeCacheCreation1HTokens
		}
		result.CacheCreationInputTokens = &total
	}

	return result
}
