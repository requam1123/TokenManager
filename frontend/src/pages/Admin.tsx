import { useQuery } from '@tanstack/react-query';
import { getUsers } from '../api/client';
import { TableSkeleton } from '../components/LoadingSkeleton';
import type { User } from '../types/api';

export default function Admin() {
  const { data: users, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: getUsers,
  });

  return (
    <div>
      <h1 className="text-2xl font-bold text-[var(--text-primary)] mb-6">用户管理</h1>
      <div className="glass-card p-6">
        {isLoading ? (
          <TableSkeleton rows={3} cols={4} />
        ) : !users || users.length === 0 ? (
          <p className="text-[var(--text-muted)] text-sm py-8 text-center font-semibold">暂无用户数据</p>
        ) : (
        <table className="w-full text-sm">
          <thead>
            <tr className="text-[var(--text-muted)] text-xs uppercase tracking-wide">
              <th className="p-3 text-left">ID</th>
              <th className="p-3 text-left">邮箱</th>
              <th className="p-3 text-left">角色</th>
              <th className="p-3 text-left">注册时间</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u: User) => (
              <tr key={u.id}>
                <td className="p-3 text-[var(--text-muted)] font-mono text-xs">{u.id}</td>
                <td className="p-3 text-[var(--text-primary)]">{u.email}</td>
                <td className="p-3">
                  <span className="text-xs px-2 py-0.5 rounded-full" style={{
                    background: u.role === 'admin' ? 'rgba(139,92,246,0.15)' : 'rgba(156,163,175,0.15)',
                    color: u.role === 'admin' ? '#c084fc' : 'var(--text-muted)',
                  }}>{u.role === 'admin' ? '管理员' : '用户'}</span>
                </td>
                <td className="p-3 text-[var(--text-muted)]">{new Date(u.created_at * 1000).toLocaleDateString('zh-CN')}</td>
              </tr>
            ))}
          </tbody>
        </table>
        )}
      </div>
    </div>
  );
}
