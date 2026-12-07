import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Calendar,
  Check,
  Compass,
  Edit3,
  Globe2,
  LayoutGrid,
  ListTree,
  Lock,
  LogIn,
  MapPin,
  PlaneTakeoff,
  RefreshCw,
  Search,
  Sparkles,
  Star,
  WifiOff,
} from 'lucide-react';
import { redirectToSSOLogin, type UnauthorizedPayload } from '@website/shared';
import {
  DEFAULT_PROFILE,
  INITIAL_TRAVEL_PLANS,
  INITIAL_VISITED_PLACES,
} from './data/mockData';
import { ApiError, BackupPayload, type SSOUserInfo, travelApi } from './api/client';
import {
  ActiveTab,
  Continent,
  PlanStatus,
  TravelPlan,
  UserProfile,
  VisitedPlace,
} from './types/travel';
import { Navbar } from './components/Navbar';
import { WorldFootprintMap } from './components/WorldFootprintMap';
import { PlaceCard } from './components/PlaceCard';
import { PlanBoard } from './components/PlanBoard';
import { DetailDrawer } from './components/DetailDrawer';
import { AddEntryModal } from './components/AddEntryModal';
import { InsightsView } from './components/InsightsView';
import { SmartImage } from './components/SmartImage';

export function App() {
  const [profile, setProfile] = useState<UserProfile>(DEFAULT_PROFILE);
  const [visitedPlaces, setVisitedPlaces] = useState<VisitedPlace[]>([]);
  const [travelPlans, setTravelPlans] = useState<TravelPlan[]>([]);

  const [loading, setLoading] = useState(true);
  const [backendOffline, setBackendOffline] = useState(false);
  const [currentUser, setCurrentUser] = useState<SSOUserInfo | null>(null);
  const [authRequired, setAuthRequired] = useState<{ loginUrl: string } | null>(null);

  const [activeTab, setActiveTab] = useState<ActiveTab>('explore');
  const [selectedRef, setSelectedRef] = useState<
    { kind: 'visited' | 'plan'; id: string } | null
  >(null);

  const [addModalOpen, setAddModalOpen] = useState(false);
  const [addModalMode, setAddModalMode] = useState<'visited' | 'plan'>('visited');
  const [editingPlan, setEditingPlan] = useState<TravelPlan | null>(null);

  // 去过的地方筛选与视图模式
  const [searchQuery, setSearchQuery] = useState('');
  const [continentFilter, setContinentFilter] = useState<'全部' | Continent>('全部');
  const [visitedViewMode, setVisitedViewMode] = useState<'grid' | 'timeline'>('grid');

  // 内联编辑签名
  const [editingProfile, setEditingProfile] = useState(false);
  const [draftName, setDraftName] = useState(profile.name);
  const [draftTagline, setDraftTagline] = useState(profile.tagline);

  // Toast 提示
  const [toast, setToast] = useState<string | null>(null);

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    window.setTimeout(() => {
      setToast((prev) => (prev === msg ? null : prev));
    }, 3000);
  }, []);

  const loadAllData = useCallback(async () => {
    setLoading(true);
    try {
      const me = await travelApi.getMe();
      setCurrentUser(me);
      setAuthRequired(null);

      const [remoteProfile, remoteVisited, remotePlans] = await Promise.all([
        travelApi.getProfile(),
        travelApi.listVisited(),
        travelApi.listPlans(),
      ]);
      setProfile(remoteProfile);
      setVisitedPlaces(remoteVisited);
      setTravelPlans(remotePlans);
      setBackendOffline(false);
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        const info = (err.data as UnauthorizedPayload | undefined) ?? {};
        setCurrentUser(null);
        setBackendOffline(false);
        setAuthRequired({ loginUrl: info.login_url || '/login' });
      } else {
        setBackendOffline(true);
        // 后端暂未连接时回退展示默认示例，避免空白页
        setProfile((prev) => prev || DEFAULT_PROFILE);
        setVisitedPlaces((prev) => (prev.length > 0 ? prev : INITIAL_VISITED_PLANS_FALLBACK_VISITED));
        setTravelPlans((prev) => (prev.length > 0 ? prev : INITIAL_TRAVEL_PLANS));
      }
    } finally {
      setLoading(false);
    }
  }, []);

  const handleLogout = useCallback(async () => {
    const ssoBase = currentUser?.ssoBaseUrl;
    try {
      await travelApi.logout(ssoBase);
    } catch {
      // 忽略网络错误，直接引导至 SSO 登录页
    }
    setCurrentUser(null);
    redirectToSSOLogin(ssoBase);
  }, [currentUser]);

  useEffect(() => {
    void loadAllData();
  }, [loadAllData]);

  // 当前抽屉选中对象（实时绑定最新状态）
  const selectedItem = useMemo(() => {
    if (!selectedRef) return null;
    if (selectedRef.kind === 'visited') {
      const found = visitedPlaces.find((v) => v.id === selectedRef.id);
      return found ? ({ kind: 'visited', data: found } as const) : null;
    }
    const found = travelPlans.find((p) => p.id === selectedRef.id);
    return found ? ({ kind: 'plan', data: found } as const) : null;
  }, [selectedRef, visitedPlaces, travelPlans]);

  // 核心统计
  const summaryStats = useMemo(() => {
    const countries = new Set(visitedPlaces.map((p) => p.country));
    const totalDays = visitedPlaces.reduce((acc, p) => acc + p.days, 0);
    return {
      cities: visitedPlaces.length,
      countries: countries.size,
      totalDays,
      plans: travelPlans.length,
    };
  }, [visitedPlaces, travelPlans]);

  // 排序后的已打卡列表
  const sortedVisited = useMemo(
    () => [...visitedPlaces].sort((a, b) => b.startDate.localeCompare(a.startDate)),
    [visitedPlaces]
  );

  const filteredVisited = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return sortedVisited.filter((p) => {
      if (continentFilter !== '全部' && p.continent !== continentFilter) return false;
      if (!q) return true;
      return (
        p.city.toLowerCase().includes(q) ||
        p.country.toLowerCase().includes(q) ||
        p.summary.toLowerCase().includes(q) ||
        p.tags.some((t) => t.toLowerCase().includes(q))
      );
    });
  }, [sortedVisited, searchQuery, continentFilter]);

  // 按年份分组的时间轴数据
  const timelineGroups = useMemo(() => {
    const map = new Map<string, VisitedPlace[]>();
    filteredVisited.forEach((p) => {
      const yr = p.startDate.slice(0, 4);
      const list = map.get(yr) ?? [];
      list.push(p);
      map.set(yr, list);
    });
    return Array.from(map.entries()).sort((a, b) => b[0].localeCompare(a[0]));
  }, [filteredVisited]);

  // ==================== API 数据操作 Handlers ====================

  const handleAddVisited = async (place: Omit<VisitedPlace, 'id'>): Promise<boolean> => {
    try {
      const created = await travelApi.createVisited(place);
      setVisitedPlaces((prev) => [created, ...prev]);
      setSelectedRef({ kind: 'visited', id: created.id });
      showToast(`已点亮新足迹：${created.city} · ${created.country}`);
      return true;
    } catch (err) {
      showToast(err instanceof Error ? `保存失败：${err.message}` : '保存足迹失败');
      return false;
    }
  };

  const handleAddPlan = async (plan: Omit<TravelPlan, 'id'>): Promise<boolean> => {
    try {
      const created = await travelApi.createPlan(plan);
      setTravelPlans((prev) => [created, ...prev]);
      setSelectedRef({ kind: 'plan', id: created.id });
      showToast(`已创建新计划：${created.title}`);
      return true;
    } catch (err) {
      showToast(err instanceof Error ? `创建失败：${err.message}` : '创建旅行计划失败');
      return false;
    }
  };

  const handleUpdatePlan = async (
    id: string,
    plan: Omit<TravelPlan, 'id'>
  ): Promise<boolean> => {
    try {
      const updated = await travelApi.updatePlan(id, plan);
      setTravelPlans((prev) => prev.map((p) => (p.id === id ? updated : p)));
      showToast(`已更新旅行计划：${updated.title}`);
      return true;
    } catch (err) {
      showToast(err instanceof Error ? `更新失败：${err.message}` : '更新旅行计划失败');
      return false;
    }
  };

  const handleDeleteVisited = async (id: string) => {
    try {
      await travelApi.deleteVisited(id);
      setVisitedPlaces((prev) => prev.filter((p) => p.id !== id));
      showToast('已移除该足迹记录');
    } catch (err) {
      showToast(err instanceof Error ? `删除失败：${err.message}` : '删除足迹失败');
    }
  };

  const handleDeletePlan = async (id: string) => {
    try {
      await travelApi.deletePlan(id);
      setTravelPlans((prev) => prev.filter((p) => p.id !== id));
      showToast('已删除该旅行计划');
    } catch (err) {
      showToast(err instanceof Error ? `删除失败：${err.message}` : '删除计划失败');
    }
  };

  const handleToggleChecklist = async (planId: string, itemId: string) => {
    const plan = travelPlans.find((p) => p.id === planId);
    const target = plan?.checklist.find((c) => c.id === itemId);
    if (!target) return;
    const nextDone = !target.done;

    // 乐观更新 UI
    setTravelPlans((prev) =>
      prev.map((p) =>
        p.id !== planId
          ? p
          : {
              ...p,
              checklist: p.checklist.map((item) =>
                item.id === itemId ? { ...item, done: nextDone } : item
              ),
            }
      )
    );

    try {
      await travelApi.updateChecklistItem(planId, itemId, { done: nextDone });
    } catch (err) {
      // 失败回滚
      setTravelPlans((prev) =>
        prev.map((p) =>
          p.id !== planId
            ? p
            : {
                ...p,
                checklist: p.checklist.map((item) =>
                  item.id === itemId ? { ...item, done: !nextDone } : item
                ),
              }
        )
      );
      showToast(err instanceof Error ? `同步失败：${err.message}` : '更新待办失败');
    }
  };

  const handleAddChecklistItem = async (planId: string, text: string) => {
    try {
      const created = await travelApi.addChecklistItem(planId, text);
      setTravelPlans((prev) =>
        prev.map((plan) =>
          plan.id !== planId
            ? plan
            : { ...plan, checklist: [...plan.checklist, created] }
        )
      );
    } catch (err) {
      showToast(err instanceof Error ? `添加失败：${err.message}` : '添加待办失败');
    }
  };

  const handleAddItineraryDay = async (
    planId: string,
    title: string,
    activities: string[]
  ) => {
    try {
      const created = await travelApi.addItineraryDay(planId, title, activities);
      setTravelPlans((prev) =>
        prev.map((plan) =>
          plan.id !== planId
            ? plan
            : { ...plan, itinerary: [...plan.itinerary, created] }
        )
      );
      showToast('已新增一日行程安排');
    } catch (err) {
      showToast(err instanceof Error ? `新增失败：${err.message}` : '新增行程失败');
    }
  };

  const handleUpdatePlanStatus = async (planId: string, status: PlanStatus) => {
    try {
      const updated = await travelApi.updatePlanStatus(planId, status);
      setTravelPlans((prev) =>
        prev.map((plan) => (plan.id === planId ? updated : plan))
      );
    } catch (err) {
      showToast(err instanceof Error ? `更新失败：${err.message}` : '切换状态失败');
    }
  };

  const handleConvertToVisited = async (plan: TravelPlan) => {
    try {
      const converted = await travelApi.convertPlanToVisited(plan.id);
      setVisitedPlaces((prev) => [converted, ...prev]);
      setTravelPlans((prev) => prev.filter((p) => p.id !== plan.id));
      setSelectedRef({ kind: 'visited', id: converted.id });
      showToast(`恭喜圆梦！「${plan.city}」已点亮为已打卡足迹`);
    } catch (err) {
      showToast(err instanceof Error ? `转换失败：${err.message}` : '转为打卡失败');
    }
  };

  const handleExportJson = async () => {
    try {
      const data = await travelApi.exportBackup();
      const blob = new Blob([JSON.stringify(data, null, 2)], {
        type: 'application/json',
      });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `my-plan-step-backup-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      showToast('已导出数据库旅行手账 JSON 备份');
    } catch (err) {
      showToast(err instanceof Error ? `导出失败：${err.message}` : '导出失败');
    }
  };

  const handleImportJson = (file: File) => {
    const reader = new FileReader();
    reader.onload = async () => {
      try {
        const parsed = JSON.parse(String(reader.result)) as BackupPayload;
        const restored = await travelApi.importBackup(parsed);
        setProfile(restored.profile);
        setVisitedPlaces(restored.visitedPlaces);
        setTravelPlans(restored.travelPlans);
        showToast('备份数据已成功写入数据库并恢复');
      } catch (err) {
        showToast(
          err instanceof Error ? `导入失败：${err.message}` : 'JSON 格式不正确'
        );
      }
    };
    reader.readAsText(file);
  };

  const handleResetDemo = async () => {
    try {
      const data = await travelApi.resetDemo();
      setProfile(data.profile);
      setVisitedPlaces(data.visitedPlaces);
      setTravelPlans(data.travelPlans);
      showToast('已重置数据库为初始示例数据');
    } catch (err) {
      showToast(err instanceof Error ? `重置失败：${err.message}` : '重置失败');
    }
  };

  const saveProfileEdit = async () => {
    const nextName = draftName.trim() || profile.name;
    const nextTagline = draftTagline.trim() || profile.tagline;
    try {
      const updated = await travelApi.updateProfile({
        name: nextName,
        tagline: nextTagline,
      });
      setProfile(updated);
      setEditingProfile(false);
      showToast('个人手账名片已更新');
    } catch (err) {
      showToast(err instanceof Error ? `保存失败：${err.message}` : '更新名片失败');
    }
  };

  return (
    <div className="paper-grain min-h-screen bg-[#FAF8F4] text-[#1E2421]">
      <Navbar
        activeTab={activeTab}
        onTabChange={setActiveTab}
        onOpenAddModal={(mode) => {
          setEditingPlan(null);
          setAddModalMode(mode);
          setAddModalOpen(true);
        }}
        visitedCount={visitedPlaces.length}
        planCount={travelPlans.length}
        currentUser={currentUser}
        onLogout={() => void handleLogout()}
      />

      {/* 后端离线提示条 */}
      {backendOffline && (
        <div className="border-b border-[#E8C9A6] bg-[#FDF4E7] px-4 py-2.5 text-xs text-[#8C4D1E]">
          <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-2 sm:px-6 lg:px-8">
            <span className="inline-flex items-center gap-2">
              <WifiOff className="h-3.5 w-3.5 shrink-0" />
              暂未连接到后端接口（/api/my-plan-step），当前展示本地演示数据；请先启动 Go 后端与 MySQL。
            </span>
            <button
              onClick={() => void loadAllData()}
              className="inline-flex items-center gap-1 rounded-full bg-[#C85A32] px-3 py-1 text-[11px] font-medium text-white hover:bg-[#B24D28]"
            >
              <RefreshCw className="h-3 w-3" />
              重新连接
            </button>
          </div>
        </div>
      )}

      <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
        {authRequired ? (
          <div className="mx-auto flex min-h-[58vh] max-w-md flex-col items-center justify-center text-center">
            <div className="w-full rounded-3xl border border-[#E6DFD3] bg-white/95 p-8 shadow-[0_20px_50px_-28px_rgba(30,36,33,0.28)]">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-[#2F5D50]/12 text-[#2F5D50]">
                <Lock className="h-6 w-6" />
              </div>
              <h2 className="mt-4 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                请先登录以访问你的旅行手账
              </h2>
              <p className="mt-2 text-sm leading-relaxed text-[#6B746F]">
                步履印记已接入 Guard-Dog SSO 统一认证中心，每个账号的足迹地图、旅行计划与个人名片均独立加密隔离保存。
              </p>
              <div className="mt-6 flex flex-col gap-2.5">
                <button
                  type="button"
                  onClick={() => redirectToSSOLogin(authRequired.loginUrl)}
                  className="inline-flex w-full items-center justify-center gap-2 rounded-full bg-[#2F5D50] px-5 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-[#244A3F]"
                >
                  <LogIn className="h-4 w-4" />
                  前往 SSO 统一认证登录
                </button>
                <button
                  type="button"
                  onClick={() => void loadAllData()}
                  className="inline-flex w-full items-center justify-center gap-1.5 rounded-full border border-[#DFD7CA] bg-[#FAF8F4] px-5 py-2 text-xs font-medium text-[#5A635E] transition hover:border-[#2F5D50]/40 hover:text-[#1E2421]"
                >
                  <RefreshCw className="h-3.5 w-3.5" />
                  已完成登录？刷新状态
                </button>
              </div>
            </div>
          </div>
        ) : loading && visitedPlaces.length === 0 ? (
          <div className="flex min-h-[45vh] flex-col items-center justify-center gap-3 text-sm text-[#6B746F]">
            <Compass className="h-8 w-8 animate-spin text-[#2F5D50]" />
            <span>正在翻开你的旅行地图册...</span>
          </div>
        ) : (
          <>
            {/* ============== TAB 1: 足迹总览 ============== */}
            {activeTab === 'explore' && (
              <div className="space-y-9">
                {/* 杂志风头部名片 + 4项统计 */}
                <section className="grid grid-cols-1 items-end gap-6 lg:grid-cols-12">
                  <div className="lg:col-span-7">
                    <div className="inline-flex items-center gap-2 rounded-full border border-[#E4DDD0] bg-white px-3 py-1 text-[11px] font-medium text-[#5C6560]">
                      <span className="h-2 w-2 rounded-full bg-[#2F5D50]" />
                      常驻出发地：{profile.homeCity} · 个人旅行地图册
                    </div>

                    {editingProfile ? (
                      <div className="mt-3 space-y-2.5 rounded-2xl border border-[#DFD7CA] bg-white p-4">
                        <input
                          value={draftName}
                          onChange={(e) => setDraftName(e.target.value)}
                          className="w-full rounded-xl border border-[#E4DDD0] px-3 py-1.5 font-serif-editorial text-xl font-bold outline-none focus:border-[#2F5D50]"
                        />
                        <input
                          value={draftTagline}
                          onChange={(e) => setDraftTagline(e.target.value)}
                          className="w-full rounded-xl border border-[#E4DDD0] px-3 py-1.5 text-sm text-[#5C6560] outline-none focus:border-[#2F5D50]"
                        />
                        <div className="flex justify-end gap-2">
                          <button
                            onClick={() => setEditingProfile(false)}
                            className="rounded-full px-3 py-1 text-xs text-[#6B746F]"
                          >
                            取消
                          </button>
                          <button
                            onClick={() => void saveProfileEdit()}
                            className="inline-flex items-center gap-1 rounded-full bg-[#2F5D50] px-3.5 py-1 text-xs font-medium text-white"
                          >
                            <Check className="h-3.5 w-3.5" /> 保存
                          </button>
                        </div>
                      </div>
                    ) : (
                      <div className="group mt-3">
                        <div className="flex items-center gap-2.5">
                          <h1 className="font-serif-editorial text-3xl font-bold tracking-tight text-[#1E2421] sm:text-4xl">
                            {profile.name}
                          </h1>
                          <button
                            onClick={() => {
                              setDraftName(profile.name);
                              setDraftTagline(profile.tagline);
                              setEditingProfile(true);
                            }}
                            title="自定义标题与签名"
                            className="rounded-full p-1.5 text-[#8C948F] opacity-70 transition hover:bg-[#EFEAE0] hover:text-[#1E2421] hover:opacity-100"
                          >
                            <Edit3 className="h-4 w-4" />
                          </button>
                        </div>
                        <p className="mt-2 max-w-2xl text-sm leading-relaxed text-[#5C6560] sm:text-base">
                          {profile.tagline}
                        </p>
                      </div>
                    )}
                  </div>

                  {/* 右侧统计指标网格 */}
                  <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:col-span-5 lg:grid-cols-2">
                    <button
                      onClick={() => setActiveTab('visited')}
                      className="rounded-2xl border border-[#E8E1D5] bg-white p-4 text-left transition hover:border-[#2F5D50]/50"
                    >
                      <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
                        <span>打卡城市</span>
                        <MapPin className="h-3.5 w-3.5 text-[#2F5D50]" />
                      </div>
                      <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                        {summaryStats.cities}
                      </div>
                    </button>

                    <button
                      onClick={() => setActiveTab('insights')}
                      className="rounded-2xl border border-[#E8E1D5] bg-white p-4 text-left transition hover:border-[#2F5D50]/50"
                    >
                      <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
                        <span>点亮国家/地区</span>
                        <Globe2 className="h-3.5 w-3.5 text-[#3B6E8C]" />
                      </div>
                      <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                        {summaryStats.countries}
                      </div>
                    </button>

                    <button
                      onClick={() => setActiveTab('insights')}
                      className="rounded-2xl border border-[#E8E1D5] bg-white p-4 text-left transition hover:border-[#2F5D50]/50"
                    >
                      <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
                        <span>累计在路上</span>
                        <Calendar className="h-3.5 w-3.5 text-[#C98F2C]" />
                      </div>
                      <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                        {summaryStats.totalDays}
                        <span className="ml-1 text-xs font-normal text-[#8C948F]">天</span>
                      </div>
                    </button>

                    <button
                      onClick={() => setActiveTab('plans')}
                      className="rounded-2xl border border-[#E8E1D5] bg-white p-4 text-left transition hover:border-[#C85A32]/50"
                    >
                      <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
                        <span>待出发计划</span>
                        <PlaneTakeoff className="h-3.5 w-3.5 text-[#C85A32]" />
                      </div>
                      <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#C85A32]">
                        {summaryStats.plans}
                      </div>
                    </button>
                  </div>
                </section>

                {/* 交互式足迹世界地图 */}
                <WorldFootprintMap
                  visitedPlaces={visitedPlaces}
                  travelPlans={travelPlans}
                  profile={profile}
                  onSelectVisited={(p) => setSelectedRef({ kind: 'visited', id: p.id })}
                  onSelectPlan={(p) => setSelectedRef({ kind: 'plan', id: p.id })}
                />

                {/* 最近打卡回忆 */}
                <section className="space-y-5">
                  <div className="flex items-end justify-between gap-4">
                    <div>
                      <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#2F5D50]">
                        RECENT MEMORIES
                      </span>
                      <h2 className="mt-1 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                        最近走过的地方
                      </h2>
                    </div>
                    <button
                      onClick={() => setActiveTab('visited')}
                      className="text-xs font-semibold text-[#C85A32] hover:underline"
                    >
                      查看全部 {visitedPlaces.length} 个足迹 →
                    </button>
                  </div>

                  <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
                    {sortedVisited.slice(0, 3).map((place) => (
                      <PlaceCard
                        key={place.id}
                        place={place}
                        onClick={() => setSelectedRef({ kind: 'visited', id: place.id })}
                      />
                    ))}
                  </div>
                </section>

                {/* 下一站旅行计划预览 */}
                <section className="space-y-5">
                  <div className="flex items-end justify-between gap-4">
                    <div>
                      <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#C85A32]">
                        NEXT HORIZONS
                      </span>
                      <h2 className="mt-1 font-serif-editorial text-2xl font-bold text-[#1E2421]">
                        下一站 · 旅行计划
                      </h2>
                    </div>
                    <button
                      onClick={() => setActiveTab('plans')}
                      className="text-xs font-semibold text-[#2F5D50] hover:underline"
                    >
                      管理全部 {travelPlans.length} 个计划 →
                    </button>
                  </div>

                  <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
                    {travelPlans.slice(0, 2).map((plan) => {
                      const done = plan.checklist.filter((c) => c.done).length;
                      const total = plan.checklist.length;
                      return (
                        <div
                          key={plan.id}
                          onClick={() => setSelectedRef({ kind: 'plan', id: plan.id })}
                          className="group flex cursor-pointer flex-col overflow-hidden rounded-3xl border border-[#E8E1D5] bg-white shadow-sm transition hover:-translate-y-0.5 hover:border-[#D4C7B3] sm:flex-row"
                        >
                          <div className="relative h-44 w-full shrink-0 sm:h-auto sm:w-44">
                            <SmartImage
                              src={plan.coverImage}
                              alt={plan.title}
                              fallbackGradient={plan.fallbackGradient}
                              artworkTheme={plan.artworkTheme}
                              className="h-full w-full transition-transform duration-500 group-hover:scale-105"
                            />
                            <span className="absolute left-3 top-3 rounded-full bg-[#C85A32] px-2.5 py-0.5 text-[10px] font-semibold text-white">
                              {plan.targetSeason}
                            </span>
                          </div>
                          <div className="flex flex-1 flex-col justify-between p-5">
                            <div>
                              <div className="text-xs text-[#7A837E]">
                                {plan.city} · {plan.country} · 预计 {plan.estimatedDays} 天
                              </div>
                              <h3 className="mt-1 font-serif-editorial text-lg font-bold text-[#1E2421] group-hover:text-[#C85A32]">
                                {plan.title}
                              </h3>
                              <p className="mt-1.5 line-clamp-2 text-xs leading-relaxed text-[#5C6560]">
                                {plan.notes}
                              </p>
                            </div>

                            <div className="mt-4 flex items-center justify-between text-xs">
                              <span className="text-[#2F5D50]">
                                准备进度：{done}/{total} 项
                              </span>
                              <span className="font-medium text-[#1E2421]">
                                查看行程 →
                              </span>
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </section>
              </div>
            )}

            {/* ============== TAB 2: 去过的地方 ============== */}
            {activeTab === 'visited' && (
              <div className="space-y-6">
                <div className="flex flex-wrap items-end justify-between gap-4">
                  <div>
                    <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#2F5D50]">
                      FOOTPRINTS ARCHIVE
                    </span>
                    <h1 className="mt-1 font-serif-editorial text-3xl font-bold text-[#1E2421]">
                      我去过的地方
                    </h1>
                    <p className="mt-1 text-sm text-[#6B746F]">
                      共记录 {visitedPlaces.length} 座城市、{summaryStats.totalDays} 天旅途回忆
                    </p>
                  </div>

                  <div className="flex items-center gap-1 rounded-full border border-[#E4DDD0] bg-white p-1">
                    <button
                      onClick={() => setVisitedViewMode('grid')}
                      className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-medium transition ${
                        visitedViewMode === 'grid'
                          ? 'bg-[#1E2421] text-white'
                          : 'text-[#5C6560] hover:text-[#1E2421]'
                      }`}
                    >
                      <LayoutGrid className="h-3.5 w-3.5" />
                      画报网格
                    </button>
                    <button
                      onClick={() => setVisitedViewMode('timeline')}
                      className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-medium transition ${
                        visitedViewMode === 'timeline'
                          ? 'bg-[#1E2421] text-white'
                          : 'text-[#5C6560] hover:text-[#1E2421]'
                      }`}
                    >
                      <ListTree className="h-3.5 w-3.5" />
                      年份时间轴
                    </button>
                  </div>
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E8E1D5] bg-white p-3.5">
                  <div className="relative min-w-[220px] flex-1">
                    <Search className="pointer-events-none absolute left-3.5 top-2.5 h-4 w-4 text-[#8C948F]" />
                    <input
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      placeholder="搜索城市、国家、标签或记忆片段..."
                      className="w-full rounded-full bg-[#FAF8F4] py-2 pl-10 pr-4 text-xs text-[#1E2421] outline-none ring-1 ring-[#EAE3D7] focus:ring-[#2F5D50]"
                    />
                  </div>

                  <div className="flex flex-wrap items-center gap-1.5">
                    {(
                      ['全部', '亚洲', '欧洲', '北美洲', '大洋洲', '非洲', '南美洲'] as const
                    ).map((c) => (
                      <button
                        key={c}
                        onClick={() => setContinentFilter(c)}
                        className={`rounded-full px-3 py-1.5 text-xs font-medium transition ${
                          continentFilter === c
                            ? 'bg-[#2F5D50] text-white'
                            : 'bg-[#F5F1E9] text-[#5C6560] hover:bg-[#EAE3D7]'
                        }`}
                      >
                        {c}
                      </button>
                    ))}
                  </div>
                </div>

                {filteredVisited.length === 0 ? (
                  <div className="flex flex-col items-center justify-center rounded-3xl border border-dashed border-[#D8CEBE] bg-white/70 py-16 text-center">
                    <Compass className="h-10 w-10 text-[#9FA7A2]" />
                    <p className="mt-3 font-serif-editorial text-lg font-semibold text-[#1E2421]">
                      没有找到匹配的足迹记录
                    </p>
                    <p className="mt-1 text-xs text-[#6B746F]">
                      试试清除筛选条件，或者记录一座你刚去过的新城市。
                    </p>
                  </div>
                ) : visitedViewMode === 'grid' ? (
                  <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
                    {filteredVisited.map((place) => (
                      <PlaceCard
                        key={place.id}
                        place={place}
                        onClick={() => setSelectedRef({ kind: 'visited', id: place.id })}
                      />
                    ))}
                  </div>
                ) : (
                  <div className="space-y-10">
                    {timelineGroups.map(([year, places]) => (
                      <div key={year} className="relative">
                        <div className="sticky top-20 z-10 mb-4 inline-flex items-center gap-2 rounded-full bg-[#1E2421] px-4 py-1.5 font-serif-editorial text-sm font-bold text-white shadow-sm">
                          <span>{year} 年</span>
                          <span className="text-xs font-normal text-white/70">
                            · {places.length} 段旅程
                          </span>
                        </div>

                        <div className="ml-4 space-y-5 border-l-2 border-[#E2DACD] pl-6">
                          {places.map((place) => (
                            <div
                              key={place.id}
                              onClick={() =>
                                setSelectedRef({ kind: 'visited', id: place.id })
                              }
                              className="group relative flex cursor-pointer flex-col overflow-hidden rounded-3xl border border-[#E8E1D5] bg-white transition hover:border-[#2F5D50]/50 hover:shadow-md sm:flex-row"
                            >
                              <span className="absolute -left-[33px] top-7 h-3.5 w-3.5 rounded-full border-2 border-[#FAF8F4] bg-[#2F5D50]" />

                              <div className="h-40 w-full shrink-0 sm:h-auto sm:w-52">
                                <SmartImage
                                  src={place.coverImage}
                                  alt={place.city}
                                  fallbackGradient={place.fallbackGradient}
                                  artworkTheme={place.artworkTheme}
                                  className="h-full w-full transition-transform duration-500 group-hover:scale-105"
                                />
                              </div>

                              <div className="flex flex-1 flex-col justify-between p-5">
                                <div>
                                  <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[#7A837E]">
                                    <span>
                                      {place.startDate} ~ {place.endDate}（{place.days} 天）
                                    </span>
                                    <span className="inline-flex items-center gap-0.5 text-[#C98F2C]">
                                      <Star className="h-3.5 w-3.5 fill-[#C98F2C]" />
                                      {place.rating}.0
                                    </span>
                                  </div>
                                  <h3 className="mt-1 font-serif-editorial text-xl font-bold text-[#1E2421]">
                                    {place.city}
                                    <span className="ml-2 text-xs font-normal text-[#7A837E]">
                                      {place.country} · {place.companions}
                                    </span>
                                  </h3>
                                  <p className="mt-2 text-sm leading-relaxed text-[#525B56]">
                                    {place.summary}
                                  </p>
                                </div>

                                <div className="mt-3 flex flex-wrap gap-1.5">
                                  {place.tags.map((t) => (
                                    <span
                                      key={t}
                                      className="rounded-full bg-[#F5F1E9] px-2.5 py-0.5 text-[11px] text-[#5C6560]"
                                    >
                                      #{t}
                                    </span>
                                  ))}
                                </div>
                              </div>
                            </div>
                          ))}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}

            {/* ============== TAB 3: 旅行计划 ============== */}
            {activeTab === 'plans' && (
              <div className="space-y-6">
                <div>
                  <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#C85A32]">
                    JOURNEY PLANNER
                  </span>
                  <h1 className="mt-1 font-serif-editorial text-3xl font-bold text-[#1E2421]">
                    我的旅行计划
                  </h1>
                  <p className="mt-1 text-sm text-[#6B746F]">
                    把想去的地方按阶段规划，出发前逐项打勾，归来后一键点亮足迹地图。
                  </p>
                </div>

                <PlanBoard
                  plans={travelPlans}
                  onSelectPlan={(plan) => setSelectedRef({ kind: 'plan', id: plan.id })}
                  onEditPlan={(plan) => {
                    setEditingPlan(plan);
                    setAddModalMode('plan');
                    setAddModalOpen(true);
                  }}
                  onToggleChecklist={(planId, itemId) =>
                    void handleToggleChecklist(planId, itemId)
                  }
                  onConvertToVisited={(plan) => void handleConvertToVisited(plan)}
                  onOpenAddPlan={() => {
                    setEditingPlan(null);
                    setAddModalMode('plan');
                    setAddModalOpen(true);
                  }}
                />
              </div>
            )}

            {/* ============== TAB 4: 旅行报告与数据 ============== */}
            {activeTab === 'insights' && (
              <div className="space-y-6">
                <div>
                  <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#3B6E8C]">
                    TRAVEL INSIGHTS
                  </span>
                  <h1 className="mt-1 font-serif-editorial text-3xl font-bold text-[#1E2421]">
                    旅行年度报告与数据管理
                  </h1>
                  <p className="mt-1 text-sm text-[#6B746F]">
                    回顾你的步履数据、解锁成就徽章，或导出数据库 JSON 快照备份。
                  </p>
                </div>

                <InsightsView
                  visitedPlaces={visitedPlaces}
                  travelPlans={travelPlans}
                  profile={profile}
                  onExportJson={() => void handleExportJson()}
                  onImportJson={handleImportJson}
                  onResetDemo={() => void handleResetDemo()}
                />
              </div>
            )}
          </>
        )}
      </main>

      {/* 页脚 */}
      <footer className="mt-16 border-t border-[#E8E1D5] bg-[#FAF8F4]/80 py-8 text-center text-xs text-[#858E89]">
        <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-2.5 px-4 sm:flex-row sm:px-6 lg:px-8">
          <div className="flex items-center gap-2">
            <Sparkles className="h-3.5 w-3.5 text-[#C85A32]" />
            <span>步履印记 · MyPlanStep — 个人旅行打卡与行程规划手账</span>
          </div>
          <div className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1">
            <span>{backendOffline ? '当前处于离线演示模式' : '数据已实时同步至云端数据库'}</span>
            <span className="hidden text-[#D6CEC0] sm:inline">|</span>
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

      {/* 右侧手账详情抽屉 */}
      <DetailDrawer
        selected={selectedItem}
        onClose={() => setSelectedRef(null)}
        onDeleteVisited={(id) => void handleDeleteVisited(id)}
        onDeletePlan={(id) => void handleDeletePlan(id)}
        onToggleChecklist={(planId, itemId) =>
          void handleToggleChecklist(planId, itemId)
        }
        onAddChecklistItem={(planId, text) => void handleAddChecklistItem(planId, text)}
        onAddItineraryDay={(planId, title, acts) =>
          void handleAddItineraryDay(planId, title, acts)
        }
        onUpdatePlanStatus={(planId, status) =>
          void handleUpdatePlanStatus(planId, status)
        }
        onConvertToVisited={(plan) => void handleConvertToVisited(plan)}
      />

      {/* 新增足迹 / 新建或更新计划弹窗 */}
      <AddEntryModal
        isOpen={addModalOpen}
        initialMode={addModalMode}
        editingPlan={editingPlan}
        onClose={() => {
          setAddModalOpen(false);
          setEditingPlan(null);
        }}
        onAddVisited={handleAddVisited}
        onAddPlan={handleAddPlan}
        onUpdatePlan={handleUpdatePlan}
      />

      {/* Toast 轻提示 */}
      {toast && (
        <div className="fixed bottom-6 left-1/2 z-[60] -translate-x-1/2 rounded-full bg-[#1E2421] px-5 py-2.5 text-xs font-medium text-white shadow-xl">
          {toast}
        </div>
      )}
    </div>
  );
}

const INITIAL_VISITED_PLANS_FALLBACK_VISITED = INITIAL_VISITED_PLACES;

export default App;
