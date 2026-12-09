import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';
import { useAuth } from '@website/auth';
import { useToast } from '@website/ui';
import { DEFAULT_PROFILE, INITIAL_TRAVEL_PLANS, INITIAL_VISITED_PLACES } from '../data/mockData';
import { travelApi, type BackupPayload } from '../api/client';
import type { PlanStatus, TravelPlan, UserProfile, VisitedPlace } from '../types/travel';

export type EntryMode = 'visited' | 'plan';
type SelectedRef = { kind: 'visited' | 'plan'; id: string } | null;
export type SelectedItem = { kind: 'visited'; data: VisitedPlace } | { kind: 'plan'; data: TravelPlan } | null;

export interface SummaryStats {
  cities: number;
  countries: number;
  totalDays: number;
  plans: number;
}

interface TravelDataValue {
  profile: UserProfile;
  visitedPlaces: VisitedPlace[];
  travelPlans: TravelPlan[];
  /** 按出发日期倒序 */
  sortedVisited: VisitedPlace[];
  summaryStats: SummaryStats;
  loading: boolean;
  /** 后端不可达，当前展示本地演示数据 */
  backendOffline: boolean;
  reload: () => Promise<void>;

  selectedItem: SelectedItem;
  select: (kind: 'visited' | 'plan', id: string) => void;
  clearSelection: () => void;

  entryModal: { open: boolean; mode: EntryMode; editingPlan: TravelPlan | null };
  openEntryModal: (mode: EntryMode, editingPlan?: TravelPlan | null) => void;
  closeEntryModal: () => void;

  addVisited: (place: Omit<VisitedPlace, 'id'>) => Promise<boolean>;
  deleteVisited: (id: string) => Promise<void>;
  addPlan: (plan: Omit<TravelPlan, 'id'>) => Promise<boolean>;
  updatePlan: (id: string, plan: Omit<TravelPlan, 'id'>) => Promise<boolean>;
  deletePlan: (id: string) => Promise<void>;
  updatePlanStatus: (planId: string, status: PlanStatus) => Promise<void>;
  convertToVisited: (plan: TravelPlan) => Promise<void>;
  toggleChecklist: (planId: string, itemId: string) => Promise<void>;
  addChecklistItem: (planId: string, text: string) => Promise<void>;
  addItineraryDay: (planId: string, title: string, activities: string[]) => Promise<void>;
  updateProfile: (name: string, tagline: string) => Promise<boolean>;
  exportJson: () => Promise<void>;
  importJson: (file: File) => void;
  resetDemo: () => Promise<void>;
}

const TravelDataContext = createContext<TravelDataValue | null>(null);

export function useTravelData(): TravelDataValue {
  const ctx = useContext(TravelDataContext);
  if (!ctx) throw new Error('useTravelData must be used inside <TravelDataProvider>');
  return ctx;
}

const errMsg = (prefix: string, err: unknown, fallback: string) =>
  err instanceof Error ? `${prefix}：${err.message}` : fallback;

export function TravelDataProvider({ children }: { children: ReactNode }) {
  const { status, refresh } = useAuth();
  const { notify } = useToast();

  const [profile, setProfile] = useState<UserProfile>(DEFAULT_PROFILE);
  const [visitedPlaces, setVisitedPlaces] = useState<VisitedPlace[]>([]);
  const [travelPlans, setTravelPlans] = useState<TravelPlan[]>([]);
  const [loading, setLoading] = useState(true);
  const [backendOffline, setBackendOffline] = useState(false);
  const [selectedRef, setSelectedRef] = useState<SelectedRef>(null);
  const [entryModal, setEntryModal] = useState<TravelDataValue['entryModal']>({
    open: false,
    mode: 'visited',
    editingPlan: null,
  });

  const fail = useCallback((prefix: string, err: unknown, fallback: string) => notify(errMsg(prefix, err, fallback), 'error'), [notify]);

  const applyBackup = (data: BackupPayload) => {
    setProfile(data.profile);
    setVisitedPlaces(data.visitedPlaces);
    setTravelPlans(data.travelPlans);
  };

  const fallbackToDemo = useCallback(() => {
    setBackendOffline(true);
    setVisitedPlaces((prev) => (prev.length > 0 ? prev : INITIAL_VISITED_PLACES));
    setTravelPlans((prev) => (prev.length > 0 ? prev : INITIAL_TRAVEL_PLANS));
  }, []);

  const loadAll = useCallback(async () => {
    setLoading(true);
    try {
      const [p, v, t] = await Promise.all([travelApi.getProfile(), travelApi.listVisited(), travelApi.listPlans()]);
      setProfile(p);
      setVisitedPlaces(v);
      setTravelPlans(t);
      setBackendOffline(false);
    } catch {
      fallbackToDemo();
    } finally {
      setLoading(false);
    }
  }, [fallbackToDemo]);

  useEffect(() => {
    if (status === 'authenticated') {
      void loadAll();
    } else if (status === 'error') {
      fallbackToDemo();
      setLoading(false);
    }
  }, [status, loadAll, fallbackToDemo]);

  const reload = useCallback(async () => {
    if (status === 'authenticated') await loadAll();
    else await refresh();
  }, [status, loadAll, refresh]);

  const selectedItem = useMemo<SelectedItem>(() => {
    if (!selectedRef) return null;
    if (selectedRef.kind === 'visited') {
      const found = visitedPlaces.find((v) => v.id === selectedRef.id);
      return found ? { kind: 'visited', data: found } : null;
    }
    const found = travelPlans.find((p) => p.id === selectedRef.id);
    return found ? { kind: 'plan', data: found } : null;
  }, [selectedRef, visitedPlaces, travelPlans]);

  const sortedVisited = useMemo(
    () => [...visitedPlaces].sort((a, b) => b.startDate.localeCompare(a.startDate)),
    [visitedPlaces],
  );

  const summaryStats = useMemo<SummaryStats>(
    () => ({
      cities: visitedPlaces.length,
      countries: new Set(visitedPlaces.map((p) => p.country)).size,
      totalDays: visitedPlaces.reduce((acc, p) => acc + p.days, 0),
      plans: travelPlans.length,
    }),
    [visitedPlaces, travelPlans],
  );

  const patchPlan = (planId: string, fn: (p: TravelPlan) => TravelPlan) =>
    setTravelPlans((prev) => prev.map((p) => (p.id === planId ? fn(p) : p)));

  const setChecklistDone = (planId: string, itemId: string, done: boolean) =>
    patchPlan(planId, (p) => ({
      ...p,
      checklist: p.checklist.map((item) => (item.id === itemId ? { ...item, done } : item)),
    }));

  const value: TravelDataValue = {
    profile,
    visitedPlaces,
    travelPlans,
    sortedVisited,
    summaryStats,
    loading,
    backendOffline,
    reload,

    selectedItem,
    select: (kind, id) => setSelectedRef({ kind, id }),
    clearSelection: () => setSelectedRef(null),

    entryModal,
    openEntryModal: (mode, editingPlan = null) => setEntryModal({ open: true, mode, editingPlan }),
    closeEntryModal: () => setEntryModal((prev) => ({ ...prev, open: false, editingPlan: null })),

    addVisited: async (place) => {
      try {
        const created = await travelApi.createVisited(place);
        setVisitedPlaces((prev) => [created, ...prev]);
        setSelectedRef({ kind: 'visited', id: created.id });
        notify(`已点亮新足迹：${created.city} · ${created.country}`);
        return true;
      } catch (err) {
        fail('保存失败', err, '保存足迹失败');
        return false;
      }
    },

    deleteVisited: async (id) => {
      try {
        await travelApi.deleteVisited(id);
        setVisitedPlaces((prev) => prev.filter((p) => p.id !== id));
        notify('已移除该足迹记录');
      } catch (err) {
        fail('删除失败', err, '删除足迹失败');
      }
    },

    addPlan: async (plan) => {
      try {
        const created = await travelApi.createPlan(plan);
        setTravelPlans((prev) => [created, ...prev]);
        setSelectedRef({ kind: 'plan', id: created.id });
        notify(`已创建新计划：${created.title}`);
        return true;
      } catch (err) {
        fail('创建失败', err, '创建旅行计划失败');
        return false;
      }
    },

    updatePlan: async (id, plan) => {
      try {
        const updated = await travelApi.updatePlan(id, plan);
        patchPlan(id, () => updated);
        notify(`已更新旅行计划：${updated.title}`);
        return true;
      } catch (err) {
        fail('更新失败', err, '更新旅行计划失败');
        return false;
      }
    },

    deletePlan: async (id) => {
      try {
        await travelApi.deletePlan(id);
        setTravelPlans((prev) => prev.filter((p) => p.id !== id));
        notify('已删除该旅行计划');
      } catch (err) {
        fail('删除失败', err, '删除计划失败');
      }
    },

    updatePlanStatus: async (planId, nextStatus) => {
      try {
        const updated = await travelApi.updatePlanStatus(planId, nextStatus);
        patchPlan(planId, () => updated);
      } catch (err) {
        fail('更新失败', err, '切换状态失败');
      }
    },

    convertToVisited: async (plan) => {
      try {
        const converted = await travelApi.convertPlanToVisited(plan.id);
        setVisitedPlaces((prev) => [converted, ...prev]);
        setTravelPlans((prev) => prev.filter((p) => p.id !== plan.id));
        setSelectedRef({ kind: 'visited', id: converted.id });
        notify(`恭喜圆梦！「${plan.city}」已点亮为已打卡足迹`);
      } catch (err) {
        fail('转换失败', err, '转为打卡失败');
      }
    },

    toggleChecklist: async (planId, itemId) => {
      const target = travelPlans.find((p) => p.id === planId)?.checklist.find((c) => c.id === itemId);
      if (!target) return;
      const nextDone = !target.done;
      setChecklistDone(planId, itemId, nextDone);
      try {
        await travelApi.updateChecklistItem(planId, itemId, { done: nextDone });
      } catch (err) {
        setChecklistDone(planId, itemId, !nextDone);
        fail('同步失败', err, '更新待办失败');
      }
    },

    addChecklistItem: async (planId, text) => {
      try {
        const created = await travelApi.addChecklistItem(planId, text);
        patchPlan(planId, (p) => ({ ...p, checklist: [...p.checklist, created] }));
      } catch (err) {
        fail('添加失败', err, '添加待办失败');
      }
    },

    addItineraryDay: async (planId, title, activities) => {
      try {
        const created = await travelApi.addItineraryDay(planId, title, activities);
        patchPlan(planId, (p) => ({ ...p, itinerary: [...p.itinerary, created] }));
        notify('已新增一日行程安排');
      } catch (err) {
        fail('新增失败', err, '新增行程失败');
      }
    },

    updateProfile: async (name, tagline) => {
      try {
        const updated = await travelApi.updateProfile({
          name: name.trim() || profile.name,
          tagline: tagline.trim() || profile.tagline,
        });
        setProfile(updated);
        notify('个人手账名片已更新');
        return true;
      } catch (err) {
        fail('保存失败', err, '更新名片失败');
        return false;
      }
    },

    exportJson: async () => {
      try {
        const data = await travelApi.exportBackup();
        const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
        const a = document.createElement('a');
        a.href = url;
        a.download = `my-plan-step-backup-${new Date().toISOString().slice(0, 10)}.json`;
        a.click();
        URL.revokeObjectURL(url);
        notify('已导出数据库旅行手账 JSON 备份');
      } catch (err) {
        fail('导出失败', err, '导出失败');
      }
    },

    importJson: (file) => {
      const reader = new FileReader();
      reader.onload = async () => {
        try {
          applyBackup(await travelApi.importBackup(JSON.parse(String(reader.result)) as BackupPayload));
          notify('备份数据已成功写入数据库并恢复');
        } catch (err) {
          fail('导入失败', err, 'JSON 格式不正确');
        }
      };
      reader.readAsText(file);
    },

    resetDemo: async () => {
      try {
        applyBackup(await travelApi.resetDemo());
        notify('已重置数据库为初始示例数据');
      } catch (err) {
        fail('重置失败', err, '重置失败');
      }
    },
  };

  return <TravelDataContext.Provider value={value}>{children}</TravelDataContext.Provider>;
}
