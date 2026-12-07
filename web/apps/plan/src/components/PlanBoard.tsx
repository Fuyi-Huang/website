import React, { useMemo, useState } from 'react';
import {
  CalendarClock,
  CheckCircle2,
  Circle,
  Clock,
  Compass,
  MapPin,
  Pencil,
  PlaneTakeoff,
  Plus,
  Sparkles,
  Wallet,
} from 'lucide-react';
import { PlanStatus, TravelPlan } from '../types/travel';
import { SmartImage } from './SmartImage';

interface PlanBoardProps {
  plans: TravelPlan[];
  onSelectPlan: (plan: TravelPlan) => void;
  onEditPlan: (plan: TravelPlan) => void;
  onToggleChecklist: (planId: string, itemId: string) => void;
  onConvertToVisited: (plan: TravelPlan) => void;
  onOpenAddPlan: () => void;
}

const STATUS_META: Record<
  PlanStatus,
  { label: string; badgeClass: string; desc: string }
> = {
  upcoming: {
    label: '即将出发',
    badgeClass: 'bg-[#C85A32] text-white',
    desc: '已定下大致日期，正在收尾机酒与行前清单',
  },
  planning: {
    label: '路线筹备中',
    badgeClass: 'bg-[#C98F2C] text-white',
    desc: '正在细化行程天数、签证与交通方案',
  },
  wishlist: {
    label: '心愿清单',
    badgeClass: 'bg-[#3B6E8C] text-white',
    desc: '列在人生地图上的向往之地，等待合适季节出发',
  },
};

function getDaysUntil(dateStr?: string): number | null {
  if (!dateStr) return null;
  const target = new Date(`${dateStr}T00:00:00`);
  const now = new Date();
  now.setHours(0, 0, 0, 0);
  const diff = Math.ceil((target.getTime() - now.getTime()) / (1000 * 60 * 60 * 24));
  return diff;
}

export const PlanBoard: React.FC<PlanBoardProps> = ({
  plans,
  onSelectPlan,
  onEditPlan,
  onToggleChecklist,
  onConvertToVisited,
  onOpenAddPlan,
}) => {
  const [statusFilter, setStatusFilter] = useState<'all' | PlanStatus>('all');

  const nextTrip = useMemo(() => {
    const withDate = plans
      .filter((p) => p.targetDate)
      .sort((a, b) => (a.targetDate! > b.targetDate! ? 1 : -1));
    return withDate[0] ?? plans[0] ?? null;
  }, [plans]);

  const filteredPlans = useMemo(() => {
    if (statusFilter === 'all') return plans;
    return plans.filter((p) => p.status === statusFilter);
  }, [plans, statusFilter]);

  const countdownDays = nextTrip ? getDaysUntil(nextTrip.targetDate) : null;

  return (
    <div className="space-y-8">
      {/* 下一站倒计时高亮横幅 */}
      {nextTrip && (
        <div className="relative overflow-hidden rounded-3xl border border-[#E6DFD3] bg-[#1E2421] text-white shadow-[0_18px_45px_-24px_rgba(30,36,33,0.55)]">
          <div className="grid grid-cols-1 lg:grid-cols-12">
            <div className="relative h-56 lg:col-span-5 lg:h-auto">
              <SmartImage
                src={nextTrip.coverImage}
                alt={nextTrip.title}
                fallbackGradient={nextTrip.fallbackGradient}
                artworkTheme={nextTrip.artworkTheme}
                className="h-full w-full"
              />
              <div className="absolute inset-0 bg-gradient-to-r from-black/20 via-transparent to-[#1E2421] hidden lg:block" />
              <div className="absolute inset-0 bg-gradient-to-t from-[#1E2421] via-transparent to-transparent lg:hidden" />
            </div>

            <div className="flex flex-col justify-between p-6 sm:p-8 lg:col-span-7">
              <div>
                <div className="flex flex-wrap items-center gap-2.5">
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-[#C85A32] px-3 py-1 text-xs font-medium text-white">
                    <PlaneTakeoff className="h-3.5 w-3.5" />
                    下一站重点计划
                  </span>
                  <span className="inline-flex items-center gap-1 rounded-full bg-white/10 px-3 py-1 text-xs text-white/85">
                    <CalendarClock className="h-3.5 w-3.5" />
                    {nextTrip.targetDate ? nextTrip.targetDate : nextTrip.targetSeason}
                  </span>
                </div>

                <h2 className="mt-4 font-serif-editorial text-2xl font-bold tracking-tight sm:text-3xl">
                  {nextTrip.title}
                </h2>
                <p className="mt-2.5 text-sm leading-relaxed text-white/75">
                  {nextTrip.notes}
                </p>
              </div>

              <div className="mt-6 flex flex-wrap items-end justify-between gap-4 border-t border-white/12 pt-5">
                <div className="flex flex-wrap gap-6">
                  {countdownDays !== null && (
                    <div>
                      <div className="text-[11px] uppercase tracking-wider text-white/55">
                        距离出发
                      </div>
                      <div className="mt-0.5 font-serif-editorial text-2xl font-bold text-[#F3C979]">
                        {countdownDays > 0 ? `${countdownDays} 天` : '随时启程'}
                      </div>
                    </div>
                  )}
                  <div>
                    <div className="text-[11px] uppercase tracking-wider text-white/55">
                      计划天数
                    </div>
                    <div className="mt-0.5 font-serif-editorial text-2xl font-bold">
                      {nextTrip.estimatedDays} 天
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] uppercase tracking-wider text-white/55">
                      预计预算
                    </div>
                    <div className="mt-0.5 font-serif-editorial text-2xl font-bold">
                      ¥{nextTrip.estimatedBudget.toLocaleString()}
                    </div>
                  </div>
                </div>

                <button
                  onClick={() => onSelectPlan(nextTrip)}
                  className="inline-flex items-center gap-1.5 rounded-full bg-white px-5 py-2.5 text-xs font-semibold text-[#1E2421] transition hover:bg-[#F2EDE4]"
                >
                  管理行程与清单 →
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* 筛选栏 + 新建计划按钮 */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          {(
            [
              { id: 'all', label: `全部计划 (${plans.length})` },
              {
                id: 'upcoming',
                label: `即将出发 (${plans.filter((p) => p.status === 'upcoming').length})`,
              },
              {
                id: 'planning',
                label: `路线筹备中 (${plans.filter((p) => p.status === 'planning').length})`,
              },
              {
                id: 'wishlist',
                label: `心愿清单 (${plans.filter((p) => p.status === 'wishlist').length})`,
              },
            ] as const
          ).map((tab) => (
            <button
              key={tab.id}
              onClick={() => setStatusFilter(tab.id)}
              className={`rounded-full px-4 py-2 text-xs font-medium transition ${
                statusFilter === tab.id
                  ? 'bg-[#1E2421] text-white'
                  : 'border border-[#E5DDD0] bg-white text-[#5C6560] hover:border-[#C85A32]/40 hover:text-[#1E2421]'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </div>

        <button
          onClick={onOpenAddPlan}
          className="inline-flex items-center gap-1.5 rounded-full bg-[#2F5D50] px-4 py-2 text-xs font-medium text-white shadow-sm transition hover:bg-[#244A3F]"
        >
          <Plus className="h-3.5 w-3.5" />
          添加新旅行计划
        </button>
      </div>

      {/* 计划卡片网格 */}
      {filteredPlans.length === 0 ? (
        <div className="flex flex-col items-center justify-center rounded-3xl border border-dashed border-[#D8CEBE] bg-white/70 py-16 text-center">
          <Compass className="h-10 w-10 text-[#A2ABA6]" />
          <p className="mt-3 font-serif-editorial text-lg font-semibold text-[#1E2421]">
            当前分类下还没有旅行计划
          </p>
          <p className="mt-1 text-sm text-[#6B746F]">
            把下一个想去的地方写进清单，梦想就有了出发的坐标。
          </p>
          <button
            onClick={onOpenAddPlan}
            className="mt-5 inline-flex items-center gap-1.5 rounded-full bg-[#C85A32] px-5 py-2.5 text-xs font-medium text-white hover:bg-[#B24D28]"
          >
            <Sparkles className="h-3.5 w-3.5" />
            创建我的旅行计划
          </button>
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
          {filteredPlans.map((plan) => {
            const doneCount = plan.checklist.filter((c) => c.done).length;
            const totalCount = plan.checklist.length;
            const progress = totalCount > 0 ? Math.round((doneCount / totalCount) * 100) : 0;
            const meta = STATUS_META[plan.status];

            return (
              <div
                key={plan.id}
                className="flex flex-col overflow-hidden rounded-3xl border border-[#E8E1D5] bg-white shadow-[0_10px_28px_-22px_rgba(30,36,33,0.28)] transition hover:border-[#D4C7B3]"
              >
                {/* 头部图 */}
                <div
                  onClick={() => onSelectPlan(plan)}
                  className="relative h-44 cursor-pointer overflow-hidden"
                >
                  <SmartImage
                    src={plan.coverImage}
                    alt={plan.title}
                    fallbackGradient={plan.fallbackGradient}
                    artworkTheme={plan.artworkTheme}
                    className="h-full w-full transition-transform duration-700 hover:scale-105"
                  />
                  <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-black/70 via-black/15 to-transparent" />

                  <div className="absolute left-4 top-4 flex items-center gap-2">
                    <span
                      className={`rounded-full px-3 py-1 text-[11px] font-medium shadow-sm ${meta.badgeClass}`}
                    >
                      {meta.label}
                    </span>
                    <span className="rounded-full bg-white/90 px-2.5 py-1 text-[11px] font-medium text-[#1E2421] backdrop-blur-md">
                      {plan.targetSeason}
                    </span>
                  </div>

                  <div className="absolute bottom-3.5 left-4 right-4 text-white">
                    <div className="flex items-center gap-1.5 text-xs text-white/85">
                      <MapPin className="h-3.5 w-3.5" />
                      {plan.city} · {plan.country}
                    </div>
                    <h3 className="mt-1 font-serif-editorial text-xl font-bold leading-snug">
                      {plan.title}
                    </h3>
                  </div>
                </div>

                {/* 主体信息 */}
                <div className="flex flex-1 flex-col justify-between p-5">
                  <div>
                    <div className="flex flex-wrap items-center gap-4 text-xs text-[#5E6762]">
                      <span className="inline-flex items-center gap-1">
                        <Clock className="h-3.5 w-3.5 text-[#2F5D50]" />
                        预计 {plan.estimatedDays} 天
                      </span>
                      <span className="inline-flex items-center gap-1">
                        <Wallet className="h-3.5 w-3.5 text-[#C85A32]" />
                        预算 ¥{plan.estimatedBudget.toLocaleString()}
                      </span>
                      <span className="inline-flex items-center gap-1">
                        <Compass className="h-3.5 w-3.5 text-[#3B6E8C]" />
                        已规划 {plan.itinerary.length} 天行程
                      </span>
                    </div>

                    <p className="mt-3 text-sm leading-relaxed text-[#525B56]">
                      {plan.notes}
                    </p>

                    {/* 行前准备清单（可直接勾选） */}
                    <div className="mt-4 rounded-2xl bg-[#FAF8F4] p-4">
                      <div className="flex items-center justify-between text-xs">
                        <span className="font-semibold text-[#1E2421]">
                          行前准备清单
                        </span>
                        <span className="font-medium text-[#2F5D50]">
                          {doneCount}/{totalCount} ({progress}%)
                        </span>
                      </div>
                      <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-[#E8E1D5]">
                        <div
                          className="h-full rounded-full bg-[#2F5D50] transition-all duration-300"
                          style={{ width: `${progress}%` }}
                        />
                      </div>

                      <ul className="mt-3 space-y-2">
                        {plan.checklist.slice(0, 4).map((item) => (
                          <li key={item.id}>
                            <button
                              onClick={() => onToggleChecklist(plan.id, item.id)}
                              className="flex w-full items-start gap-2 text-left text-xs transition hover:text-[#1E2421]"
                            >
                              {item.done ? (
                                <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[#2F5D50]" />
                              ) : (
                                <Circle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-[#A4ACA7]" />
                              )}
                              <span
                                className={
                                  item.done
                                    ? 'text-[#8C948F] line-through'
                                    : 'text-[#3D4641]'
                                }
                              >
                                {item.text}
                              </span>
                            </button>
                          </li>
                        ))}
                      </ul>
                    </div>
                  </div>

                  {/* 底部操作栏 */}
                  <div className="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-[#F0EAE0] pt-4">
                    <button
                      onClick={() => onSelectPlan(plan)}
                      className="text-xs font-semibold text-[#1E2421] underline decoration-[#D4C7B3] underline-offset-4 transition hover:text-[#C85A32] hover:decoration-[#C85A32]"
                    >
                      查看完整行程 ({plan.itinerary.length} 天)
                    </button>

                    <div className="flex flex-wrap items-center gap-2">
                      <button
                        onClick={() => onEditPlan(plan)}
                        className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DDD0] bg-[#FAF8F4] px-3.5 py-1.5 text-xs font-medium text-[#4C5550] transition hover:border-[#C85A32]/50 hover:bg-[#FDF6F0] hover:text-[#C85A32]"
                      >
                        <Pencil className="h-3.5 w-3.5" />
                        更新计划
                      </button>

                      <button
                        onClick={() => onConvertToVisited(plan)}
                        className="inline-flex items-center gap-1.5 rounded-full bg-[#2F5D50]/10 px-3.5 py-1.5 text-xs font-medium text-[#2F5D50] transition hover:bg-[#2F5D50] hover:text-white"
                      >
                        <CheckCircle2 className="h-3.5 w-3.5" />
                        完成旅行 · 转为打卡
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};
