import { useCallback, useEffect, useState } from 'react';
import { LayoutGrid, RefreshCw } from 'lucide-react';
import { displayName, useAuth } from '@website/auth';
import { Button, EmptyState, PageLoading } from '@website/ui';
import { openApp, portalApi, type PortalApp } from '../api/client';
import { AppCard } from '../components/AppCard';

export function HomePage() {
  const { status, user } = useAuth();
  const [apps, setApps] = useState<PortalApp[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setApps(await portalApi.listApps());
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
    }
  }, []);

  // 登录态确定后再拉取一次，以便展示仅特定角色可见的入口
  useEffect(() => {
    if (status !== 'loading') void load();
  }, [status, load]);

  const greeting = status === 'authenticated' && user ? `你好，${displayName(user)}` : '欢迎回来';

  return (
    <div className="space-y-10">
      <section className="pt-4">
        <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#2F5D50]">WORKSPACE</span>
        <h1 className="mt-2 font-serif-editorial text-4xl font-bold tracking-tight text-[#1E2421] sm:text-5xl">
          {greeting}
        </h1>
        <p className="mt-3 max-w-2xl text-sm leading-relaxed text-[#5C6560] sm:text-base">
          这里汇集了站点下的全部子系统，统一由 Guard-Dog SSO 认证，一次登录即可在各系统间自由切换。
        </p>
      </section>

      {loading || status === 'loading' ? (
        <PageLoading text="正在加载应用列表..." />
      ) : error ? (
        <EmptyState
          title="应用列表加载失败"
          description={error}
          action={
            <Button variant="outline" size="sm" icon={<RefreshCw className="h-3.5 w-3.5" />} onClick={() => void load()}>
              重试
            </Button>
          }
        />
      ) : apps.length === 0 ? (
        <EmptyState
          icon={<LayoutGrid className="h-10 w-10 text-[#9FA7A2]" />}
          title="暂无可用的子系统"
          description="管理员可在「入口管理」中配置新的入口。"
        />
      ) : (
        <section className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3" data-testid="app-grid">
          {apps.map((app, i) => (
            <AppCard key={app.id} app={app} index={i} onOpen={openApp} />
          ))}
        </section>
      )}
    </div>
  );
}
