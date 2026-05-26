package models

import (
	"encoding/json"
)

// ============================================================
// Anthropic Messages API 数据结构
// 用于代理 /v1/messages 端点的请求解析和响应构造
// 同时也是格式翻译的目标/源类型
// ============================================================

// AnthropicRequest /v1/messages 请求体
type AnthropicRequest struct {
	Model         string             `json:"model"`
	System        interface{}        `json:"system,omitempty"` // string 或 ContentBlock 数组
	Messages      []AnthropicMessage `json:"messages"`
	MaxTokens     int                `json:"max_tokens"`
	Temperature   *float64           `json:"temperature,omitempty"`
	TopP          *float64           `json:"top_p,omitempty"`
	StopSequences []string           `json:"stop_sequences,omitempty"`
	Stream        bool               `json:"stream,omitempty"`
	Tools         []AnthropicTool    `json:"tools,omitempty"`
	Thinking      *AnthropicThinking `json:"thinking,omitempty"`
	Metadata      interface{}        `json:"metadata,omitempty"`
}

// AnthropicThinking 思考预算
type AnthropicThinking struct {
	Type         string `json:"type"`
	BudgetTokens int    `json:"budget_tokens"`
}

// AnthropicMessage 单条消息
type AnthropicMessage struct {
	Role    string      `json:"role"`    // user / assistant
	Content interface{} `json:"content"` // string 或 []AnthropicContentBlock
}

// AnthropicContentBlock 内容块：text / image / tool_use / tool_result / thinking
type AnthropicContentBlock struct {
	Type      string                `json:"type"`
	Text      string                `json:"text,omitempty"`
	Thinking  string                `json:"thinking,omitempty"`
	Signature string                `json:"signature,omitempty"`
	ID        string                `json:"id,omitempty"`
	Name      string                `json:"name,omitempty"`
	Input     interface{}           `json:"input,omitempty"`
	ToolUseID string                `json:"tool_use_id,omitempty"`
	Content   interface{}           `json:"content,omitempty"`
	IsError   *bool                 `json:"is_error,omitempty"`
	Source    *AnthropicImageSource `json:"source,omitempty"`
}

// AnthropicImageSource 图片源
type AnthropicImageSource struct {
	Type      string `json:"type"`       // base64
	MediaType string `json:"media_type"` // image/png, image/jpeg
	Data      string `json:"data"`       // base64 编码的图片数据
}

// AnthropicTool 工具定义
type AnthropicTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	InputSchema interface{} `json:"input_schema"`
}

// AnthropicResponse /v1/messages 响应体
type AnthropicResponse struct {
	ID           string                  `json:"id"`
	Type         string                  `json:"type"`
	Role         string                  `json:"role"`
	Model        string                  `json:"model"`
	Content      []AnthropicContentBlock `json:"content"`
	StopReason   string                  `json:"stop_reason"`
	StopSequence *string                 `json:"stop_sequence"`
	Usage        AnthropicUsage          `json:"usage"`
	Upstream     json.RawMessage         `json:"_upstream,omitempty"`
}

// AnthropicUsage token 用量
type AnthropicUsage struct {
	InputTokens              int  `json:"input_tokens"`
	OutputTokens             int  `json:"output_tokens"`
	CacheReadInputTokens     *int `json:"cache_read_input_tokens,omitempty"`     // 缓存命中
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens,omitempty"` // 缓存写入
}

// AnthropicSSEEvent 流式 SSE 事件通用结构
// 使用 interface{} 适应不同事件类型的差异字段
type AnthropicSSEEvent struct {
	Type         string      `json:"type"`
	Message      interface{} `json:"message,omitempty"`
	Index        *int        `json:"index,omitempty"`
	Delta        interface{} `json:"delta,omitempty"`
	Usage        interface{} `json:"usage,omitempty"`
	ContentBlock interface{} `json:"content_block,omitempty"`
}
