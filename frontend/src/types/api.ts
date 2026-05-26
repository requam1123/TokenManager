/**
 * 前后端共享类型定义，与后端 Go model 一一对应。
 * 修改后端模型字段时需同步更新此文件。
 */

/** API 格式常量，对应后端 models.APIFormat* */
export type APIFormat = 'anthropic' | 'openai_chat' | 'openai_responses' | 'openai_images';

/** 供应商，对应后端 models.Provider */
export interface Provider {
  id: string;
  name: string;
  base_url: string;
  api_token: string;
  api_format: APIFormat;
  models: string; // JSON 数组字符串，如 '["gpt-4","claude-3"]'
  in_failover_queue: boolean;
  sort_index: number | null;
  is_enabled: boolean;
  notes: string;
  user_id: number;
  created_at: number;
  updated_at: number;
}

/** 创建/更新供应商时的请求体 */
export interface ProviderFormData {
  name: string;
  base_url: string;
  api_token: string;
  api_format: string;
  models: string;
  is_enabled: boolean;
  sort_index: number;
  in_failover_queue: boolean;
  notes: string;
}

/** 用量记录，对应后端 models.UsageLog */
export interface UsageLog {
  id: number;
  request_id: string;
  user_id: number;
  provider_id: string;
  provider_name: string;
  model: string;
  request_model: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_creation_tokens: number;
  billable_input_tokens: number;
  input_cost_usd: string;
  output_cost_usd: string;
  cache_read_cost_usd: string;
  cache_creation_cost_usd: string;
  total_cost_usd: string;
  latency_ms: number;
  is_streaming: boolean;
  status_code: number;
  error_message?: string;
  created_at: number;
}

/** 用量统计汇总，对应后端 models.UsageStats */
export interface UsageStats {
  total_requests: number;
  total_cost_usd: string;
  total_input_tokens: number;
  total_output_tokens: number;
}

/** 趋势数据点，对应后端 models.DailyUsage */
export interface DailyUsage {
  date: string;
  requests: number;
  cost_usd: string;
  input_tokens: number;
  output_tokens: number;
}

/** 分页响应信封 */
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}

/** 用户信息，对应后端 models.User（不含 password_hash） */
export interface User {
  id: number;
  username: string;
  email: string;
  role: 'admin' | 'user';
  created_at: number;
  updated_at: number;
}

/** 时间粒度选项 */
export type GroupBy = 'hour' | 'day' | 'week';
