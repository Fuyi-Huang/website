import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react';
import { ArrowDown, ArrowUp, ExternalLink, Pencil, Plus, Trash2 } from 'lucide-react';
import { Button, EmptyState, PageLoading, SectionHeader, useToast } from '@website/ui';
import { STATUS_LABEL, portalApi, type AppStatus, type PortalApp, type UpsertAppRequest } from '../api/client';
import { AppFormModal } from '../components/AppFormModal';
import { AppIcon } from '../components/AppIcon';

const STATUS_STYLE: Record<AppStatus, string> = {
  online: 'bg-[#2F5D50]/12 text-[#2F5D50]',
  maintenance: 'bg-[#C98F2C]/15 text-[#8C5E12]',
  coming_soon: 'bg-[#3B6E8C]/12 text-[#3B6E8C]',
  offline: 'bg-[#E9E4DA] text-[#7A837E]',
};

export function AdminAppsPage() {
  const { notify } = useToast();
  const [apps, setApps] = useState<PortalApp[]>([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<PortalApp | null>(null);

  const load = useCallback(async () => {
    try {
      setApps(await portalApi.admin.list());
    } catch (err) {
      notify(err instanceof Error ? err.message : '加载失败', 'error');
    } finally {
      setLoading(false);
    }
  }, [notify]);

  useEffect(() => {
    void load();
  }, [load]);

  const nextSortOrder = useMemo(() => (apps.length ? Math.max(...apps.map((a) => a.sortOrder)) + 10 : 10), [apps]);

  const handleSubmit = async (body: UpsertAppRequest): Promise<boolean> => {
    try {
      if (editing) {
        const updated = await portalApi.admin.update(editing.id, body);
        setApps((prev) => prev.map((a) => (a.id === updated.id ? updated : a)).sort(bySort));
        notify(`已更新入口：${updated.name}`);
      } else {
        const created = await portalApi.admin.create(body);
        setApps((prev) => [...prev, created].sort(bySort));
        notify(`已新增入口：${created.name}`);
      }
      return true;
    } catch (err) {
      notify(err instanceof Error ? err.message : '保存失败', 'error');
      return false;
    }
  };

  const changeStatus = async (app: PortalApp, status: AppStatus) => {
    try {
      const updated = await portalApi.admin.updateStatus(app.id, status);
      setApps((prev) => prev.map((a) => (a.id === updated.id ? updated : a)));
      notify(`「${app.name}」已切换为${STATUS_LABEL[status]}`);
    } catch (err) {
      notify(err instanceof Error ? err.message : '切换状态失败', 'error');
    }
  };

  const move = async (index: number, delta: -1 | 1) => {
    const target = index + delta;
    if (target < 0 || target >= apps.length) return;
    const reordered = [...apps];
    [reordered[index], reordered[target]] = [reordered[target], reordered[index]];
    const items = reordered.map((a, i) => ({ id: a.id, sortOrder: (i + 1) * 10 }));
    try {
      setApps(await portalApi.admin.sort(items));
    } catch (err) {
      notify(err instanceof Error ? err.message : '排序失败', 'error');
    }
  };

  const remove = async (app: PortalApp) => {
    if (!window.confirm(`确定删除入口「${app.name}」？此操作不可恢复（不会影响子系统本身）。`)) return;
    try {
      await portalApi.admin.remove(app.id);
      setApps((prev) => prev.filter((a) => a.id !== app.id));
      notify(`已删除入口：${app.name}`);
    } catch (err) {
      notify(err instanceof Error ? err.message : '删除失败', 'error');
    }
  };

  const openForm = (app: PortalApp | null) => {
    setEditing(app);
    setModalOpen(true);
  };

  return (
    <div className="space-y-6">
      <SectionHeader
        eyebrow="ADMIN CONSOLE"
        eyebrowClass="text-[#C85A32]"
        title="入口管理"
        description="配置首页展示的子系统入口：新增、编辑、排序与上下线。子系统本身需先按 docs/subapp-guide.md 部署。"
        actions={
          <Button variant="accent" icon={<Plus className="h-4 w-4" />} onClick={() => openForm(null)} data-testid="add-app">
            新增入口
          </Button>
        }
      />

      {loading ? (
        <PageLoading />
      ) : apps.length === 0 ? (
        <EmptyState title="还没有任何入口" description="点击右上角「新增入口」开始配置。" />
      ) : (
        <div className="overflow-x-auto rounded-3xl border border-[#E8E1D5] bg-white">
          <table className="w-full min-w-[860px] text-sm" data-testid="admin-app-table">
            <thead className="border-b border-[#EEE8DD] bg-[#FAF8F4] text-left text-xs text-[#6B746F]">
              <tr>
                <th className="px-5 py-3 font-medium">排序</th>
                <th className="px-5 py-3 font-medium">入口</th>
                <th className="px-5 py-3 font-medium">地址</th>
                <th className="px-5 py-3 font-medium">可见角色</th>
                <th className="px-5 py-3 font-medium">状态</th>
                <th className="px-5 py-3 text-right font-medium">操作</th>
              </tr>
            </thead>
            <tbody>
              {apps.map((app, i) => (
                <tr key={app.id} className="border-b border-[#F2EDE4] last:border-0" data-testid={`admin-row-${app.code}`}>
                  <td className="px-5 py-3">
                    <div className="flex items-center gap-1">
                      <IconBtn title="上移" disabled={i === 0} onClick={() => void move(i, -1)}>
                        <ArrowUp className="h-3.5 w-3.5" />
                      </IconBtn>
                      <IconBtn title="下移" disabled={i === apps.length - 1} onClick={() => void move(i, 1)}>
                        <ArrowDown className="h-3.5 w-3.5" />
                      </IconBtn>
                      <span className="ml-1 text-xs text-[#9AA29D]">{app.sortOrder}</span>
                    </div>
                  </td>
                  <td className="px-5 py-3">
                    <div className="flex items-center gap-3">
                      <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#F2EDE4] text-[#2F5D50]">
                        <AppIcon name={app.icon} className="h-4 w-4" />
                      </div>
                      <div>
                        <div className="flex items-center gap-1.5 font-medium text-[#1E2421]">
                          {app.name}
                          {app.badge && (
                            <span className="rounded-full bg-[#C85A32] px-1.5 py-0.5 text-[9px] font-semibold text-white">{app.badge}</span>
                          )}
                        </div>
                        <div className="font-mono text-xs text-[#9AA29D]">{app.code}</div>
                      </div>
                    </div>
                  </td>
                  <td className="px-5 py-3">
                    <a
                      href={app.entryUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center gap-1 font-mono text-xs text-[#3B6E8C] hover:underline"
                    >
                      {app.entryUrl}
                      <ExternalLink className="h-3 w-3" />
                    </a>
                    <div className="text-[11px] text-[#9AA29D]">{app.openMode === 'blank' ? '新窗口' : '当前窗口'}</div>
                  </td>
                  <td className="px-5 py-3 text-xs text-[#5C6560]">
                    {app.visibleRoles.length ? app.visibleRoles.join(', ') : <span className="text-[#9AA29D]">所有人</span>}
                  </td>
                  <td className="px-5 py-3">
                    <select
                      value={app.status}
                      onChange={(e) => void changeStatus(app, e.target.value as AppStatus)}
                      className={`cursor-pointer rounded-full border-0 px-2.5 py-1 text-xs font-medium outline-none ${STATUS_STYLE[app.status]}`}
                      data-testid={`status-${app.code}`}
                    >
                      {(Object.keys(STATUS_LABEL) as AppStatus[]).map((s) => (
                        <option key={s} value={s}>
                          {STATUS_LABEL[s]}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className="px-5 py-3">
                    <div className="flex justify-end gap-1.5">
                      <Button size="sm" variant="outline" icon={<Pencil className="h-3.5 w-3.5" />} onClick={() => openForm(app)}>
                        编辑
                      </Button>
                      <Button
                        size="sm"
                        variant="danger"
                        icon={<Trash2 className="h-3.5 w-3.5" />}
                        onClick={() => void remove(app)}
                        data-testid={`delete-${app.code}`}
                      >
                        删除
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <AppFormModal
        open={modalOpen}
        editing={editing}
        nextSortOrder={nextSortOrder}
        onClose={() => setModalOpen(false)}
        onSubmit={handleSubmit}
      />
    </div>
  );
}

function bySort(a: PortalApp, b: PortalApp) {
  return a.sortOrder - b.sortOrder || a.id - b.id;
}

function IconBtn({
  title,
  disabled,
  onClick,
  children,
}: {
  title: string;
  disabled?: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      title={title}
      disabled={disabled}
      onClick={onClick}
      className="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-full text-[#5A635E] transition hover:bg-[#F4EFE6] hover:text-[#1E2421] disabled:cursor-not-allowed disabled:opacity-30"
    >
      {children}
    </button>
  );
}
