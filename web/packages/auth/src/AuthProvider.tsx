import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import {
  ApiError,
  apiRequest,
  normalizeBaseUrl,
  redirectToSSOLogin,
  type SSOUserInfo,
  type UnauthorizedPayload,
} from '@website/shared';

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous' | 'error';

export interface AuthContextValue {
  status: AuthStatus;
  user: SSOUserInfo | null;
  /** 401 响应中由后端下发的 SSO 登录地址 */
  loginUrl: string;
  error: Error | null;
  refresh: () => Promise<void>;
  login: () => void;
  logout: () => Promise<void>;
  hasRole: (role: string) => boolean;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export interface AuthProviderProps {
  /** 当前子应用后端的身份接口，如 /api/portal/me、/api/my-plan-step/me（由 ssoauth.MeHandler 提供） */
  meUrl: string;
  children: ReactNode;
}

export function AuthProvider({ meUrl, children }: AuthProviderProps) {
  const [status, setStatus] = useState<AuthStatus>('loading');
  const [user, setUser] = useState<SSOUserInfo | null>(null);
  const [loginUrl, setLoginUrl] = useState('/login');
  const [error, setError] = useState<Error | null>(null);

  const refresh = useCallback(async () => {
    setStatus((prev) => (prev === 'authenticated' ? prev : 'loading'));
    try {
      const me = await apiRequest<SSOUserInfo>(meUrl);
      setUser(me);
      setError(null);
      setStatus('authenticated');
    } catch (err) {
      setUser(null);
      if (err instanceof ApiError && err.status === 401) {
        const info = (err.data as UnauthorizedPayload | undefined) ?? {};
        setLoginUrl(info.login_url || (info.sso_base_url ? `${normalizeBaseUrl(info.sso_base_url)}/login` : '/login'));
        setError(null);
        setStatus('anonymous');
      } else {
        setError(err instanceof Error ? err : new Error(String(err)));
        setStatus('error');
      }
    }
  }, [meUrl]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const login = useCallback(() => redirectToSSOLogin(loginUrl), [loginUrl]);

  const logout = useCallback(async () => {
    const base = normalizeBaseUrl(user?.ssoBaseUrl);
    try {
      await apiRequest(base ? `${base}/api/auth/logout` : '/api/auth/logout', { method: 'POST' });
    } catch {
      // 网络异常时仍引导至登录页，由 SSO 处理残留会话
    }
    setUser(null);
    setStatus('anonymous');
    redirectToSSOLogin(base || loginUrl);
  }, [user, loginUrl]);

  const hasRole = useCallback((role: string) => !!user?.roles?.includes(role), [user]);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, loginUrl, error, refresh, login, logout, hasRole }),
    [status, user, loginUrl, error, refresh, login, logout, hasRole],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used inside <AuthProvider>');
  }
  return ctx;
}

/** 返回用户的展示名称：昵称 > 用户名 > 用户 #ID */
export function displayName(user: SSOUserInfo | null | undefined): string {
  if (!user) return '';
  return user.nickname?.trim() || user.username?.trim() || `用户 #${user.userId}`;
}
