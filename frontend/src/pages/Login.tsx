import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';

export default function Login() {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [inviteCode, setInviteCode] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [isRegister, setIsRegister] = useState(false);
  const { login, register } = useAuthStore();
  const navigate = useNavigate();

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      if (isRegister) {
        await register(username, password, inviteCode);
        setIsRegister(false);
        setError('注册成功，请登录');
      } else {
        await login(username, password);
        navigate('/');
      }
    } catch (err: unknown) {
      const axiosErr = err as { response?: { data?: { error?: string } } };
      setError(axiosErr.response?.data?.error || '操作失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center relative">
      <div className="bg-bubbles"><div className="bg-bubble"/><div className="bg-bubble"/><div className="bg-bubble"/></div>
      <div className="glass glow-card-accent w-full max-w-md p-8 relative z-10 transition-transform duration-300 hover:scale-[1.01]">
        <div className="flex justify-center mb-5">
          <div className="w-14 h-14 rounded-2xl bg-[var(--accent)]/10 flex items-center justify-center border border-[var(--accent)]/20 shadow-[0_0_15px_rgba(99,102,241,0.15)] relative">
            <svg className="w-7 h-7 text-[var(--accent)]" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"/>
            </svg>
            <div className="absolute inset-0 rounded-2xl border border-[var(--accent)]/30 animate-pulse" />
          </div>
        </div>
        <h1 className="text-2xl font-extrabold text-[var(--text-primary)] text-center mb-1 tracking-tight" style={{ fontFamily: "'Outfit', sans-serif" }}>
          {isRegister ? '注册' : 'APIManager'}
        </h1>
        <p className="text-[var(--text-secondary)] text-center mb-6 text-sm font-medium">
          {isRegister ? '创建新账户' : 'API 代理管理平台'}
        </p>
        <form onSubmit={submit} className="flex flex-col gap-4">
          <div className="float-input-wrap">
            <input id="username" value={username} onChange={e => setUsername(e.target.value)} required />
            <label htmlFor="username">用户名</label>
          </div>
          <div className="float-input-wrap">
            <input id="password" type="password" value={password} onChange={e => setPassword(e.target.value)} required />
            <label htmlFor="password">密码</label>
          </div>
          {isRegister && (
            <div className="float-input-wrap">
              <input id="invite" value={inviteCode} onChange={e => setInviteCode(e.target.value)} required />
              <label htmlFor="invite">邀请码</label>
            </div>
          )}
          {error && <p className="text-[var(--danger)] text-sm">{error}</p>}
          <button className="glass-btn w-full" type="submit" disabled={loading}>
            {loading ? '处理中...' : isRegister ? '注册' : '登录'}
          </button>
        </form>
        <p className="text-[var(--text-muted)] text-sm text-center mt-4 cursor-pointer hover:text-[var(--accent)]" onClick={() => setIsRegister(!isRegister)}>
          {isRegister ? '已有账户？去登录' : '没有账户？去注册'}
        </p>
      </div>
    </div>
  );
}
