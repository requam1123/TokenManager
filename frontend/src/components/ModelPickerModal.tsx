import { useState, useEffect, useCallback } from 'react';
import { createPortal } from 'react-dom';
import { fetchProviderModels } from '../api/client';

interface ModelPickerModalProps {
  visible: boolean;
  onClose: () => void;
  onConfirm: (selected: string[]) => void;
  existingModels: string[];
  fetchParams: {
    base_url: string;
    api_token: string;
    api_format: string;
  };
}

export default function ModelPickerModal({ visible, onClose, onConfirm, existingModels, fetchParams }: ModelPickerModalProps) {
  const [models, setModels] = useState<string[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const doFetch = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const res = await fetchProviderModels(fetchParams);
      if (res.error) {
        setError(res.error);
        setModels([]);
      } else {
        setModels(res.models);
        setSelected(new Set(existingModels.filter(m => res.models.includes(m))));
      }
    } catch {
      setError('请求失败，请检查网络');
    } finally {
      setLoading(false);
    }
  }, [fetchParams.base_url, fetchParams.api_token, fetchParams.api_format, existingModels]);

  useEffect(() => {
    if (visible) doFetch();
  }, [visible, doFetch]);

  useEffect(() => {
    if (!visible) return;
    const handler = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); };
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, [visible, onClose]);

  if (!visible) return null;

  const allSelected = models.length > 0 && selected.size === models.length;

  const toggleModel = (id: string) => {
    const next = new Set(selected);
    if (next.has(id)) next.delete(id); else next.add(id);
    setSelected(next);
  };

  const toggleAll = () => {
    setSelected(allSelected ? new Set() : new Set(models));
  };

  const handleConfirm = () => {
    onConfirm([...selected]);
  };

  return createPortal(
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4" onClick={onClose}>
      <div className="absolute inset-0 bg-black/50 backdrop-blur-sm" />
      <div
        className="glass-card relative w-full max-w-md max-h-[70vh] flex flex-col overflow-hidden"
        role="dialog"
        aria-modal="true"
        aria-labelledby="model-picker-title"
        onClick={e => e.stopPropagation()}
      >
        <div className="flex items-center justify-between p-5 pb-3">
          <h3 id="model-picker-title" className="text-base font-bold text-[var(--text-primary)]">选择模型</h3>
          <button onClick={onClose} className="text-[var(--text-muted)] hover:text-[var(--text-primary)] text-lg">&times;</button>
        </div>

        <div className="flex-1 overflow-y-auto px-5 pb-3">
          {loading && (
            <div className="flex items-center justify-center py-12">
              <div className="w-6 h-6 border-2 border-[var(--accent)] border-t-transparent rounded-full animate-spin" />
              <span className="ml-3 text-sm text-[var(--text-muted)]">正在获取模型列表...</span>
            </div>
          )}

          {error && !loading && (
            <div className="text-center py-8">
              <p className="text-sm text-red-400 mb-3">{error}</p>
              <button className="glass-btn-secondary text-xs py-1.5 px-4" onClick={doFetch}>重试</button>
            </div>
          )}

          {!loading && !error && models.length === 0 && (
            <p className="text-sm text-[var(--text-muted)] py-8 text-center">未发现可用模型</p>
          )}

          {!loading && !error && models.length > 0 && (
            <>
              <button
                className="text-xs text-[var(--accent)] hover:underline mb-2 cursor-pointer"
                onClick={toggleAll}
              >
                {allSelected ? '取消全选' : `全选 (${models.length})`}
              </button>
              <div className="space-y-1">
                {models.map(m => (
                  <label
                    key={m}
                    className="flex items-center gap-2.5 py-2 px-3 rounded-lg cursor-pointer hover:bg-[var(--row-hover)] transition-colors"
                  >
                    <input
                      type="checkbox"
                      checked={selected.has(m)}
                      onChange={() => toggleModel(m)}
                      className="w-4 h-4 rounded accent-[var(--accent)]"
                    />
                    <span className="text-sm text-[var(--text-primary)] font-mono truncate">{m}</span>
                  </label>
                ))}
              </div>
            </>
          )}
        </div>

        <div className="flex gap-2 p-5 pt-3 border-t border-[var(--card-border)]">
          <button
            className="glass-btn text-sm flex-1"
            onClick={handleConfirm}
            disabled={loading || selected.size === 0}
          >
            确认 ({selected.size})
          </button>
          <button className="glass-btn-secondary text-sm flex-1" onClick={onClose}>取消</button>
        </div>
      </div>
    </div>,
    document.body
  );
}
