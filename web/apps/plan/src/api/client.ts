import { ApiError, apiRequest, createApiClient, type SSOUserInfo } from '@website/shared';
import {
  ChecklistItem,
  DayItinerary,
  PlanStatus,
  TravelPlan,
  UserProfile,
  VisitedPlace,
} from '../types/travel';

export { ApiError, type SSOUserInfo };

export const API_BASE = '/api/my-plan-step';

export interface BackupPayload {
  profile: UserProfile;
  visitedPlaces: VisitedPlace[];
  travelPlans: TravelPlan[];
}

export interface GeocodeCandidate {
  title: string;
  address: string;
  city: string;
  country: string;
  countryCode: string;
  continent: '亚洲' | '欧洲' | '北美洲' | '大洋洲' | '非洲' | '南美洲';
  lat: number;
  lng: number;
  source: string;
}

export interface GeocodeSearchResult {
  items: GeocodeCandidate[];
  warning?: string;
}

const client = createApiClient({ baseUrl: API_BASE });

export const travelApi = {
  // 当前 SSO 登录身份
  getMe: () => client.request<SSOUserInfo>('/me'),

  // 调用 Guard-Dog SSO 退出登录（同主域或经开发代理转发）
  logout: (ssoBaseUrl?: string) => {
    const base = (ssoBaseUrl ?? '').trim().replace(/\/+$/, '');
    const url = base ? `${base}/api/auth/logout` : '/api/auth/logout';
    return apiRequest<{ logged_out: boolean }>(url, { method: 'POST' });
  },

  // 个人名片
  getProfile: () => client.request<UserProfile>('/profile'),
  updateProfile: (data: Partial<UserProfile> & { name: string }) =>
    client.request<UserProfile>('/profile', {
      method: 'PUT',
      body: data,
    }),

  // 已打卡足迹
  listVisited: (params?: { continent?: string; q?: string }) => {
    const query = new URLSearchParams();
    if (params?.continent && params.continent !== '全部') {
      query.set('continent', params.continent);
    }
    if (params?.q?.trim()) {
      query.set('q', params.q.trim());
    }
    const qs = query.toString();
    return client.request<VisitedPlace[]>(`/visited${qs ? `?${qs}` : ''}`);
  },
  createVisited: (place: Omit<VisitedPlace, 'id'>) =>
    client.request<VisitedPlace>('/visited', {
      method: 'POST',
      body: place,
    }),
  updateVisited: (id: string, place: Omit<VisitedPlace, 'id'>) =>
    client.request<VisitedPlace>(`/visited/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: place,
    }),
  deleteVisited: (id: string) =>
    client.request<{ deleted: boolean }>(`/visited/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),

  // 旅行计划
  listPlans: (status?: string) => {
    const qs = status && status !== 'all' ? `?status=${encodeURIComponent(status)}` : '';
    return client.request<TravelPlan[]>(`/plans${qs}`);
  },
  createPlan: (plan: Omit<TravelPlan, 'id'>) =>
    client.request<TravelPlan>('/plans', {
      method: 'POST',
      body: plan,
    }),
  updatePlan: (id: string, plan: Omit<TravelPlan, 'id'>) =>
    client.request<TravelPlan>(`/plans/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: plan,
    }),
  updatePlanStatus: (id: string, status: PlanStatus) =>
    client.request<TravelPlan>(`/plans/${encodeURIComponent(id)}/status`, {
      method: 'PATCH',
      body: { status },
    }),
  deletePlan: (id: string) =>
    client.request<{ deleted: boolean }>(`/plans/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
  convertPlanToVisited: (id: string) =>
    client.request<VisitedPlace>(`/plans/${encodeURIComponent(id)}/convert-to-visited`, {
      method: 'POST',
      body: {},
    }),

  // 行前清单
  addChecklistItem: (planId: string, text: string) =>
    client.request<ChecklistItem>(`/plans/${encodeURIComponent(planId)}/checklist`, {
      method: 'POST',
      body: { text },
    }),
  updateChecklistItem: (
    planId: string,
    itemId: string,
    data: { done?: boolean; text?: string },
  ) =>
    client.request<ChecklistItem>(
      `/plans/${encodeURIComponent(planId)}/checklist/${encodeURIComponent(itemId)}`,
      {
        method: 'PATCH',
        body: data,
      },
    ),
  deleteChecklistItem: (planId: string, itemId: string) =>
    client.request<{ deleted: boolean }>(
      `/plans/${encodeURIComponent(planId)}/checklist/${encodeURIComponent(itemId)}`,
      {
        method: 'DELETE',
      },
    ),

  // 每日行程
  addItineraryDay: (planId: string, title: string, activities: string[]) =>
    client.request<DayItinerary>(`/plans/${encodeURIComponent(planId)}/itinerary`, {
      method: 'POST',
      body: { title, activities },
    }),
  deleteItineraryDay: (planId: string, dayId: string) =>
    client.request<{ deleted: boolean }>(
      `/plans/${encodeURIComponent(planId)}/itinerary/${encodeURIComponent(dayId)}`,
      {
        method: 'DELETE',
      },
    ),

  // 地理编码（腾讯地图 + 内置城市兜底）
  geocode: (q: string) =>
    client.request<GeocodeSearchResult>(`/geocode?q=${encodeURIComponent(q.trim())}`),

  // 封面上传
  uploadCover: async (file: File) => {
    const form = new FormData();
    form.append('file', file);
    const data = await client.request<{ url: string }>('/uploads/cover', {
      method: 'POST',
      body: form,
    });
    return data.url;
  },

  // 备份与恢复
  exportBackup: () => client.request<BackupPayload>('/backup/export'),
  importBackup: (payload: BackupPayload) =>
    client.request<BackupPayload>('/backup/import', {
      method: 'POST',
      body: payload,
    }),
  resetDemo: () =>
    client.request<BackupPayload>('/backup/reset-demo', {
      method: 'POST',
    }),
};
