/**
 * 类型安全的 API 客户端。
 * 所有 API 调用通过此模块的具名函数发出，确保请求/响应类型正确。
 * 401 响应自动清除 token 并跳转登录页。
 */
import axios from 'axios';
import type {
  Provider,
  ProviderFormData,
  UsageLog,
  UsageStats,
  DailyUsage,
  PaginatedResponse,
  User,
  GroupBy,
} from '../types/api';

const api = axios.create({ baseURL: '/api' });

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(err);
  }
);

// ---- Auth ----

export function login(username: string, password: string) {
  return api.post<{ token: string }>('/auth/login', { username, password });
}

export function register(username: string, password: string, inviteCode: string) {
  return api.post('/auth/register', { username, password, invite_code: inviteCode });
}

// ---- Providers ----

export function getProviders() {
  return api.get<Provider[]>('/providers').then(r => r.data);
}

export function getProviderById(id: string) {
  return api.get<Provider>(`/providers/${id}`).then(r => r.data);
}

export function createProvider(data: ProviderFormData) {
  return api.post<Provider>('/providers', data).then(r => r.data);
}

export function updateProvider(id: string, data: ProviderFormData) {
  return api.put<Provider>(`/providers/${id}`, data).then(r => r.data);
}

export function deleteProvider(id: string) {
  return api.delete(`/providers/${id}`);
}

// ---- Provider Tools ----

export interface FetchModelsResponse {
  models: string[];
  error?: string;
}

export interface TestConnectivityResponse {
  success: boolean;
  message: string;
  latency_ms: number;
}

export function fetchProviderModels(params: {
  base_url: string;
  api_token: string;
  api_format: string;
}): Promise<FetchModelsResponse> {
  return api.post<FetchModelsResponse>('/providers/fetch-models', params).then(r => r.data);
}

export function testProviderConnectivity(id: string): Promise<TestConnectivityResponse> {
  return api.post<TestConnectivityResponse>(`/providers/${id}/test`).then(r => r.data);
}

// ---- Usage ----

interface UsageListParams {
  page: number;
  pageSize?: number;
  providerId?: string;
  model?: string;
}

export function getUsageList(params: UsageListParams) {
  return api.get<PaginatedResponse<UsageLog>>('/usage', {
    params: {
      page: params.page,
      page_size: params.pageSize ?? 20,
      provider_id: params.providerId || undefined,
      model: params.model || undefined,
    },
  }).then(r => r.data);
}

export function getUsageStats(startDate?: number) {
  return api.get<UsageStats>('/usage/stats', {
    params: startDate ? { start_date: startDate } : undefined,
  }).then(r => r.data);
}

interface DailyParams {
  groupBy: GroupBy;
  days?: number;
  providerId?: string;
  model?: string;
}

export function getUsageDaily(params: DailyParams) {
  return api.get<DailyUsage[]>('/usage/daily', {
    params: {
      group_by: params.groupBy,
      days: params.groupBy === 'hour' ? params.days : undefined,
      provider_id: params.providerId || undefined,
      model: params.model || undefined,
    },
  }).then(r => r.data);
}

// ---- Users (admin) ----

export function getUsers() {
  return api.get<User[]>('/users').then(r => r.data);
}

export default api;
