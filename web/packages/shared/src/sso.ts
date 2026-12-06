export interface SSOUserInfo {
  userId: number;
  username: string;
  nickname: string;
  roles: string[];
  authMethod?: string;
  ssoBaseUrl?: string;
}

export function normalizeBaseUrl(url?: string): string {
  return (url ?? '').trim().replace(/\/+$/, '');
}

export function buildSSOLoginUrl(ssoBaseUrl?: string, redirectUrl?: string): string {
  const base = normalizeBaseUrl(ssoBaseUrl);
  const targetRedirect = redirectUrl ?? (typeof window !== 'undefined' ? window.location.href : '');
  const loginPath = base ? `${base}/login` : '/login';
  if (!targetRedirect) {
    return loginPath;
  }
  const sep = loginPath.includes('?') ? '&' : '?';
  return `${loginPath}${sep}redirect=${encodeURIComponent(targetRedirect)}`;
}

export function buildSSOSecurityUrl(ssoBaseUrl?: string): string {
  const base = normalizeBaseUrl(ssoBaseUrl);
  return base ? `${base}/security` : '/security';
}

export function redirectToSSOLogin(loginOrBaseUrl?: string, redirectUrl?: string): void {
  if (typeof window === 'undefined') return;
  const raw = (loginOrBaseUrl ?? '').trim();
  const targetRedirect = redirectUrl ?? window.location.href;
  let destination: string;
  if (raw.includes('/login')) {
    const sep = raw.includes('?') ? '&' : '?';
    destination = `${raw}${sep}redirect=${encodeURIComponent(targetRedirect)}`;
  } else {
    destination = buildSSOLoginUrl(raw, targetRedirect);
  }
  window.location.href = destination;
}
