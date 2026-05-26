package models

// UsageLog 单次 API 调用的用量记录
type UsageLog struct {
	ID                  int64  `json:"id"`
	RequestID           string `json:"request_id"`
	UserID              int64  `json:"user_id"`
	ProviderID          string `json:"provider_id"`
	ProviderName        string `json:"provider_name"`   // JOIN 查询填充
	Model               string `json:"model"`            // 实际使用的模型名
	RequestModel        string `json:"request_model"`    // 客户端请求的模型名（可能含前缀）
	InputTokens         int64  `json:"input_tokens"`
	OutputTokens        int64  `json:"output_tokens"`
	CacheReadTokens     int64  `json:"cache_read_tokens"`
	CacheCreationTokens int64  `json:"cache_creation_tokens"`
	BillableInputTokens int64  `json:"billable_input_tokens"`
	InputCostUSD        string `json:"input_cost_usd"`       // TEXT 避免浮点精度问题
	OutputCostUSD       string `json:"output_cost_usd"`
	CacheReadCostUSD    string `json:"cache_read_cost_usd"`
	CacheCreationCostUSD string `json:"cache_creation_cost_usd"`
	TotalCostUSD        string `json:"total_cost_usd"`
	LatencyMs           int64  `json:"latency_ms"`
	IsStreaming         bool   `json:"is_streaming"`
	StatusCode          int    `json:"status_code"`
	ErrorMessage        string `json:"error_message,omitempty"`
	CreatedAt           int64  `json:"created_at"`
}

// UsageQuery 用量列表筛选参数
type UsageQuery struct {
	StartDate  string `form:"start_date"`  // 开始时间戳
	EndDate    string `form:"end_date"`    // 结束时间戳
	ProviderID string `form:"provider_id"` // 按供应商筛选
	Model      string `form:"model"`       // 按模型名筛选
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}

// UsageStats 用量汇总统计
type UsageStats struct {
	TotalRequests     int64  `json:"total_requests"`
	TotalCostUSD      string `json:"total_cost_usd"`
	TotalInputTokens  int64  `json:"total_input_tokens"`
	TotalOutputTokens int64  `json:"total_output_tokens"`
}

// DailyUsage 按日/周/小时聚合的趋势数据
type DailyUsage struct {
	Date         string `json:"date"`
	Requests     int64  `json:"requests"`
	CostUSD      string `json:"cost_usd"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
}
