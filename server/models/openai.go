package models

// ============================================================
// OpenAI Chat Completions API 数据结构
// 用于代理 /v1/chat/completions 端点和格式翻译
// ============================================================

// OpenAIRequest /v1/chat/completions 请求体
type OpenAIRequest struct {
	Model               string               `json:"model"`
	Messages            []OpenAIMessage      `json:"messages"`
	MaxTokens           *int                 `json:"max_tokens,omitempty"`
	MaxCompletionTokens *int                 `json:"max_completion_tokens,omitempty"`
	Temperature         *float64             `json:"temperature,omitempty"`
	TopP                *float64             `json:"top_p,omitempty"`
	Stop                interface{}          `json:"stop,omitempty"`
	Stream              bool                 `json:"stream,omitempty"`
	Tools               []OpenAITool         `json:"tools,omitempty"`
	ToolChoice          interface{}          `json:"tool_choice,omitempty"`
	ReasoningEffort     string               `json:"reasoning_effort,omitempty"` // low/medium/high/xhigh
	StreamOptions       *OpenAIStreamOptions `json:"stream_options,omitempty"`
}

// OpenAIStreamOptions 流式选项
type OpenAIStreamOptions struct {
	IncludeUsage bool `json:"include_usage"` // 最后一个 chunk 返回 usage
}

// OpenAIMessage 消息体
type OpenAIMessage struct {
	Role             string           `json:"role"`                        // system/user/assistant/tool
	Content          interface{}      `json:"content"`                     // string 或 []ContentPart
	ReasoningContent string           `json:"reasoning_content,omitempty"` // DeepSeek 推理内容
	Name             string           `json:"name,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string           `json:"tool_call_id,omitempty"`
}

// OpenAIContentPart 多格式内容块（文本/图片）
type OpenAIContentPart struct {
	Type     string          `json:"type"` // text / image_url
	Text     string          `json:"text,omitempty"`
	ImageURL *OpenAIImageURL `json:"image_url,omitempty"`
}

// OpenAIImageURL 图片 URL
type OpenAIImageURL struct {
	URL    string `json:"url"`              // base64 data URL 或 HTTP URL
	Detail string `json:"detail,omitempty"` // auto/low/high
}

// OpenAIToolCall 工具调用
type OpenAIToolCall struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"` // function
	Function OpenAIToolFunction `json:"function"`
}

// OpenAIToolFunction 工具调用函数
type OpenAIToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON 字符串
}

// OpenAITool 工具定义
type OpenAITool struct {
	Type     string         `json:"type"` // function
	Function OpenAIToolFunc `json:"function"`
}

// OpenAIToolFunc 工具函数定义
type OpenAIToolFunc struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Parameters  interface{} `json:"parameters,omitempty"`
}

// OpenAIResponse /v1/chat/completions 响应体
type OpenAIResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Model   string         `json:"model"`
	Choices []OpenAIChoice `json:"choices"`
	Usage   OpenAIUsage    `json:"usage"`
}

// OpenAIChoice 响应选项
type OpenAIChoice struct {
	Index        int           `json:"index"`
	Message      OpenAIMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

// OpenAIUsage token 用量
// 兼容多供应商字段命名差异：
//
//	标准 OpenAI:       prompt_tokens, completion_tokens, prompt_tokens_details.cached_tokens
//	DeepSeek:          + prompt_cache_hit_tokens, prompt_cache_miss_tokens
//	BLTCY:             + claude_cache_creation_5_m_tokens, claude_cache_creation_1_h_tokens
//	某些 Anthropic 兼容: + input_tokens, output_tokens
type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`

	// 标准 OpenAI 子详情
	PromptTokensDetails     *OpenAIPromptTokensDetails     `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails *OpenAICompletionTokensDetails `json:"completion_tokens_details,omitempty"`

	// DeepSeek 风格：顶层缓存字段
	PromptCacheHitTokens  *int `json:"prompt_cache_hit_tokens,omitempty"`
	PromptCacheMissTokens *int `json:"prompt_cache_miss_tokens,omitempty"`

	// BLTCY 风格：Claude 兼容缓存字段
	ClaudeCacheCreation5MTokens *int `json:"claude_cache_creation_5_m_tokens,omitempty"`
	ClaudeCacheCreation1HTokens *int `json:"claude_cache_creation_1_h_tokens,omitempty"`

	// 部分供应商同时发 input_tokens/output_tokens（Anthropic 兼容）
	InputTokens  *int `json:"input_tokens,omitempty"`
	OutputTokens *int `json:"output_tokens,omitempty"`
}

// OpenAIPromptTokensDetails prompt tokens 详细分解
type OpenAIPromptTokensDetails struct {
	CachedTokens int  `json:"cached_tokens"`
	TextTokens   *int `json:"text_tokens,omitempty"`
	AudioTokens  *int `json:"audio_tokens,omitempty"`
	ImageTokens  *int `json:"image_tokens,omitempty"`
}

// OpenAICompletionTokensDetails completion tokens 详细分解
type OpenAICompletionTokensDetails struct {
	ReasoningTokens          int  `json:"reasoning_tokens"`
	AcceptedPredictionTokens *int `json:"accepted_prediction_tokens,omitempty"`
	RejectedPredictionTokens *int `json:"rejected_prediction_tokens,omitempty"`
	AudioTokens              *int `json:"audio_tokens,omitempty"`
	TextTokens               *int `json:"text_tokens,omitempty"`
}

// OpenAIStreamChunk 流式 SSE 数据块
type OpenAIStreamChunk struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Model   string               `json:"model"`
	Choices []OpenAIStreamChoice `json:"choices"`
	Usage   *OpenAIUsage         `json:"usage,omitempty"` // 最后一个 chunk 带完整 usage
}

// OpenAIStreamChoice 流式选项
type OpenAIStreamChoice struct {
	Index        int               `json:"index"`
	Delta        OpenAIStreamDelta `json:"delta"`
	FinishReason *string           `json:"finish_reason"`
}

// OpenAIStreamDelta 流式 delta 内容
type OpenAIStreamDelta struct {
	Role             string                `json:"role,omitempty"`
	Content          string                `json:"content,omitempty"`
	ReasoningContent string                `json:"reasoning_content,omitempty"` // DeepSeek 推理内容
	ToolCalls        []OpenAIDeltaToolCall `json:"tool_calls,omitempty"`
}

// OpenAIDeltaToolCall 流式工具调用 delta
type OpenAIDeltaToolCall struct {
	Index    int                 `json:"index"`
	ID       string              `json:"id,omitempty"`
	Type     string              `json:"type,omitempty"`
	Function OpenAIDeltaFunction `json:"function,omitempty"`
}

// OpenAIDeltaFunction 工具调用函数 delta
type OpenAIDeltaFunction struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}
