import { useState, useEffect, useRef } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getProviders, deleteProvider, updateProvider, testProviderConnectivity } from '../api/client';
import type { TestConnectivityResponse } from '../api/client';
import { TableSkeleton } from '../components/LoadingSkeleton';
import type { Provider, ProviderFormData } from '../types/api';

/** 根据供应商配置计算其实际接收请求的路径 */
function getEndpoint(p: Provider): string {
  const base = p.base_url.replace(/\/+$/, '');
  let ep: string;
  switch (p.api_format) {
    case 'anthropic': ep = 'v1/messages'; break;
    case 'openai_images': ep = 'v1/images/*'; break;
    case 'openai_responses': ep = 'v1/responses'; break;
    default: ep = 'v1/chat/completions';
  }
  const epParts = ep.split('/');
  if (epParts.length >= 2 && /^v\d+$/.test(epParts[0])) {
    const epVersion = epParts[0];
    const baseParts = base.split('/');
    const hasDiffVersion = baseParts.some((part: string) => /^v\d+$/.test(part) && part !== epVersion);
    if (hasDiffVersion || base.endsWith('/' + epVersion)) {
      ep = epParts.slice(1).join('/');
    }
  }
  const basePath = new URL(base).pathname.replace(/\/+$/, '');
  return basePath + '/' + ep;
}

export default function Providers() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  type TestResult = { status: 'loading' | 'success' | 'error'; message?: string; latency?: number };
  const [testResults, setTestResults] = useState<Record<string, TestResult>>({});
  const timersRef = useRef<Map<string, ReturnType<typeof setTimeout>>>(new Map());

  useEffect(() => {
    return () => { timersRef.current.forEach(t => clearTimeout(t)); };
  }, []);

  const handleTest = async (id: string) => {
    const prev = timersRef.current.get(id);
    if (prev) clearTimeout(prev);

    setTestResults(prev => ({ ...prev, [id]: { status: 'loading' } }));
    try {
      const res: TestConnectivityResponse = await testProviderConnectivity(id);
      const result: TestResult = {
        status: res.success ? 'success' : 'error',
        message: res.message,
        latency: res.latency_ms,
      };
      setTestResults(prev => ({ ...prev, [id]: result }));
      const timer = setTimeout(() => setTestResults(prev => { const next = { ...prev }; delete next[id]; return next; }), 5000);
      timersRef.current.set(id, timer);
    } catch {
      setTestResults(prev => ({ ...prev, [id]: { status: 'error', message: '请求失败' } }));
      const timer = setTimeout(() => setTestResults(prev => { const next = { ...prev }; delete next[id]; return next; }), 5000);
      timersRef.current.set(id, timer);
    }
  };

  const { data: providers, isLoading } = useQuery({
    queryKey: ['providers'],
    queryFn: getProviders,
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteProvider(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['providers'] }),
  });

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) => {
      const target = providers?.find((p: Provider) => p.id === id);
      if (!target) return Promise.reject(new Error('Provider not found'));
      const payload: ProviderFormData = {
        name: target.name,
        base_url: target.base_url,
        api_token: target.api_token,
        api_format: target.api_format,
        models: target.models,
        is_enabled: enabled,
        sort_index: target.sort_index ?? 1,
        in_failover_queue: target.in_failover_queue,
        notes: target.notes,
      };
      return updateProvider(id, payload);
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['providers'] }),
  });

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold text-[var(--text-primary)]">供应商管理</h1>
        <button className="glass-btn flex items-center gap-1.5" onClick={() => navigate('/providers/new')}>
          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M12 4v16m8-8H4"/></svg>
          新建
        </button>
      </div>

      <div className="glass-card p-6">
        <div className="space-y-3">
          {providers?.map((p: Provider) => {
            const modelList: string[] = (() => { try { return JSON.parse(p.models); } catch { return []; } })();
            return (
              <div key={p.id} className="py-4 px-5 rounded-2xl border border-[var(--card-border)] hover:border-[var(--accent)]/30 hover:scale-[1.005] hover:shadow-[0_4px_20px_rgba(0,0,0,0.15)] transition-all duration-300 relative overflow-hidden"
                style={{background: 'var(--row-hover)'}}>
                <div className="flex items-start md:items-center justify-between mb-3.5 gap-2">
                  <div className="flex items-center gap-3.5 min-w-0 flex-1">
                    <button onClick={e => { e.stopPropagation(); toggleMutation.mutate({id: p.id, enabled: !p.is_enabled}); }} className="relative flex items-center justify-center cursor-pointer outline-none">
                      <div className="w-2.5 h-2.5 rounded-full transition-colors duration-300" style={{background: p.is_enabled ? 'var(--success)' : 'var(--text-muted)'}} />
                      {p.is_enabled && <span className="absolute w-4.5 h-4.5 rounded-full bg-[var(--success)] opacity-35 animate-ping" />}
                    </button>
                    <span className="text-[var(--text-primary)] font-extrabold text-sm tracking-tight">{p.name}</span>
                    <span className="text-[var(--text-muted)] text-[10px] font-bold px-2 py-0.5 rounded bg-[var(--input-bg)] border border-[var(--input-border)] uppercase tracking-wider">{p.api_format}</span>
                  </div>
                  <div className="flex items-center gap-1.5 shrink-0">
                    <button className="glass-btn-secondary text-xs py-1.5 px-3 cursor-pointer"
                      onClick={() => handleTest(p.id)} disabled={testResults[p.id]?.status === 'loading'}>
                      {testResults[p.id]?.status === 'loading' ? '测试中...' : '测试'}
                    </button>
                    <button className="glass-btn-secondary text-xs py-1.5 px-3 cursor-pointer" onClick={() => navigate(`/providers/${p.id}`)}>编辑</button>
                    <button className="glass-btn-danger text-xs py-1.5 px-3 cursor-pointer" onClick={() => { if (confirm('确认删除？')) deleteMutation.mutate(p.id); }}>删除</button>
                  </div>
                </div>
                {testResults[p.id] && testResults[p.id].status !== 'loading' && (
                  <div className={`ml-6.5 mb-1 text-xs font-semibold ${testResults[p.id].status === 'success' ? 'text-emerald-400' : 'text-red-400'}`}>
                    {testResults[p.id].message}
                    {testResults[p.id].latency != null && ` (${testResults[p.id].latency}ms)`}
                  </div>
                )}
                <div className="ml-6.5 flex flex-wrap gap-1.5 items-center">
                  {modelList.map((m: string) => (
                    <span key={m} className="text-[10px] font-bold px-2 py-0.5 rounded-full border border-[var(--accent)]/15 shadow-sm" style={{background: 'var(--accent-glow)', color: 'var(--accent)'}}>{m}</span>
                  ))}
                </div>
                <div className="ml-6.5 mt-2.5 text-[10px] text-[var(--text-muted)] font-mono font-bold uppercase tracking-wider">
                  POST {getEndpoint(p)}
                </div>
              </div>
            );
          })}
          {isLoading ? (
            <div className="py-8"><TableSkeleton rows={4} cols={3} /></div>
          ) : (!providers || providers.length === 0) && (
            <p className="text-[var(--text-muted)] text-sm py-8 text-center font-semibold">暂无供应商，点击右上角新建</p>
          )}
        </div>
      </div>
    </div>
  );
}
