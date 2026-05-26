/**
 * 认证状态管理。
 * 使用 Zustand 管理用户会话，JWT token 存储在 localStorage。
 * token 解码在客户端完成（仅读取 payload 中的 user_id/username/role）。
 */
import { create } from 'zustand';
import { login as apiLogin, register as apiRegister } from '../api/client';
import { queryClient } from '../api/queryClient';

interface AuthUser {
  id: number;
  username: string;
  role: string;
}

interface AuthState {
  user: AuthUser | null;
  token: string | null;
  loading: boolean;
  login: (username: string, password: string) => Promise<void>;
  register: (username: string, password: string, inviteCode: string) => Promise<void>;
  logout: () => void;
}

function decodeToken(token: string): AuthUser | null {
  try {
    const payload = token.split('.')[1];
    const data = JSON.parse(atob(payload));
    if (!data.username) return null;
    if (data.exp && Date.now() >= data.exp * 1000) return null;
    return { id: data.user_id, username: data.username, role: data.role || '' };
  } catch { return null; }
}

const initToken = localStorage.getItem('token');
const initUser = decodeToken(initToken || '');
if (!initUser && initToken) localStorage.removeItem('token');

export const useAuthStore = create<AuthState>((set) => ({
  user: initUser,
  token: initUser ? initToken : null,
  loading: false,

  login: async (username, password) => {
    const res = await apiLogin(username, password);
    const { token } = res.data;
    const decoded = decodeToken(token);
    if (!decoded) {
      localStorage.removeItem('token');
      throw new Error('Invalid token received');
    }
    localStorage.setItem('token', token);
    queryClient.clear();
    set({ token, user: decoded });
  },

  logout: () => {
    localStorage.removeItem('token');
    localStorage.removeItem('dashboard-days');
    localStorage.removeItem('theme');
    set({ token: null, user: null });
    queryClient.clear();
    window.location.href = '/login';
  },

  register: async (username, password, inviteCode) => {
    await apiRegister(username, password, inviteCode);
  },
}));
