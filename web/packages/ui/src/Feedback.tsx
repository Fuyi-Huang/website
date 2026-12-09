import type { ReactNode } from 'react';
import { Compass, Inbox } from 'lucide-react';

export function PageLoading({ text = '加载中...' }: { text?: string }) {
  return (
    <div className="flex min-h-[45vh] flex-col items-center justify-center gap-3 text-sm text-[#6B746F]">
      <Compass className="h-8 w-8 animate-spin text-[#2F5D50]" />
      <span>{text}</span>
    </div>
  );
}

export interface EmptyStateProps {
  title: string;
  description?: string;
  icon?: ReactNode;
  action?: ReactNode;
}

export function EmptyState({ title, description, icon, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center rounded-3xl border border-dashed border-[#D8CEBE] bg-white/70 px-6 py-16 text-center">
      {icon ?? <Inbox className="h-10 w-10 text-[#9FA7A2]" />}
      <p className="mt-3 font-serif-editorial text-lg font-semibold text-[#1E2421]">{title}</p>
      {description && <p className="mt-1 text-xs text-[#6B746F]">{description}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}

export interface SectionHeaderProps {
  eyebrow?: string;
  title: ReactNode;
  description?: ReactNode;
  /** Tailwind text color class for the eyebrow */
  eyebrowClass?: string;
  actions?: ReactNode;
}

export function SectionHeader({ eyebrow, title, description, eyebrowClass = 'text-[#2F5D50]', actions }: SectionHeaderProps) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-4">
      <div>
        {eyebrow && (
          <span className={`text-[11px] font-semibold uppercase tracking-[0.16em] ${eyebrowClass}`}>{eyebrow}</span>
        )}
        <h1 className="mt-1 font-serif-editorial text-3xl font-bold text-[#1E2421]">{title}</h1>
        {description && <p className="mt-1 text-sm text-[#6B746F]">{description}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </div>
  );
}

/** 全站统一页脚（含 ICP 备案号），各子应用只需传入左侧品牌文案。 */
export function SiteFooter({ children, extra }: { children?: ReactNode; extra?: ReactNode }) {
  return (
    <footer className="mt-16 border-t border-[#E8E1D5] bg-[#FAF8F4]/80 py-8 text-center text-xs text-[#858E89]">
      <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-2.5 px-4 sm:flex-row sm:px-6 lg:px-8">
        <div className="flex items-center gap-2">{children}</div>
        <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1">
          {extra}
          {extra && <span className="hidden text-[#D6CEC0] sm:inline">|</span>}
          <a
            href="https://beian.miit.gov.cn/"
            target="_blank"
            rel="noopener noreferrer"
            className="font-medium text-[#6B746F] transition hover:text-[#1E2421] hover:underline"
          >
            粤ICP备2026021451号
          </a>
        </div>
      </div>
    </footer>
  );
}
