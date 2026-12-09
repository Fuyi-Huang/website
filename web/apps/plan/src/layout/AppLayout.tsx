import { Outlet } from 'react-router-dom';
import { RefreshCw, Sparkles, WifiOff } from 'lucide-react';
import { RequireAuth } from '@website/auth';
import { PageLoading, SiteFooter } from '@website/ui';
import { AddEntryModal } from '../components/AddEntryModal';
import { DetailDrawer } from '../components/DetailDrawer';
import { Navbar } from '../components/Navbar';
import { useTravelData } from '../state/TravelDataContext';

export function AppLayout() {
  const data = useTravelData();
  const { entryModal, selectedItem, backendOffline } = data;

  return (
    <div className="paper-grain min-h-screen bg-[#FAF8F4] text-[#1E2421]">
      <Navbar
        onOpenAddModal={(mode) => data.openEntryModal(mode)}
        visitedCount={data.visitedPlaces.length}
        planCount={data.travelPlans.length}
      />

      {backendOffline && (
        <div className="border-b border-[#E8C9A6] bg-[#FDF4E7] px-4 py-2.5 text-xs text-[#8C4D1E]">
          <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-2 sm:px-6 lg:px-8">
            <span className="inline-flex items-center gap-2">
              <WifiOff className="h-3.5 w-3.5 shrink-0" />
              暂未连接到后端接口（/api/my-plan-step），当前展示本地演示数据；请先启动 Go 后端与 MySQL。
            </span>
            <button
              onClick={() => void data.reload()}
              className="inline-flex items-center gap-1 rounded-full bg-[#C85A32] px-3 py-1 text-[11px] font-medium text-white hover:bg-[#B24D28]"
            >
              <RefreshCw className="h-3 w-3" />
              重新连接
            </button>
          </div>
        </div>
      )}

      <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
        <RequireAuth
          onError="render"
          loadingText="正在翻开你的旅行地图册..."
          title="请先登录以访问你的旅行手账"
          description="步履印记已接入 Guard-Dog SSO 统一认证中心，每个账号的足迹地图、旅行计划与个人名片均独立隔离保存。"
        >
          {data.loading && data.visitedPlaces.length === 0 ? (
            <PageLoading text="正在翻开你的旅行地图册..." />
          ) : (
            <Outlet />
          )}
        </RequireAuth>
      </main>

      <SiteFooter extra={<span>{backendOffline ? '当前处于离线演示模式' : '数据已实时同步至云端数据库'}</span>}>
        <Sparkles className="h-3.5 w-3.5 text-[#C85A32]" />
        <span>步履印记 · MyPlanStep — 个人旅行打卡与行程规划手账</span>
      </SiteFooter>

      <DetailDrawer
        selected={selectedItem}
        onClose={data.clearSelection}
        onDeleteVisited={(id) => void data.deleteVisited(id)}
        onDeletePlan={(id) => void data.deletePlan(id)}
        onToggleChecklist={(planId, itemId) => void data.toggleChecklist(planId, itemId)}
        onAddChecklistItem={(planId, text) => void data.addChecklistItem(planId, text)}
        onAddItineraryDay={(planId, title, acts) => void data.addItineraryDay(planId, title, acts)}
        onUpdatePlanStatus={(planId, status) => void data.updatePlanStatus(planId, status)}
        onConvertToVisited={(plan) => void data.convertToVisited(plan)}
      />

      <AddEntryModal
        isOpen={entryModal.open}
        initialMode={entryModal.mode}
        editingPlan={entryModal.editingPlan}
        onClose={data.closeEntryModal}
        onAddVisited={data.addVisited}
        onAddPlan={data.addPlan}
        onUpdatePlan={data.updatePlan}
      />
    </div>
  );
}
