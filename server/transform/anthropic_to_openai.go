package transform

import (
	"encoding/json"
	"fmt"

	"tokenmanager/models"
)

// AnthropicToOpenAI 将 Anthropic Messages 请求转为 OpenAI Chat Completions 请求
// 转换映射：
//
//	Anthropic "system" → OpenAI 首条 system 消息
//	Anthropic "user" → OpenAI "user"（含 text/image 块）
//	Anthropic "assistant" → OpenAI "assistant"（含 text/tool_calls）
//	Anthropic "tool_result" → OpenAI "tool"
//	Anthropic thinking.budget_tokens → OpenAI reasoning_effort
//	Anthropic input_schema → OpenAI function.parameters
func AnthropicToOpenAI(req *models.AnthropicRequest) (*models.OpenAIRequest, error) {
	openaiReq := &models.OpenAIRequest{
		Model:    req.Model,
		Stream:   req.Stream,
		Messages: make([]models.OpenAIMessage, 0),
	}
	if req.Stream {
		openaiReq.StreamOptions = &models.OpenAIStreamOptions{IncludeUsage: true}
	}

	if req.MaxTokens > 0 {
		openaiReq.MaxTokens = &req.MaxTokens
	}

	openaiReq.Temperature = req.Temperature
	openaiReq.TopP = req.TopP
	if len(req.StopSequences) > 0 {
		openaiReq.Stop = req.StopSequences
	}

	// system → 首条 system 消息
	if req.System != nil {
		sysContent := systemToString(req.System)
		if sysContent != "" {
			openaiReq.Messages = append(openaiReq.Messages, models.OpenAIMessage{
				Role:    "system",
				Content: sysContent,
			})
		}
	}

	// tools: Anthropic input_schema → OpenAI function.parameters
	if len(req.Tools) > 0 {
		openaiReq.Tools = make([]models.OpenAITool, 0, len(req.Tools))
		for _, t := range req.Tools {
			openaiReq.Tools = append(openaiReq.Tools, models.OpenAITool{
				Type: "function",
				Function: models.OpenAIToolFunc{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.InputSchema,
				},
			})
		}
	}

	// thinking.budget_tokens → reasoning_effort
	if req.Thinking != nil && req.Thinking.BudgetTokens > 0 {
		switch {
		case req.Thinking.BudgetTokens <= 1024:
			openaiReq.ReasoningEffort = "low"
		case req.Thinking.BudgetTokens <= 4096:
			openaiReq.ReasoningEffort = "medium"
		case req.Thinking.BudgetTokens <= 16384:
			openaiReq.ReasoningEffort = "high"
		default:
			openaiReq.ReasoningEffort = "xhigh"
		}
	}

	for _, msg := range req.Messages {
		openaiMsgs, err := convertAnthropicMessage(msg)
		if err != nil {
			return nil, err
		}
		openaiReq.Messages = append(openaiReq.Messages, openaiMsgs...)
	}

	return openaiReq, nil
}

// systemToString 将 Anthropic system 转为纯文本：支持 string 和 []ContentBlock
func systemToString(system interface{}) string {
	switch v := system.(type) {
	case string:
		return v
	case []interface{}:
		var result string
		for _, block := range v {
			b, ok := block.(map[string]interface{})
			if !ok {
				continue
			}
			if b["type"] == "text" {
				if text, ok := b["text"].(string); ok {
					if result != "" {
						result += "\n"
					}
					result += text
				}
			}
		}
		return result
	}
	return ""
}

// convertAnthropicMessage 按角色转换单条 Anthropic 消息
func convertAnthropicMessage(msg models.AnthropicMessage) ([]models.OpenAIMessage, error) {
	switch msg.Role {
	case "user":
		return convertUserMessage(msg)
	case "assistant":
		return convertAssistantMessage(msg)
	default:
		text := extractText(msg.Content)
		return []models.OpenAIMessage{{Role: msg.Role, Content: text}}, nil
	}
}

// convertUserMessage 转换用户消息：text/image 块 → 纯文本或图片数组，tool_result → tool 角色
func convertUserMessage(msg models.AnthropicMessage) ([]models.OpenAIMessage, error) {
	blocks, ok := msg.Content.([]interface{})
	if !ok {
		return []models.OpenAIMessage{{Role: "user", Content: msg.Content}}, nil
	}

	allText := ""
	var toolResults []models.OpenAIMessage
	imageParts := make([]models.OpenAIContentPart, 0)

	for _, block := range blocks {
		b, ok := block.(map[string]interface{})
		if !ok {
			continue
		}
		switch b["type"] {
		case "text":
			text, _ := b["text"].(string)
			allText += text
			imageParts = append(imageParts, models.OpenAIContentPart{Type: "text", Text: text})
		case "image":
			imgPart := convertImageBlock(b)
			if imgPart != nil {
				imageParts = append(imageParts, *imgPart)
			}
		case "tool_result":
			toolCallID, _ := b["tool_use_id"].(string)
			toolContent := extractText(b["content"])
			toolResults = append(toolResults, models.OpenAIMessage{
				Role:       "tool",
				ToolCallID: toolCallID,
				Content:    toolContent,
			})
		}
	}

	if len(toolResults) > 0 {
		return toolResults, nil
	}

	if len(imageParts) > 0 {
		return []models.OpenAIMessage{{Role: "user", Content: imageParts}}, nil
	}
	return []models.OpenAIMessage{{Role: "user", Content: allText}}, nil
}

// convertAssistantMessage 转换助手消息：text + tool_use blocks
func convertAssistantMessage(msg models.AnthropicMessage) ([]models.OpenAIMessage, error) {
	blocks, ok := msg.Content.([]interface{})
	if !ok {
		return []models.OpenAIMessage{{Role: "assistant", Content: msg.Content}}, nil
	}

	var textContent string
	var reasoningContent string
	toolCalls := make([]models.OpenAIToolCall, 0)

	for _, block := range blocks {
		b, ok := block.(map[string]interface{})
		if !ok {
			continue
		}
		switch b["type"] {
		case "text":
			text, _ := b["text"].(string)
			textContent += text
		case "thinking":
			thinking, _ := b["thinking"].(string)
			if thinking != "" {
				reasoningContent = thinking
			}
		case "tool_use":
			id, _ := b["id"].(string)
			name, _ := b["name"].(string)
			argsJSON, _ := json.Marshal(b["input"])
			toolCalls = append(toolCalls, models.OpenAIToolCall{
				ID:   id,
				Type: "function",
				Function: models.OpenAIToolFunction{
					Name:      name,
					Arguments: string(argsJSON),
				},
			})
		}
	}

	return []models.OpenAIMessage{{
		Role:             "assistant",
		Content:          textContent,
		ReasoningContent: reasoningContent,
		ToolCalls:        toolCalls,
	}}, nil
}

// convertImageBlock Anthropic image source → OpenAI image_url
func convertImageBlock(b map[string]interface{}) *models.OpenAIContentPart {
	source, ok := b["source"].(map[string]interface{})
	if !ok {
		return nil
	}
	mediaType, _ := source["media_type"].(string)
	data, _ := source["data"].(string)
	if mediaType == "" || data == "" {
		return nil
	}
	url := fmt.Sprintf("data:%s;base64,%s", mediaType, data)
	return &models.OpenAIContentPart{
		Type:     "image_url",
		ImageURL: &models.OpenAIImageURL{URL: url, Detail: "auto"},
	}
}

// extractText 从各种 content 格式中提取纯文本
func extractText(content interface{}) string {
	switch v := content.(type) {
	case string:
		return v
	case []interface{}:
		var result string
		for _, block := range v {
			b, ok := block.(map[string]interface{})
			if !ok {
				continue
			}
			if b["type"] == "text" {
				if text, ok := b["text"].(string); ok {
					result += text
				}
			}
		}
		return result
	}
	return ""
}
