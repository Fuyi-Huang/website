import type { ReactNode } from 'react';
import { NavLink } from 'react-router-dom';
import { BarChart3, Compass, LayoutGrid, LogOut, MapPinned, Plus, ShieldCheck, Sparkles, User } from 'lucide-react';
import { buildSSOSecurityUrl } from '@website/shared';
import { displayName, useAuth } from '@website/auth';

interface NavbarProps {
  onOpenAddModal: (mode: 'visited' | 'plan') => void;
  visitedCount: number;
  planCount: number;
}

interface NavItem {
  to: string;
  label: string;
  icon: ReactNode;
  badge?: number;
}

export function Navbar({ onOpenAddModal, visitedCount, planCount }: NavbarProps) {
  const { user, logout } = useAuth();

  const navItems: NavItem[] = [
    { to: '/', label: '足迹总览', icon: <Compass className="h-4 w-4 shrink-0" /> },
    { to: '/visited', label: '去过的地方', icon: <MapPinned className="h-4 w-4 shrink-0" />, badge: visitedCount },
    { to: '/plans', label: '旅行计划', icon: <Sparkles className="h-4 w-4 shrink-0" />, badge: planCount },
    { to: '/insights', label: '旅行报告', icon: <BarChart3 className="h-4 w-4 shrink-0" /> },
  ];

  return (
    <header className="sticky top-0 z-30 border-b border-[#E8E1D5]/90 bg-[#FAF8F4]/90 backdrop-blur-md">
      <div className="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3 sm:px-6 lg:px-8">
        <div className="flex shrink-0 items-center gap-2">
          {/* 门户位于站点根路径，位于 basename 之外，因此使用原生链接 */}
          <a
            href="/"
            title="返回应用中心"
            className="inline-flex h-9 w-9 items-center justify-center rounded-2xl border border-[#E6DFD3] bg-white text-[#5A635E] transition hover:border-[#2F5D50]/40 hover:text-[#1E2421]"
          >
            <LayoutGrid className="h-4 w-4" />
          </a>
          <NavLink to="/" className="group flex shrink-0 items-center gap-2.5 text-left">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-2xl bg-[#2F5D50] text-[#FAF8F4] shadow-sm transition-transform duration-300 group-hover:-rotate-6">
              <Compass className="h-4 w-4" />
            </div>
            <div className="whitespace-nowrap">
              <div className="flex items-baseline gap-2">
                <span className="font-serif-editorial text-lg font-bold tracking-tight text-[#1E2421]">步履印记</span>
                <span className="hidden text-[10px] font-medium uppercase tracking-[0.18em] text-[#8C948F] xl:inline">
                  MYPLANSTEP
                </span>
              </div>
              <p className="hidden text-[11px] text-[#6E7772] lg:block">个人旅行打卡与行程手账</p>
            </div>
          </NavLink>
        </div>

        {/* 桌面端导航（禁止折行） */}
        <nav className="hidden shrink-0 items-center gap-1 rounded-full border border-[#E6DFD3] bg-white/90 p-1 shadow-[0_2px_10px_-6px_rgba(30,36,33,0.12)] md:flex">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end
              className={({ isActive }) =>
                `inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-3.5 py-2 text-xs font-medium transition-all lg:px-4 lg:text-sm ${
                  isActive ? 'bg-[#1E2421] text-white shadow-sm' : 'text-[#5A635E] hover:bg-[#F4EFE6] hover:text-[#1E2421]'
                }`
              }
            >
              {({ isActive }) => (
                <>
                  {item.icon}
                  <span>{item.label}</span>
                  {item.badge !== undefined && (
                    <span
                      className={`ml-0.5 rounded-full px-1.5 py-0.5 text-[10px] leading-none ${
                        isActive ? 'bg-white/20 text-white' : 'bg-[#EFEAE0] text-[#5A635E]'
                      }`}
                    >
                      {item.badge}
                    </span>
                  )}
                </>
              )}
            </NavLink>
          ))}
        </nav>

        {/* 快速操作按钮 + SSO 用户态 */}
        <div className="flex shrink-0 items-center gap-2">
          <button
            onClick={() => onOpenAddModal('plan')}
            className="hidden shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full border border-[#D9CFC0] bg-white px-3.5 py-2 text-xs font-medium text-[#3A433E] transition hover:border-[#C85A32]/50 hover:text-[#C85A32] lg:inline-flex"
          >
            <Sparkles className="h-3.5 w-3.5" />
            新建计划
          </button>
          <button
            onClick={() => onOpenAddModal('visited')}
            className="inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full bg-[#C85A32] px-4 py-2 text-xs font-medium text-white shadow-sm transition hover:bg-[#B24D28] active:scale-[0.98]"
          >
            <Plus className="h-3.5 w-3.5" />
            记录足迹
          </button>

          {user && (
            <div className="ml-1 flex items-center gap-1 rounded-full border border-[#E6DFD3] bg-white/95 py-1 pl-2.5 pr-1.5 text-xs text-[#3A433E]">
              <User className="h-3.5 w-3.5 text-[#2F5D50]" />
              <span className="hidden max-w-[92px] truncate font-medium sm:inline" title={displayName(user)}>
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
                className="inline-flex h-7 w-7 items-center justify-center rounded-full text-[#5A635E] transition hover:bg-[#F8EAE4] hover:text-[#C85A32]"
              >
                <LogOut className="h-3.5 w-3.5" />
              </button>
            </div>
          )}
        </div>
      </div>

      {/* 移动端次级导航条 */}
      <div className="flex items-center justify-around border-t border-[#ECE6DB] bg-[#FAF8F4] px-2 py-1.5 md:hidden">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end
            className={({ isActive }) =>
              `flex flex-col items-center gap-0.5 whitespace-nowrap rounded-xl px-3 py-1 text-[11px] font-medium transition ${
                isActive ? 'text-[#C85A32]' : 'text-[#6B746F]'
              }`
            }
          >
            {item.icon}
            <span>{item.label}</span>
          </NavLink>
        ))}
      </div>
    </header>
  );
}
