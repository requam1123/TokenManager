import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { getProviders, getUsageList } from '../api/client';
import { fmt } from '../utils/format';
import { TableSkeleton } from '../components/LoadingSkeleton';
import type { Provider, UsageLog } from '../types/api';

export default function Usage() {
  const [page, setPage] = useState(1);
  const [provider, setProvider] = useState('');
  const [model, setModel] = useState('');

  const { data: providers } = useQuery({
    queryKey: ['providers'],
    queryFn: getProviders,
  });

  const currentProvider = providers?.find((p: Provider) => p.id === provider);
  let modelOptions: string[] = [];
  try {
    if (currentProvider?.models) modelOptions = JSON.parse(currentProvider.models);
  } catch {}

  const { data, isLoading } = useQuery({
    queryKey: ['usage', page, provider, model],
    queryFn: () => getUsageList({ page, pageSize: 20, providerId: provider || undefined, model: model || undefined }),
  });

  return (
    <div>
      <h1 className="text-2xl font-bold text-[var(--text-primary)] mb-6">用量记录</h1>

      <div className="glass-card p-4 mb-6 flex gap-3 flex-wrap items-center">
        <select value={provider} onChange={e => { setProvider(e.target.value); setModel(''); setPage(1); }}
          className="bg-[var(--input-bg)] text-[var(--text-primary)] text-xs py-1 px-2 rounded-lg border-0 cursor-pointer">
          <option value="">全部供应商</option>
          {providers?.map((p: Provider) => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
        <select value={model} onChange={e => { setModel(e.target.value); setPage(1); }}
          className="bg-[var(--input-bg)] text-[var(--text-primary)] text-xs py-1 px-2 rounded-lg border-0 cursor-pointer"
          disabled={!provider}>
          <option value="">{provider ? '全部模型' : '请先选供应商'}</option>
          {modelOptions.map((m: string) => <option key={m} value={m}>{m}</option>)}
        </select>
        <span className="text-[var(--text-muted)] text-sm ml-auto">共 {data?.total || 0} 条</span>
      </div>

      <div className="glass-card overflow-hidden">
        <div className="overflow-x-auto">
        <table className="w-full text-sm whitespace-nowrap">
          <thead>
            <tr className="text-[var(--text-muted)] text-[10px] uppercase tracking-widest font-extrabold border-b border-[var(--divider)]">
              <th className="p-4 text-left">时间</th>
              <th className="p-4 text-left">供应商</th>
              <th className="p-4 text-left">模型</th>
              <th className="p-4 text-right">输入</th>
              <th className="p-4 text-right">缓存命中</th>
              <th className="p-4 text-right">输出</th>
              <th className="p-4 text-right">延迟</th>
              <th className="p-4 text-center">类型</th>
              <th className="p-4 text-center">状态</th>
            </tr>
          </thead>
          <tbody>
            {isLoading ? (
              <tr><td colSpan={9} className="p-4"><TableSkeleton rows={8} cols={5} /></td></tr>
            ) : data?.data?.map((log: UsageLog) => (
              <tr key={log.id} className="hover:bg-[var(--glass-hover)] transition-colors duration-200">
                <td className="p-4 text-[var(--text-muted)] whitespace-nowrap text-xs">{new Date(log.created_at * 1000).toLocaleString()}</td>
                <td className="p-4 text-[var(--text-primary)] font-bold text-xs">{log.provider_name || '-'}</td>
                <td className="p-4 text-[var(--text-primary)] font-mono text-xs">{log.model}</td>
                <td className="p-4 text-right text-xs font-semibold" style={{color: 'var(--accent)'}}>{fmt(log.billable_input_tokens ?? log.input_tokens)}</td>
                <td className="p-4 text-right text-xs text-[var(--text-muted)] font-medium">{log.cache_read_tokens > 0 ? fmt(log.cache_read_tokens) : '-'}</td>
                <td className="p-4 text-right text-xs font-semibold" style={{color: 'var(--accent-secondary)'}}>{fmt(log.output_tokens)}</td>
                <td className="p-4 text-right text-[var(--text-muted)] text-xs font-mono">{log.latency_ms}ms</td>
                <td className="p-4 text-center">
                  <span className={`text-[10px] px-2 py-0.5 rounded font-bold border ${log.is_streaming ? 'bg-sky-500/10 text-sky-400 border-sky-500/15' : 'bg-amber-500/10 text-amber-400 border-amber-500/15'}`}>
                    {log.is_streaming ? '流式' : '批量'}
                  </span>
                </td>
                <td className="p-4 text-center">
                  <span className={`text-xs px-2.5 py-0.5 rounded-full font-extrabold border ${
                    log.status_code === 200
                      ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20 shadow-[0_0_8px_rgba(16,185,129,0.08)]'
                      : 'bg-red-500/10 text-red-400 border-red-500/20 shadow-[0_0_8px_rgba(239,68,68,0.08)]'
                  }`}>{log.status_code}</span>
                </td>
              </tr>
            ))}
            {(!data?.data || data.data.length === 0) && !isLoading && (
              <tr><td colSpan={9} className="p-12 text-center text-[var(--text-muted)]">暂无用量数据</td></tr>
            )}
          </tbody>
        </table>
        </div>
      </div>

      {data && data.total > 20 && (
        <div className="flex justify-center gap-3 mt-6">
          <button className="glass-btn-secondary hover:scale-[1.02] active:scale-[0.98] transition-all cursor-pointer text-xs" disabled={page <= 1} onClick={() => setPage(p => p - 1)}>上一页</button>
          <span className="text-[var(--text-muted)] py-2 text-xs font-bold">第 {page} 页</span>
          <button className="glass-btn-secondary hover:scale-[1.02] active:scale-[0.98] transition-all cursor-pointer text-xs" onClick={() => setPage(p => p + 1)}>下一页</button>
        </div>
      )}
    </div>
  );
}
