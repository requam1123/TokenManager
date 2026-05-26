import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { getProviders, getUsageStats, getUsageDaily } from '../api/client';
import { fmt } from '../utils/format';
import { CardSkeleton, ChartSkeleton } from '../components/LoadingSkeleton';
import type { Provider, GroupBy } from '../types/api';

function todayStart() { const d = new Date(); d.setHours(0,0,0,0); return Math.floor(d.getTime()/1000); }
function weekStart() { const d = new Date(); const day = d.getDay(); d.setDate(d.getDate() - (day === 0 ? 6 : day - 1)); d.setHours(0,0,0,0); return Math.floor(d.getTime()/1000); }

export default function Dashboard() {
  const [groupBy, setGroupBy] = useState<GroupBy>('hour');
  const [days, setDays] = useState(() => { try { return Number(localStorage.getItem('dashboard-days')) || 3; } catch { return 3; } });
  const [filterProvider, setFilterProvider] = useState('');
  const [filterModel, setFilterModel] = useState('');

  const { data: todayStats } = useQuery({ queryKey: ['usage-stats-today'], queryFn: () => getUsageStats(todayStart()), refetchInterval: 30000 });
  const { data: weekStats } = useQuery({ queryKey: ['usage-stats-week'], queryFn: () => getUsageStats(weekStart()), refetchInterval: 30000 });
  const { data: daily, isLoading: dailyLoading } = useQuery({
    queryKey: ['usage-daily', groupBy, days, filterProvider, filterModel],
    queryFn: () => getUsageDaily({ groupBy, days: groupBy === 'hour' ? days : undefined, providerId: filterProvider || undefined, model: filterModel || undefined }).then(d => d.reverse()),
  });
  const { data: providers, isLoading: providersLoading } = useQuery({ queryKey: ['providers'], queryFn: getProviders });

  const currentProvider = providers?.find((p: Provider) => p.id === filterProvider);
  let modelOptions: string[] = [];
  try { if (currentProvider?.models) modelOptions = JSON.parse(currentProvider.models); } catch {}

  const METRICS = [
    {
      label: '今日请求数',
      value: todayStats?.total_requests || 0,
      color: 'var(--accent)',
      icon: (
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
        </svg>
      ),
      glow: 'shadow-[0_0_15px_rgba(99,102,241,0.08)] border-[rgba(99,102,241,0.15)]'
    },
    {
      label: '今日消耗 Token',
      value: (todayStats?.total_input_tokens || 0) + (todayStats?.total_output_tokens || 0),
      color: '#818cf8',
      icon: (
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 14h.01M12 14h.01M15 11h.01M12 11h.01M9 11h.01M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
        </svg>
      ),
      glow: 'shadow-[0_0_15px_rgba(129,140,248,0.08)] border-[rgba(129,140,248,0.15)]'
    },
    {
      label: '本周请求数',
      value: weekStats?.total_requests || 0,
      color: 'var(--success)',
      icon: (
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2m0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
        </svg>
      ),
      glow: 'shadow-[0_0_15px_rgba(34,197,94,0.08)] border-[rgba(34,197,94,0.15)]'
    },
    {
      label: '本周消耗 Token',
      value: (weekStats?.total_input_tokens || 0) + (weekStats?.total_output_tokens || 0),
      color: '#c084fc',
      icon: (
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4m0 5c0 2.21-3.582 4-8 4s-8-1.79-8-4" />
        </svg>
      ),
      glow: 'shadow-[0_0_15px_rgba(192,132,252,0.08)] border-[rgba(192,132,252,0.15)]'
    },
    {
      label: '活跃供应商',
      value: providers?.filter((p: Provider) => p.is_enabled).length || 0,
      color: 'var(--text-primary)',
      icon: (
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
        </svg>
      ),
      glow: 'shadow-[0_0_15px_rgba(255,255,255,0.02)] border-[var(--card-border)]'
    }
  ];

  return (
    <div>
      <h1 className="text-2xl font-extrabold text-[var(--text-primary)] mb-6 tracking-tight" style={{ fontFamily: "'Outfit', sans-serif" }}>仪表盘</h1>

      {providersLoading ? <CardSkeleton /> : (
        <div className="grid grid-cols-2 md:grid-cols-5 gap-3 md:gap-4 mb-8">
          {METRICS.map(c => (
            <div key={c.label} className={`glass-card p-4 md:p-5 flex flex-col justify-between hover:scale-[1.02] transition-all duration-300 relative overflow-hidden ${c.glow}`}>
            <div className="flex items-center justify-between mb-3">
              <span className="text-[var(--text-muted)] text-[9px] uppercase tracking-widest font-extrabold">{c.label}</span>
              <div className="p-1.5 rounded-xl text-xs flex items-center justify-center" style={{ background: `${c.color}15`, color: c.color }}>
                {c.icon}
              </div>
            </div>
            <div>
              <p className="text-2xl font-extrabold tracking-tight" style={{ color: c.color, fontFamily: "'Outfit', sans-serif" }}>{fmt(c.value)}</p>
            </div>
          </div>
        ))}
      </div>
      )}

      {/* 请求次数 */}
      <div className="glass-card p-6 mb-6">
        <div className="flex items-center justify-between mb-6 flex-wrap gap-2">
          <h2 className="text-lg font-bold text-[var(--text-primary)]" style={{ fontFamily: "'Outfit', sans-serif" }}>请求趋势分析</h2>
          <div className="flex flex-col md:flex-row items-start md:items-center gap-2 flex-wrap w-full md:w-auto">
            <select value={filterProvider} onChange={e => { setFilterProvider(e.target.value); setFilterModel(''); }} className="bg-[var(--input-bg)] text-[var(--text-primary)] text-xs py-1.5 px-2.5 rounded-xl border border-[var(--input-border)] w-full md:w-auto md:max-w-[140px] cursor-pointer outline-none focus:border-[var(--accent)] transition-all">
              <option value="">全部供应商</option>
              {providers?.map((p: Provider) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
            {modelOptions.length>0 && (
              <select value={filterModel} onChange={e => setFilterModel(e.target.value)} className="bg-[var(--input-bg)] text-[var(--text-primary)] text-xs py-1.5 px-2.5 rounded-xl border border-[var(--input-border)] w-full md:w-auto md:max-w-[140px] cursor-pointer outline-none focus:border-[var(--accent)] transition-all">
                <option value="">全部模型</option>
                {modelOptions.map((m: string) => <option key={m} value={m}>{m}</option>)}
              </select>
            )}
            <div className="flex gap-1.5 flex-shrink-0">
              {(['day','week','hour'] as GroupBy[]).map(g => (
                <button key={g} onClick={() => setGroupBy(g)} className={`px-2.5 py-1.5 text-xs rounded-xl font-bold transition-all cursor-pointer border whitespace-nowrap ${groupBy===g?'bg-[var(--accent)]/15 text-[var(--accent)] border-[var(--accent)]/30 shadow-sm':'bg-[var(--input-bg)] text-[var(--text-secondary)] border-[var(--input-border)] hover:border-[var(--accent)]/30 hover:text-[var(--text-primary)]'}`}>
                  {g==='day'?'每日':g==='week'?'每周':'每小时'}
                </button>
              ))}
            </div>
            {groupBy === 'hour' && (
              <div className="flex items-center gap-1.5 bg-[var(--input-bg)] px-2.5 py-1.5 rounded-xl border border-[var(--input-border)] flex-shrink-0">
                <span className="text-[var(--text-muted)] text-xs font-semibold">近</span>
                <select value={days} onChange={e => { const v = Number(e.target.value); setDays(v); localStorage.setItem('dashboard-days', String(v)); }} className="bg-transparent text-[var(--text-primary)] text-xs py-1 px-1 rounded border-0 text-center cursor-pointer outline-none font-bold">
                  {[1,2,3,4,5,6,7].map(d => <option key={d} value={d} className="bg-[var(--bg-mid)]">{d}</option>)}
                </select>
                <span className="text-[var(--text-muted)] text-xs font-semibold">天</span>
              </div>
            )}
          </div>
        </div>
        {dailyLoading ? <ChartSkeleton /> : daily?.length && daily.length>0 ? (
          <ResponsiveContainer width="100%" height={260}>
            <AreaChart data={daily}>
              <defs>
                <linearGradient id="colorRequests" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="var(--accent)" stopOpacity={0.25}/>
                  <stop offset="95%" stopColor="var(--accent)" stopOpacity={0}/>
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="var(--divider)" vertical={false}/>
              <XAxis dataKey="date" stroke="var(--text-muted)" fontSize={11} tickLine={false} axisLine={false} dy={8}/>
              <YAxis stroke="var(--text-muted)" fontSize={11} allowDecimals={false} tickLine={false} axisLine={false} dx={-8}/>
              <Tooltip
                contentStyle={{
                  background: 'var(--card-bg)',
                  backdropFilter: 'blur(20px)',
                  WebkitBackdropFilter: 'blur(20px)',
                  border: '1px solid var(--card-border)',
                  borderRadius: '14px',
                  color: 'var(--text-primary)',
                  fontSize: '12px',
                  boxShadow: '0 10px 25px -5px rgba(0, 0, 0, 0.3)'
                }}
                itemStyle={{ color: 'var(--text-primary)' }}
                labelStyle={{ color: 'var(--text-secondary)', fontWeight: 700 }}
              />
              <Area type="monotone" dataKey="requests" name="请求数" stroke="var(--accent)" strokeWidth={2.5} fillOpacity={1} fill="url(#colorRequests)" dot={{r:3, strokeWidth:1, fill:"var(--bg-mid)"}} activeDot={{r:5, strokeWidth:1}}/>
            </AreaChart>
          </ResponsiveContainer>
        ) : <p className="text-[var(--text-muted)] text-sm py-12 text-center">暂无用量数据</p>}
      </div>

      {/* Token 用量 */}
      <div className="glass-card p-6 mb-6">
        <h2 className="text-lg font-bold text-[var(--text-primary)] mb-6" style={{ fontFamily: "'Outfit', sans-serif" }}>Token 消耗分析</h2>
        {dailyLoading ? <ChartSkeleton /> : daily?.length && daily.length>0 ? (
          <ResponsiveContainer width="100%" height={260}>
            <AreaChart data={daily}>
              <defs>
                <linearGradient id="colorInput" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="var(--accent)" stopOpacity={0.2}/>
                  <stop offset="95%" stopColor="var(--accent)" stopOpacity={0}/>
                </linearGradient>
                <linearGradient id="colorOutput" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="var(--accent-secondary)" stopOpacity={0.2}/>
                  <stop offset="95%" stopColor="var(--accent-secondary)" stopOpacity={0}/>
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="var(--divider)" vertical={false}/>
              <XAxis dataKey="date" stroke="var(--text-muted)" fontSize={11} tickLine={false} axisLine={false} dy={8}/>
              <YAxis stroke="var(--text-muted)" fontSize={11} tickLine={false} axisLine={false} dx={-8}/>
              <Tooltip
                contentStyle={{
                  background: 'var(--card-bg)',
                  backdropFilter: 'blur(20px)',
                  WebkitBackdropFilter: 'blur(20px)',
                  border: '1px solid var(--card-border)',
                  borderRadius: '14px',
                  color: 'var(--text-primary)',
                  fontSize: '12px',
                  boxShadow: '0 10px 25px -5px rgba(0, 0, 0, 0.3)'
                }}
                itemStyle={{ color: 'var(--text-primary)' }}
                labelStyle={{ color: 'var(--text-secondary)', fontWeight: 700 }}
              />
              <Area type="monotone" dataKey="input_tokens" name="输入 Token" stroke="var(--accent)" strokeWidth={2.5} fillOpacity={1} fill="url(#colorInput)" dot={{r:2.5, strokeWidth:1, fill:"var(--bg-mid)"}}/>
              <Area type="monotone" dataKey="output_tokens" name="输出 Token" stroke="var(--accent-secondary)" strokeWidth={2.5} fillOpacity={1} fill="url(#colorOutput)" dot={{r:2.5, strokeWidth:1, fill:"var(--bg-mid)"}}/>
            </AreaChart>
          </ResponsiveContainer>
        ) : <p className="text-[var(--text-muted)] text-sm py-12 text-center">暂无用量数据</p>}
      </div>

      {/* 供应商状态 */}
      <div className="glass-card p-6">
        <h2 className="text-lg font-bold text-[var(--text-primary)] mb-4" style={{ fontFamily: "'Outfit', sans-serif" }}>供应商运行状态</h2>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          {providers?.map((p: Provider) => (
            <div key={p.id} className="flex items-center justify-between py-3.5 px-4 rounded-xl border border-[var(--card-border)] hover:bg-[var(--glass-hover)] transition-all duration-200" style={{background:'var(--row-hover)'}}>
              <div className="flex items-center gap-3">
                <div className="w-2 h-2 rounded-full relative flex items-center justify-center" style={{background:p.is_enabled?'var(--success)':'var(--text-muted)'}}>
                  {p.is_enabled && <span className="absolute w-4 h-4 rounded-full bg-[var(--success)] opacity-35 animate-ping" />}
                </div>
                <span className="text-[var(--text-primary)] font-bold text-sm">{p.name}</span>
                <span className="text-[var(--text-muted)] text-[10px] font-bold px-2 py-0.5 rounded bg-[var(--input-bg)] border border-[var(--input-border)] uppercase tracking-wider">{p.api_format}</span>
              </div>
              <span className="text-[var(--text-muted)] text-xs truncate max-w-[150px] md:max-w-[200px] font-mono">{p.base_url}</span>
            </div>
          ))}
          {(!providers||providers.length===0) && <p className="text-[var(--text-muted)] text-sm py-4 text-center col-span-2">暂无供应商</p>}
        </div>
      </div>
    </div>
  );
}
