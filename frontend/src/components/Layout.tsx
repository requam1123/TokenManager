import { useState, useEffect } from 'react';
import { createPortal } from 'react-dom';
import { Outlet, NavLink, useLocation } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';

const THEMES = [
  { id: '', name: '深色', color: '#818cf8' },
  { id: 'light', name: '浅色', color: '#e0e0e0' },
  { id: 'forest', name: '森林', color: '#4ade80' },
  { id: 'ocean', name: '海洋', color: '#38bdf8' },
  { id: 'sunset', name: '日暮', color: '#fb923c' },
  { id: 'midnight', name: '午夜', color: '#a78bfa' },
];

export default function Layout() {
  const location = useLocation();
  const user = useAuthStore(s => s.user);
  const [showSidebar, setShowSidebar] = useState(false);
  const [currentTheme, setCurrentTheme] = useState(() => {
    const saved = localStorage.getItem('theme');
    if (saved && saved !== 'dark') {
      document.documentElement.classList.add(saved === 'light' ? 'theme-light' : `theme-${saved}`);
      return saved;
    }
    return 'dark';
  });

  useEffect(() => { setShowSidebar(false); }, [location.pathname]);

  const switchTheme = (id: string) => {
    setCurrentTheme(id);
    localStorage.setItem('theme', id || 'dark');
    document.documentElement.className = id ? (id === 'light' ? 'theme-light' : `theme-${id}`) : '';
  };

  const logout = () => {
    useAuthStore.getState().logout();
  };

  const linkClass = ({ isActive }: { isActive: boolean }) =>
    `flex items-center gap-2.5 px-4 py-2.5 rounded-xl text-sm font-semibold transition-all duration-300 border-l-2 relative ${
      isActive
        ? 'bg-gradient-to-r from-[var(--accent)]/15 to-transparent text-[var(--accent)] border-[var(--accent)] shadow-[inset_2px_0_10px_rgba(129,140,248,0.05)]'
        : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--glass-hover)] border-transparent'
    }`;

  const sidebar = (
    <aside className="w-56 glass m-3 p-4 flex flex-col gap-0.5 shrink-0 relative z-10 h-[calc(100vh-24px)] select-none">
      <div className="text-xl font-extrabold text-[var(--text-primary)] mb-6 mt-1 px-3 tracking-tight flex items-center gap-2" style={{ fontFamily: "'Outfit', sans-serif" }}>
        <div className="w-6 h-6 rounded-lg bg-gradient-to-br from-[var(--accent)] to-[var(--accent-secondary)] flex items-center justify-center text-white font-bold text-xs shadow-sm shadow-[var(--accent)]/50">M</div>
        APIManager
      </div>
      <NavLink to="/" end className={linkClass}>
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>
        仪表盘
      </NavLink>
      <NavLink to="/providers" className={linkClass}>
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z"/></svg>
        供应商
      </NavLink>
      <NavLink to="/usage" className={linkClass}>
        <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"/></svg>
        用量
      </NavLink>
      {user?.role === 'admin' && (
        <NavLink to="/admin" className={linkClass}>
          <svg className="w-4 h-4" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"/></svg>
          管理
        </NavLink>
      )}
      <div className="flex-1" />

      <div className="px-2 mb-4 mt-3">
        <div className="text-[9px] text-[var(--text-muted)] uppercase tracking-widest font-extrabold mb-2.5 px-1">主题配色</div>
        <div className="flex flex-wrap gap-2">
          {THEMES.map(t => (
            <button
              key={t.id}
              onClick={() => switchTheme(t.id)}
              className="w-5.5 h-5.5 rounded-full border transition-all duration-300 hover:scale-115 cursor-pointer"
              style={{
                background: t.color,
                borderColor: currentTheme === (t.id || 'dark') ? 'var(--text-primary)' : 'rgba(255,255,255,0.08)',
                boxShadow: currentTheme === (t.id || 'dark') 
                  ? `0 0 10px ${t.color}, 0 0 0 1.5px var(--bg-mid)` 
                  : 'none',
              }}
              title={t.name}
            />
          ))}
        </div>
      </div>
      
      {/* 底部用户信息卡片 */}
      <div className="mt-2 pt-3 border-t border-[var(--divider)] mb-1 px-1">
        <div className="flex items-center gap-2.5 mb-3">
          <div className="w-8 h-8 rounded-lg bg-gradient-to-br from-[var(--accent)] to-[var(--accent-secondary)] flex items-center justify-center text-white font-bold text-xs shadow-[0_0_10px_rgba(129,140,248,0.2)]">
            {user?.username?.substring(0, 2).toUpperCase()}
          </div>
          <div className="min-w-0 flex-1">
            <div className="text-xs font-semibold text-[var(--text-primary)] truncate">{user?.username}</div>
            <div className="text-[9px] mt-0.5">
              {user?.role === 'admin' ? (
                <span className="px-1.5 py-0.2 rounded bg-purple-500/10 text-purple-400 border border-purple-500/10 font-bold uppercase tracking-wider">管理员</span>
              ) : (
                <span className="px-1.5 py-0.2 rounded bg-gray-500/10 text-gray-400 border border-gray-500/10 font-bold uppercase tracking-wider">用户</span>
              )}
            </div>
          </div>
        </div>
        <button onClick={logout} className="glass-btn-secondary w-full text-xs py-2 flex items-center justify-center gap-1.5 hover:bg-[var(--glass-hover)] transition-all duration-200 cursor-pointer">
          <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" strokeWidth="2" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/></svg>
          退出登录
        </button>
      </div>
    </aside>
  );

  return (
    <div className="flex min-h-screen relative overflow-hidden">
      {/* 全局环境流光 */}
      <div className="ambient-glow ambient-glow-1" />
      <div className="ambient-glow ambient-glow-2" />

      {/* 桌面端侧边栏 */}
      <div className="hidden md:block sticky top-0 self-start h-screen overflow-hidden">{sidebar}</div>

      <main className="flex-1 p-4 md:p-6 overflow-y-auto relative z-10 md:pt-6 pt-0 max-h-screen">
        <div className="md:hidden flex items-center gap-3 px-4 py-3 glass mb-4 rounded-2xl">
          <button onClick={() => setShowSidebar(true)} className="text-[var(--text-primary)] p-1 -ml-1">
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M4 6h16M4 12h16M4 18h16"/></svg>
          </button>
          <span className="text-lg font-bold text-[var(--text-primary)]">APIManager</span>
          <div className="flex-1" />
          <span className="text-xs text-[var(--text-muted)]">{user?.username}</span>
        </div>

        <div className="hidden md:flex items-center justify-end mb-4 gap-2">
          <div className="flex items-center gap-2 text-xs text-[var(--text-muted)] px-3 py-1.5 rounded-lg" style={{background: 'var(--glass-bg)'}}>
            <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
            {(() => {
              const h = new Date().getHours();
              const greet = h < 6 ? '深夜' : h < 12 ? '早上' : h < 18 ? '下午' : '晚上';
              return `Hi, ${user?.username || ''}，${greet}好`;
            })()}
          </div>
        </div>
        <Outlet />
      </main>

      {/* 移动端遮罩 - 放到 body 级别的 Portal */}
      {showSidebar && createPortal(
        <div className="fixed inset-0 z-50 md:hidden">
          <div className="absolute inset-0 bg-black/50" onClick={() => setShowSidebar(false)} />
          <div className="absolute left-0 top-0 h-full">
          <div onClick={(e) => { e.stopPropagation(); }}>
            {sidebar}
          </div>
        </div>
        </div>,
        document.body
      )}
    </div>
  );
}
