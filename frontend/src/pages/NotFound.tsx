import { useNavigate } from 'react-router-dom';

export default function NotFound() {
  const navigate = useNavigate();

  return (
    <div className="min-h-screen flex items-center justify-center relative">
      <div className="bg-bubbles"><div className="bg-bubble"/><div className="bg-bubble"/><div className="bg-bubble"/></div>
      <div className="glass glow-card-accent w-full max-w-md p-8 relative z-10 transition-transform duration-300 hover:scale-[1.01]">
        <div className="flex justify-center mb-5">
          <div className="w-16 h-16 rounded-2xl bg-[var(--danger)]/10 flex items-center justify-center border border-[var(--danger)]/20 shadow-[0_0_15px_rgba(248,113,113,0.15)] relative">
            <span className="text-3xl font-extrabold text-[var(--danger)]" style={{ fontFamily: "'Outfit', sans-serif" }}>?</span>
            <div className="absolute inset-0 rounded-2xl border border-[var(--danger)]/30 animate-pulse" />
          </div>
        </div>
        <h1 className="text-6xl font-extrabold text-[var(--text-primary)] text-center mb-2 tracking-tight" style={{ fontFamily: "'Outfit', sans-serif" }}>
          404
        </h1>
        <p className="text-[var(--text-secondary)] text-center mb-6 text-sm font-medium">
          页面不存在或已被移除
        </p>
        <button className="glass-btn w-full" onClick={() => navigate('/')}>
          返回首页
        </button>
      </div>
    </div>
  );
}
