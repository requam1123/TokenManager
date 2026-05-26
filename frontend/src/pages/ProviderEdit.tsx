import { useState, useEffect, useMemo } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { getProviders, createProvider, updateProvider } from '../api/client';
import type { Provider, ProviderFormData } from '../types/api';
import { AxiosError } from 'axios';
import ModelPickerModal from '../components/ModelPickerModal';

const FORMAT_OPTIONS = ['openai_chat', 'openai_responses', 'anthropic', 'openai_images'];

const emptyForm: Omit<ProviderFormData, 'models'> = {
  name: '', base_url: '', api_token: '', api_format: 'openai_chat',
  is_enabled: true, sort_index: 1, in_failover_queue: false, notes: '',
};

interface ModelEntry { id: string; value: string }
let nextModelId = 0;
function makeEntry(value: string): ModelEntry {
  return { id: String(++nextModelId), value };
}

export default function ProviderEdit() {
  const { id } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const isEdit = id !== 'new';
  const [form, setForm] = useState(emptyForm);
  const [modelEntries, setModelEntries] = useState<ModelEntry[]>([makeEntry('')]);
  const [showKey, setShowKey] = useState(false);
  const [showModelPicker, setShowModelPicker] = useState(false);

  const models = useMemo(() => modelEntries.map(e => e.value), [modelEntries]);

  const { data: providers } = useQuery({
    queryKey: ['providers'],
    queryFn: getProviders,
  });

  useEffect(() => {
    if (isEdit && providers) {
      const p = providers.find((item: Provider) => item.id === id);
      if (p) {
        setForm({
          name: p.name,
          base_url: p.base_url,
          api_token: p.api_token,
          api_format: p.api_format,
          is_enabled: p.is_enabled,
          sort_index: p.sort_index ?? 1,
          in_failover_queue: p.in_failover_queue,
          notes: p.notes,
        });
        try {
          const parsed = JSON.parse(p.models);
          setModelEntries(parsed.length > 0 ? parsed.map(makeEntry) : [makeEntry('')]);
        } catch { setModelEntries([makeEntry('')]); }
      }
    }
  }, [isEdit, id, providers]);

  const saveMutation = useMutation({
    mutationFn: (data: Omit<ProviderFormData, 'models'>) => {
      const payload: ProviderFormData = { ...data, models: JSON.stringify(models.filter(m => m.trim())) };
      return isEdit ? updateProvider(id!, payload) : createProvider(payload);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['providers'] });
      navigate('/providers');
    },
    onError: (err: AxiosError<{ error?: string }>) => alert(err.response?.data?.error || '保存失败'),
  });

  const submit = (e: React.FormEvent) => { e.preventDefault(); saveMutation.mutate(form); };
  const addModel = () => setModelEntries([...modelEntries, makeEntry('')]);
  const removeModel = (i: number) => { if (modelEntries.length > 1) setModelEntries(modelEntries.filter((_, idx) => idx !== i)); };
  const updateModel = (i: number, v: string) => { const next = [...modelEntries]; next[i] = { ...next[i], value: v }; setModelEntries(next); };

  const fetchParamsMemo = useMemo(
    () => ({ base_url: form.base_url, api_token: form.api_token, api_format: form.api_format }),
    [form.base_url, form.api_token, form.api_format],
  );

  return (
    <div className="max-w-2xl">
      <button onClick={() => navigate('/providers')} className="text-[var(--text-muted)] hover:text-[var(--text-primary)] text-sm mb-4 flex items-center gap-1">
        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 19l-7-7 7-7"/></svg>
        返回
      </button>
      <h1 className="text-2xl font-bold text-[var(--text-primary)] mb-6">{isEdit ? '编辑供应商' : '新建供应商'}</h1>

      <div className="glass-card p-6">
        <form onSubmit={submit} className="flex flex-col gap-4">
          <div className="float-input-wrap">
            <input id="pname" value={form.name} onChange={e => setForm({...form, name: e.target.value})} required />
            <label htmlFor="pname">供应商</label>
          </div>
          <div className="float-input-wrap">
            <input id="purl" value={form.base_url} onChange={e => setForm({...form, base_url: e.target.value})} required />
            <label htmlFor="purl">接口地址</label>
          </div>
          <div className="float-input-wrap relative">
            <input id="ptoken" type={showKey ? 'text' : 'password'} value={form.api_token}
              onChange={e => setForm({...form, api_token: e.target.value})} required />
            <label htmlFor="ptoken">API 密钥</label>
            <button type="button" className="absolute right-3 top-1/2 -translate-y-1/2 text-[var(--text-muted)] hover:text-[var(--text-primary)] text-lg"
              onClick={() => setShowKey(!showKey)} onMouseDown={e => e.preventDefault()}>
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                {showKey
                  ? <><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" /></>
                  : <><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" /></>
                }
              </svg>
            </button>
          </div>
          <div className="float-input-wrap">
            <select id="pformat" value={form.api_format} onChange={e => setForm({...form, api_format: e.target.value})}>
              {FORMAT_OPTIONS.map(f => <option key={f} value={f}>{f}</option>)}
            </select>
            <label htmlFor="pformat">供应商 API 格式</label>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <label className="text-xs uppercase tracking-wide text-[var(--text-muted)] font-semibold">模型列表</label>
              <button
                type="button"
                className="glass-btn-secondary text-xs py-1.5 px-3"
                onClick={() => setShowModelPicker(true)}
                disabled={!form.base_url || !form.api_token}
              >
                获取模型列表
              </button>
            </div>
            {modelEntries.map((entry, i) => (
              <div key={entry.id} className="flex gap-2 items-center">
                <input className="glass-input flex-1" value={entry.value} placeholder="模型 ID" onChange={e => updateModel(i, e.target.value)} />
                {modelEntries.length > 1 && <button type="button" className="glass-btn-danger text-xs py-2 px-3" onClick={() => removeModel(i)}>−</button>}
                {i === modelEntries.length - 1 && <button type="button" className="glass-btn-secondary text-xs py-2 px-3" onClick={addModel}>+</button>}
              </div>
            ))}
          </div>

          <label className="flex items-center gap-2 text-[var(--text-secondary)] text-sm cursor-pointer">
            <input type="checkbox" checked={form.is_enabled} onChange={e => setForm({...form, is_enabled: e.target.checked})}
              className="w-4 h-4 rounded accent-[var(--accent)]" />
            启用
          </label>

          <div className="flex gap-3 pt-2">
            <button className="glass-btn" type="submit" disabled={saveMutation.isPending}>
              {saveMutation.isPending ? '保存中...' : isEdit ? '更新' : '创建'}
            </button>
            <button className="glass-btn-secondary" type="button" onClick={() => navigate('/providers')}>取消</button>
          </div>
        </form>
        <ModelPickerModal
          visible={showModelPicker}
          onClose={() => setShowModelPicker(false)}
          onConfirm={(selected) => {
            const existing = models.filter(m => m.trim());
            const merged = [...new Set([...existing, ...selected])];
            setModelEntries(merged.length > 0 ? merged.map(makeEntry) : [makeEntry('')]);
            setShowModelPicker(false);
          }}
          existingModels={models.filter(m => m.trim())}
          fetchParams={fetchParamsMemo}
        />
      </div>
    </div>
  );
}
