package models

// Provider 上游供应商模型
type Provider struct {
	ID              string `json:"id"`
	Name            string `json:"name"`             // 唯一标识名（URL 路径路由用）
	BaseURL         string `json:"base_url"`         // 上游 API 基础地址
	APIToken        string `json:"api_token"`        // 上游 API key
	APIFormat       string `json:"api_format"`       // api 格式：anthropic/openai_chat/openai_responses/openai_images
	Models          string `json:"models"`           // JSON 数组字符串，如 ["model-a","model-b"]
	InFailoverQueue bool   `json:"in_failover_queue"`
	SortIndex       *int   `json:"sort_index"`       // 排序权重，越小越优先
	IsEnabled       bool   `json:"is_enabled"`
	Notes           string `json:"notes"`
	UserID          int64  `json:"user_id"`          // 所属用户 ID，用于隔离
	CreatedAt       int64  `json:"created_at"`
	UpdatedAt       int64  `json:"updated_at"`
}

// API 格式常量
const (
	APIFormatAnthropic       = "anthropic"
	APIFormatOpenAIChat      = "openai_chat"
	APIFormatOpenAIResponses = "openai_responses"
	APIFormatOpenAIImages    = "openai_images"
)
