import { useEffect, useState, type ReactNode } from 'react';
import { Button, Modal } from '@website/ui';
import { STATUS_LABEL, type AppStatus, type PortalApp, type UpsertAppRequest } from '../api/client';
import { APP_ICONS, AppIcon } from './AppIcon';
import { AppCard } from './AppCard';

const EMPTY: UpsertAppRequest = {
  code: '',
  name: '',
  description: '',
  icon: 'app-window',
  coverUrl: '',
  entryUrl: '',
  openMode: 'self',
  status: 'online',
  visibleRoles: [],
  badge: '',
  sortOrder: 0,
};

function toForm(app: PortalApp | null, nextSort: number): UpsertAppRequest {
  if (!app) return { ...EMPTY, sortOrder: nextSort };
  const { code, name, description, icon, coverUrl, entryUrl, openMode, status, visibleRoles, badge, sortOrder } = app;
  return { code, name, description, icon, coverUrl, entryUrl, openMode, status, visibleRoles, badge, sortOrder };
}

export interface AppFormModalProps {
  open: boolean;
  editing: PortalApp | null;
  nextSortOrder: number;
  onClose: () => void;
  onSubmit: (body: UpsertAppRequest) => Promise<boolean>;
}

export function AppFormModal({ open, editing, nextSortOrder, onClose, onSubmit }: AppFormModalProps) {
  const [form, setForm] = useState<UpsertAppRequest>(EMPTY);
  const [rolesText, setRolesText] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    const next = toForm(editing, nextSortOrder);
    setForm(next);
    setRolesText((next.visibleRoles ?? []).join(', '));
  }, [open, editing, nextSortOrder]);

  const set = <K extends keyof UpsertAppRequest>(key: K, value: UpsertAppRequest[K]) =>
    setForm((prev) => ({ ...prev, [key]: value }));

  const onCodeChange = (code: string) => {
    setForm((prev) => {
      const autoEntry = !prev.entryUrl || prev.entryUrl === `/${prev.code}/`;
      return { ...prev, code, entryUrl: autoEntry && code ? `/${code}/` : prev.entryUrl };
    });
  };

  const submit = async () => {
    setSaving(true);
    const visibleRoles = rolesText
      .split(/[,，\s]+/)
      .map((r) => r.trim())
      .filter(Boolean);
    const ok = await onSubmit({ ...form, visibleRoles });
    setSaving(false);
    if (ok) onClose();
  };

  const preview: PortalApp = {
    id: editing?.id ?? 0,
    createdAt: '',
    updatedAt: '',
    code: form.code || 'code',
    name: form.name || '入口名称',
    description: form.description ?? '',
    icon: form.icon || 'app-window',
    coverUrl: form.coverUrl ?? '',
    entryUrl: form.entryUrl,
    openMode: form.openMode ?? 'self',
    status: form.status ?? 'online',
    visibleRoles: [],
    badge: form.badge ?? '',
    sortOrder: form.sortOrder ?? 0,
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      widthClass="max-w-4xl"
      title={editing ? `编辑入口 · ${editing.name}` : '新增入口'}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            取消
          </Button>
          <Button loading={saving} onClick={() => void submit()} data-testid="app-form-submit">
            保存
          </Button>
        </>
      }
    >
      <div className="grid gap-6 md:grid-cols-[1fr_280px]">
        <div className="grid grid-cols-2 gap-4">
          <Field label="编码 *" hint="小写字母/数字/中划线，同时是 /<code>/ 路径">
            <input
              className="editorial-input px-3 py-2 text-sm"
              value={form.code}
              disabled={!!editing}
              onChange={(e) => onCodeChange(e.target.value.trim().toLowerCase())}
              placeholder="my-plan-step"
              data-testid="app-form-code"
            />
          </Field>
          <Field label="名称 *">
            <input
              className="editorial-input px-3 py-2 text-sm"
              value={form.name}
              onChange={(e) => set('name', e.target.value)}
              placeholder="步履印记"
              data-testid="app-form-name"
            />
          </Field>
          <Field label="入口地址 *" hint="站内路径如 /my-plan-step/，或白名单内 https 地址" wide>
            <input
              className="editorial-input px-3 py-2 font-mono text-sm"
              value={form.entryUrl}
              onChange={(e) => set('entryUrl', e.target.value.trim())}
              placeholder="/my-plan-step/"
              data-testid="app-form-entry"
            />
          </Field>
          <Field label="描述" wide>
            <textarea
              className="editorial-input min-h-[72px] px-3 py-2 text-sm"
              value={form.description}
              onChange={(e) => set('description', e.target.value)}
              placeholder="一句话介绍这个子系统"
            />
          </Field>
          <Field label="状态">
            <select
              className="editorial-input px-3 py-2 text-sm"
              value={form.status}
              onChange={(e) => set('status', e.target.value as AppStatus)}
            >
              {(Object.keys(STATUS_LABEL) as AppStatus[]).map((s) => (
                <option key={s} value={s}>
                  {STATUS_LABEL[s]}
                </option>
              ))}
            </select>
          </Field>
          <Field label="打开方式">
            <select
              className="editorial-input px-3 py-2 text-sm"
              value={form.openMode}
              onChange={(e) => set('openMode', e.target.value as UpsertAppRequest['openMode'])}
            >
              <option value="self">当前窗口</option>
              <option value="blank">新窗口</option>
            </select>
          </Field>
          <Field label="角标" hint="如 NEW / BETA，留空不显示">
            <input className="editorial-input px-3 py-2 text-sm" value={form.badge} onChange={(e) => set('badge', e.target.value)} />
          </Field>
          <Field label="排序" hint="数值越小越靠前">
            <input
              type="number"
              className="editorial-input px-3 py-2 text-sm"
              value={form.sortOrder}
              onChange={(e) => set('sortOrder', Number(e.target.value) || 0)}
            />
          </Field>
          <Field label="可见角色" hint="逗号分隔，留空表示所有人可见" wide>
            <input
              className="editorial-input px-3 py-2 text-sm"
              value={rolesText}
              onChange={(e) => setRolesText(e.target.value)}
              placeholder="admin, editor"
            />
          </Field>
          <Field label="封面图" hint="可选，/ 开头路径或 https 地址" wide>
            <input className="editorial-input px-3 py-2 text-sm" value={form.coverUrl} onChange={(e) => set('coverUrl', e.target.value.trim())} />
          </Field>
          <Field label="图标" wide group>
            <div className="flex flex-wrap gap-1.5">
              {Object.keys(APP_ICONS).map((name) => (
                <button
                  key={name}
                  type="button"
                  title={name}
                  onClick={() => set('icon', name)}
                  className={`flex h-9 w-9 cursor-pointer items-center justify-center rounded-xl border transition ${
                    form.icon === name
                      ? 'border-[#2F5D50] bg-[#2F5D50] text-white'
                      : 'border-[#E4DDD0] bg-white text-[#5C6560] hover:border-[#2F5D50]/50'
                  }`}
                >
                  <AppIcon name={name} className="h-4 w-4" />
                </button>
              ))}
            </div>
          </Field>
        </div>

        <div className="self-start md:sticky md:top-0">
          <div className="mb-2 text-xs font-medium text-[#6B746F]">首页卡片预览</div>
          <AppCard app={preview} />
        </div>
      </div>
    </Modal>
  );
}

/** group=true 时用 div 包裹：<label> 内含多个按钮会把点击转发给第一个按钮 */
function Field({
  label,
  hint,
  wide,
  group,
  children,
}: {
  label: string;
  hint?: string;
  wide?: boolean;
  group?: boolean;
  children: ReactNode;
}) {
  const Wrapper = group ? 'div' : 'label';
  return (
    <Wrapper className={`flex flex-col gap-1.5 ${wide ? 'col-span-2' : ''}`} role={group ? 'group' : undefined} aria-label={group ? label : undefined}>
      <span className="text-xs font-medium text-[#3A433E]">{label}</span>
      {children}
      {hint && <span className="text-[11px] text-[#9AA29D]">{hint}</span>}
    </Wrapper>
  );
}
