package transform

import (
	"encoding/json"

	"tokenmanager/models"
)

// OpenAIToAnthropicReq 将 OpenAI Chat Completions 请求转为 Anthropic Messages 请求
// 转换映射：
//
//	OpenAI system 消息 → Anthropic request.system
//	OpenAI user 消息 → Anthropic user（含 text/image 块）
//	OpenAI assistant 消息 → Anthropic assistant（含 text + tool_use 块）
//	OpenAI tool 消息 → Anthropic user + tool_result block
//	OpenAI reasoning_effort → Anthropic thinking.budget_tokens
//	OpenAI function.parameters → Anthropic input_schema
func OpenAIToAnthropicReq(req *models.OpenAIRequest) (*models.AnthropicRequest, error) {
	anthReq := &models.AnthropicRequest{
		Model:    req.Model,
		Stream:   req.Stream,
		Messages: make([]models.AnthropicMessage, 0),
	}

	if req.MaxTokens != nil {
		anthReq.MaxTokens = *req.MaxTokens
	}
	anthReq.Temperature = req.Temperature
	anthReq.TopP = req.TopP

	if stop, ok := req.Stop.([]string); ok {
		anthReq.StopSequences = stop
	}

	// reasoning_effort → thinking.budget_tokens
	if req.ReasoningEffort != "" {
		budget := 0
		switch req.ReasoningEffort {
		case "low":
			budget = 1024
		case "medium":
			budget = 4096
		case "high":
			budget = 16384
		case "xhigh":
			budget = 32768
		}
		if budget > 0 {
			anthReq.Thinking = &models.AnthropicThinking{
				Type:         "enabled",
				BudgetTokens: budget,
			}
		}
	}

	// tools
	for _, t := range req.Tools {
		anthReq.Tools = append(anthReq.Tools, models.AnthropicTool{
			Name:        t.Function.Name,
			Description: t.Function.Description,
			InputSchema: t.Function.Parameters,
		})
	}

	var systemContent []interface{}
	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			systemContent = append(systemContent, map[string]interface{}{
				"type": "text",
				"text": msg.Content,
			})
		case "user":
			anthReq.Messages = append(anthReq.Messages, models.AnthropicMessage{
				Role:    "user",
				Content: openaiContentToAnthropic(msg),
			})
		case "assistant":
			blocks := make([]interface{}, 0)
			if text, ok := msg.Content.(string); ok && text != "" {
				blocks = append(blocks, map[string]interface{}{
					"type": "text",
					"text": text,
				})
			}
			for _, tc := range msg.ToolCalls {
				var input interface{}
				json.Unmarshal([]byte(tc.Function.Arguments), &input)
				blocks = append(blocks, map[string]interface{}{
					"type":  "tool_use",
					"id":    tc.ID,
					"name":  tc.Function.Name,
					"input": input,
				})
			}
			if len(blocks) > 0 {
				anthReq.Messages = append(anthReq.Messages, models.AnthropicMessage{
					Role:    "assistant",
					Content: blocks,
				})
			}
		case "tool":
			anthReq.Messages = append(anthReq.Messages, models.AnthropicMessage{
				Role: "user",
				Content: []interface{}{map[string]interface{}{
					"type":        "tool_result",
					"tool_use_id": msg.ToolCallID,
					"content":     msg.Content,
				}},
			})
		}
	}

	if len(systemContent) > 0 {
		anthReq.System = systemContent
	}

	return anthReq, nil
}

// openaiContentToAnthropic 将 OpenAI 消息内容转为 Anthropic content blocks
// handle string（纯文本）和 []ContentPart（text + image_url）两种格式
func openaiContentToAnthropic(msg models.OpenAIMessage) interface{} {
	switch v := msg.Content.(type) {
	case string:
		return v
	case []interface{}:
		blocks := make([]interface{}, 0, len(v))
		for _, part := range v {
			partMap, ok := part.(map[string]interface{})
			if !ok {
				continue
			}
			switch partMap["type"] {
			case "text":
				blocks = append(blocks, map[string]interface{}{
					"type": "text",
					"text": partMap["text"],
				})
			case "image_url":
				if img, ok := partMap["image_url"].(map[string]interface{}); ok {
					url, _ := img["url"].(string)
					blocks = append(blocks, map[string]interface{}{
						"type": "image",
						"source": map[string]interface{}{
							"type":       "base64",
							"media_type": inferMediaType(url),
							"data":       extractBase64(url),
						},
					})
				}
			}
		}
		return blocks
	}
	return ""
}

// inferMediaType 从 data: URL 中提取 MIME 类型，如 data:image/png;base64,... → image/png
func inferMediaType(url string) string {
	if len(url) > 5 && url[:5] == "data:" {
		end := 5
		for end < len(url) && url[end] != ';' && url[end] != ',' {
			end++
		}
		return url[5:end]
	}
	return "image/png"
}

// extractBase64 从 data: URL 中提取 base64 数据部分
func extractBase64(url string) string {
	for i := 0; i < len(url); i++ {
		if url[i] == ',' {
			return url[i+1:]
		}
	}
	return url
}
