import { LayoutGrid, LogIn, LogOut, Settings2, ShieldCheck, User } from 'lucide-react';
import { Link, NavLink } from 'react-router-dom';
import { buildSSOSecurityUrl } from '@website/shared';
import { displayName, useAuth } from '@website/auth';
import { Button } from '@website/ui';

export const ADMIN_ROLE = 'admin';

export function PortalHeader() {
  const { status, user, login, logout, hasRole } = useAuth();

  return (
    <header className="sticky top-0 z-30 border-b border-[#E8E1D5]/90 bg-[#FAF8F4]/90 backdrop-blur-md">
      <div className="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3 sm:px-6 lg:px-8">
        <Link to="/" className="group flex items-center gap-2.5">
          <div className="flex h-9 w-9 items-center justify-center rounded-2xl bg-[#1E2421] text-[#FAF8F4] shadow-sm transition-transform duration-300 group-hover:-rotate-6">
            <LayoutGrid className="h-4 w-4" />
          </div>
          <div className="leading-tight">
            <span className="font-serif-editorial text-lg font-bold tracking-tight text-[#1E2421]">应用中心</span>
            <p className="hidden text-[11px] text-[#6E7772] sm:block">一个账号，畅行所有子系统</p>
          </div>
        </Link>

        <div className="flex items-center gap-2">
          {hasRole(ADMIN_ROLE) && (
            <NavLink
              to="/admin"
              className={({ isActive }) =>
                `inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-medium transition ${
                  isActive ? 'bg-[#1E2421] text-white' : 'border border-[#DFD7CA] bg-white text-[#3A433E] hover:border-[#2F5D50]/50'
                }`
              }
            >
              <Settings2 className="h-3.5 w-3.5" />
              入口管理
            </NavLink>
          )}

          {status === 'authenticated' && user ? (
            <div className="flex items-center gap-1 rounded-full border border-[#E6DFD3] bg-white/95 py-1 pl-2.5 pr-1.5 text-xs text-[#3A433E]">
              <User className="h-3.5 w-3.5 text-[#2F5D50]" />
              <span className="hidden max-w-[110px] truncate font-medium sm:inline" title={displayName(user)}>
                {displayName(user)}
              </span>
              {user.ssoBaseUrl && (
                <a
                  href={buildSSOSecurityUrl(user.ssoBaseUrl)}
                  target="_blank"
                  rel="noopener noreferrer"
                  title="SSO 账号与安全中心"
                  className="inline-flex h-7 w-7 items-center justify-center rounded-full text-[#5A635E] transition hover:bg-[#F4EFE6] hover:text-[#2F5D50]"
                >
                  <ShieldCheck className="h-3.5 w-3.5" />
                </a>
              )}
              <button
                type="button"
                onClick={() => void logout()}
                title="退出登录"
                className="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-full text-[#5A635E] transition hover:bg-[#F8EAE4] hover:text-[#C85A32]"
              >
                <LogOut className="h-3.5 w-3.5" />
              </button>
            </div>
          ) : status === 'anonymous' ? (
            <Button size="sm" icon={<LogIn className="h-3.5 w-3.5" />} onClick={login}>
              登录
            </Button>
          ) : null}
        </div>
      </div>
    </header>
  );
}
