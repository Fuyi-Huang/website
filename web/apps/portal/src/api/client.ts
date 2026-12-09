import { createApiClient } from '@website/shared';
import type { components } from './schema';

type Schemas = components['schemas'];

export type PortalApp = Schemas['PortalApp'];
export type AppStatus = Schemas['AppStatus'];
export type OpenMode = Schemas['OpenMode'];
export type UpsertAppRequest = Schemas['UpsertAppRequest'];
export type SortItem = Schemas['UpdateSortRequest']['items'][number];

export const API_BASE = '/api/portal';
export const ME_URL = `${API_BASE}/me`;

const client = createApiClient({ baseUrl: API_BASE });

export const portalApi = {
  listApps: () => client.request<PortalApp[]>('/apps'),

  admin: {
    list: () => client.request<PortalApp[]>('/admin/apps'),
    create: (body: UpsertAppRequest) => client.request<PortalApp>('/admin/apps', { method: 'POST', body }),
    update: (id: number, body: UpsertAppRequest) =>
      client.request<PortalApp>(`/admin/apps/${id}`, { method: 'PUT', body }),
    updateStatus: (id: number, status: AppStatus) =>
      client.request<PortalApp>(`/admin/apps/${id}/status`, { method: 'PATCH', body: { status } }),
    sort: (items: SortItem[]) => client.request<PortalApp[]>('/admin/apps/sort', { method: 'PUT', body: { items } }),
    remove: (id: number) => client.request<{ deleted: boolean }>(`/admin/apps/${id}`, { method: 'DELETE' }),
  },
};

export const STATUS_LABEL: Record<AppStatus, string> = {
  online: '已上线',
  maintenance: '维护中',
  coming_soon: '敬请期待',
  offline: '已下线',
};

/** 按 openMode 打开入口；外部地址新窗口打开时切断 opener 引用 */
export function openApp(app: Pick<PortalApp, 'entryUrl' | 'openMode'>) {
  if (app.openMode === 'blank') {
    window.open(app.entryUrl, '_blank', 'noopener,noreferrer');
  } else {
    window.location.assign(app.entryUrl);
  }
}
