package transform

import (
	"encoding/json"

	"tokenmanager/models"
)

// AnthropicToOpenAIResp 将 Anthropic Messages 响应转为 OpenAI Chat Completions 响应
// 转换映射：
//
//	Anthropic text blocks → OpenAI message.content
//	Anthropic thinking blocks → OpenAI reasoning_content
//	Anthropic tool_use blocks → OpenAI tool_calls
//	Anthropic stop_reason → OpenAI finish_reason
//	Anthropic usage → OpenAI usage.prompt_tokens / completion_tokens / total_tokens
//
// 注意：Anthropic cache_* tokens 只有 DeepSeek/Claude 等 Anthropic 格式上游才有，
// OpenAI 格式的 usage 无对应顶层字段，cache 信息暂不传递。
func AnthropicToOpenAIResp(anthResp *models.AnthropicResponse) (*models.OpenAIResponse, error) {
	openaiResp := &models.OpenAIResponse{
		ID:      anthResp.ID,
		Object:  "chat.completion",
		Model:   anthResp.Model,
		Choices: make([]models.OpenAIChoice, 0),
		Usage: models.OpenAIUsage{
			PromptTokens:     anthResp.Usage.InputTokens,
			CompletionTokens: anthResp.Usage.OutputTokens,
			TotalTokens:      anthResp.Usage.InputTokens + anthResp.Usage.OutputTokens,
		},
	}

	choice := models.OpenAIChoice{
		Index:        0,
		Message:      models.OpenAIMessage{Role: "assistant"},
		FinishReason: mapStopReasonReverse(anthResp.StopReason),
	}

	var textContent string
	for _, block := range anthResp.Content {
		switch block.Type {
		case "text":
			textContent += block.Text
		case "thinking":
			choice.Message.ReasoningContent = block.Thinking
		case "tool_use":
			argsJSON, _ := json.Marshal(block.Input)
			choice.Message.ToolCalls = append(choice.Message.ToolCalls, models.OpenAIToolCall{
				ID:   block.ID,
				Type: "function",
				Function: models.OpenAIToolFunction{
					Name:      block.Name,
					Arguments: string(argsJSON),
				},
			})
		}
	}

	choice.Message.Content = textContent
	openaiResp.Choices = append(openaiResp.Choices, choice)

	return openaiResp, nil
}

// mapStopReasonReverse Anthropic stop_reason → OpenAI finish_reason
func mapStopReasonReverse(reason string) string {
	switch reason {
	case "end_turn":
		return "stop"
	case "tool_use":
		return "tool_calls"
	case "max_tokens":
		return "length"
	default:
		return "stop"
	}
}
