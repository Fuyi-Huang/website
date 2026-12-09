import { ArrowUpRight, ExternalLink } from 'lucide-react';
import { STATUS_LABEL, type PortalApp } from '../api/client';
import { AppIcon } from './AppIcon';

const ACCENTS = ['#2F5D50', '#C85A32', '#3B6E8C', '#C98F2C'];

export interface AppCardProps {
  app: PortalApp;
  index?: number;
  onOpen?: (app: PortalApp) => void;
}

export function AppCard({ app, index = 0, onOpen }: AppCardProps) {
  const accent = ACCENTS[index % ACCENTS.length];
  const available = app.status === 'online';

  return (
    <button
      type="button"
      disabled={!available}
      onClick={() => available && onOpen?.(app)}
      data-testid={`app-card-${app.code}`}
      className={`group relative flex h-full min-h-[220px] w-full flex-col overflow-hidden rounded-3xl border border-[#E8E1D5] bg-white text-left shadow-[0_14px_40px_-28px_rgba(30,36,33,0.35)] transition ${
        available ? 'cursor-pointer hover:-translate-y-0.5 hover:border-[#D4C7B3] hover:shadow-[0_20px_48px_-26px_rgba(30,36,33,0.4)]' : 'cursor-not-allowed opacity-70'
      }`}
    >
      {app.coverUrl ? (
        <img src={app.coverUrl} alt="" className="h-32 w-full object-cover" loading="lazy" />
      ) : (
        <div
          className="h-2 w-full"
          style={{ background: `linear-gradient(90deg, ${accent}, ${accent}55)` }}
        />
      )}

      <div className="flex flex-1 flex-col p-6">
        <div className="flex items-start justify-between gap-3">
          <div
            className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl text-white shadow-sm transition-transform duration-300 group-hover:-rotate-6"
            style={{ backgroundColor: accent }}
          >
            <AppIcon name={app.icon} className="h-5 w-5" />
          </div>
          <div className="flex items-center gap-1.5">
            {app.badge && (
              <span className="rounded-full bg-[#C85A32] px-2 py-0.5 text-[10px] font-semibold text-white">{app.badge}</span>
            )}
            {!available && (
              <span className="rounded-full bg-[#F2EDE4] px-2.5 py-0.5 text-[11px] font-medium text-[#6B746F]">
                {STATUS_LABEL[app.status]}
              </span>
            )}
          </div>
        </div>

        <h3 className="mt-4 font-serif-editorial text-xl font-bold text-[#1E2421]">{app.name}</h3>
        <p className="mt-1.5 line-clamp-3 flex-1 text-sm leading-relaxed text-[#5C6560]">
          {app.description || '暂无介绍'}
        </p>

        <div className="mt-5 flex items-center justify-between text-xs">
          <span className="font-mono text-[#9AA29D]">/{app.code}</span>
          {available && (
            <span className="inline-flex items-center gap-1 font-medium text-[#1E2421] transition group-hover:text-[#C85A32]">
              进入
              {app.openMode === 'blank' ? <ExternalLink className="h-3.5 w-3.5" /> : <ArrowUpRight className="h-3.5 w-3.5" />}
            </span>
          )}
        </div>
      </div>
    </button>
  );
}
