import React, { useState } from 'react';
import {
  Calendar,
  CheckCircle2,
  Circle,
  Clock,
  Compass,
  MapPin,
  Plus,
  Sparkles,
  Star,
  Trash2,
  Users,
  Utensils,
  Wallet,
  X,
} from 'lucide-react';
import { PlanStatus, TravelPlan, VisitedPlace } from '../types/travel';
import { SmartImage } from './SmartImage';

type SelectedItem =
  | { kind: 'visited'; data: VisitedPlace }
  | { kind: 'plan'; data: TravelPlan }
  | null;

interface DetailDrawerProps {
  selected: SelectedItem;
  onClose: () => void;
  onDeleteVisited: (id: string) => void;
  onDeletePlan: (id: string) => void;
  onToggleChecklist: (planId: string, itemId: string) => void;
  onAddChecklistItem: (planId: string, text: string) => void;
  onAddItineraryDay: (planId: string, title: string, activities: string[]) => void;
  onUpdatePlanStatus: (planId: string, status: PlanStatus) => void;
  onConvertToVisited: (plan: TravelPlan) => void;
}

export const DetailDrawer: React.FC<DetailDrawerProps> = ({
  selected,
  onClose,
  onDeleteVisited,
  onDeletePlan,
  onToggleChecklist,
  onAddChecklistItem,
  onAddItineraryDay,
  onUpdatePlanStatus,
  onConvertToVisited,
}) => {
  const [newTask, setNewTask] = useState('');
  const [dayTitle, setDayTitle] = useState('');
  const [dayActivities, setDayActivities] = useState('');
  const [showAddDay, setShowAddDay] = useState(false);

  if (!selected) return null;

  const handleAddTask = (e: React.FormEvent) => {
    e.preventDefault();
    if (!newTask.trim() || selected.kind !== 'plan') return;
    onAddChecklistItem(selected.data.id, newTask.trim());
    setNewTask('');
  };

  const handleAddDay = (e: React.FormEvent) => {
    e.preventDefault();
    if (!dayTitle.trim() || selected.kind !== 'plan') return;
    const acts = dayActivities
      .split(/[\n，,]/)
      .map((s) => s.trim())
      .filter(Boolean);
    onAddItineraryDay(
      selected.data.id,
      dayTitle.trim(),
      acts.length > 0 ? acts : ['自由探索当地街区']
    );
    setDayTitle('');
    setDayActivities('');
    setShowAddDay(false);
  };

  return (
    <div className="fixed inset-0 z-50 flex justify-end">
      {/* 遮罩 */}
      <div
        onClick={onClose}
        className="fixed inset-0 bg-[#1E2421]/45 backdrop-blur-[2px] transition-opacity"
      />

      {/* 抽屉内容 */}
      <aside className="relative z-10 flex h-full w-full max-w-xl flex-col overflow-hidden bg-[#FAF8F4] shadow-2xl">
        {/* 顶部封面 */}
        <div className="relative h-64 shrink-0">
          <SmartImage
            src={selected.data.coverImage}
            alt={selected.data.city}
            fallbackGradient={selected.data.fallbackGradient}
            artworkTheme={selected.data.artworkTheme}
            className="h-full w-full"
          />
          <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-[#1E2421]/85 via-[#1E2421]/25 to-transparent" />

          <button
            onClick={onClose}
            aria-label="关闭抽屉"
            className="absolute right-4 top-4 flex h-9 w-9 items-center justify-center rounded-full bg-black/45 text-white backdrop-blur-md transition hover:bg-black/65"
          >
            <X className="h-4 w-4" />
          </button>

          <div className="absolute bottom-5 left-6 right-6 text-white">
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <span
                className={`rounded-full px-2.5 py-0.5 font-medium ${
                  selected.kind === 'visited' ? 'bg-[#2F5D50]' : 'bg-[#C85A32]'
                }`}
              >
                {selected.kind === 'visited' ? '已打卡足迹' : '旅行计划'}
              </span>
              <span className="inline-flex items-center gap-1 text-white/90">
                <MapPin className="h-3.5 w-3.5" />
                {selected.data.country} · {selected.data.continent}
              </span>
              <span className="text-white/65">
                ({selected.data.lat.toFixed(2)}°, {selected.data.lng.toFixed(2)}°)
              </span>
            </div>

            <h2 className="mt-2 font-serif-editorial text-3xl font-bold tracking-tight">
              {selected.kind === 'visited' ? selected.data.city : selected.data.title}
            </h2>
          </div>
        </div>

        {/* 可滚动正文 */}
        <div className="flex-1 space-y-6 overflow-y-auto px-6 py-6">
          {selected.kind === 'visited' ? (
            <>
              {/* 元数据卡 */}
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <div className="rounded-2xl border border-[#E8E1D5] bg-white p-3">
                  <div className="flex items-center gap-1 text-[11px] text-[#7A837E]">
                    <Calendar className="h-3 w-3" /> 出行时间
                  </div>
                  <div className="mt-1 text-xs font-semibold text-[#1E2421]">
                    {selected.data.startDate}
                  </div>
                </div>
                <div className="rounded-2xl border border-[#E8E1D5] bg-white p-3">
                  <div className="flex items-center gap-1 text-[11px] text-[#7A837E]">
                    <Clock className="h-3 w-3" /> 停留天数
                  </div>
                  <div className="mt-1 text-xs font-semibold text-[#1E2421]">
                    {selected.data.days} 天
                  </div>
                </div>
                <div className="rounded-2xl border border-[#E8E1D5] bg-white p-3">
                  <div className="flex items-center gap-1 text-[11px] text-[#7A837E]">
                    <Users className="h-3 w-3" /> 同行人
                  </div>
                  <div className="mt-1 text-xs font-semibold text-[#1E2421]">
                    {selected.data.companions}
                  </div>
                </div>
                <div className="rounded-2xl border border-[#E8E1D5] bg-white p-3">
                  <div className="flex items-center gap-1 text-[11px] text-[#7A837E]">
                    <Star className="h-3 w-3" /> 心动指数
                  </div>
                  <div className="mt-1 flex items-center gap-0.5 text-xs font-semibold text-[#C98F2C]">
                    {Array.from({ length: selected.data.rating }).map((_, i) => (
                      <Star key={i} className="h-3.5 w-3.5 fill-[#C98F2C]" />
                    ))}
                  </div>
                </div>
              </div>

              {/* 旅行随笔 */}
              <section className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
                <h3 className="font-serif-editorial text-base font-semibold text-[#1E2421]">
                  旅行随笔
                </h3>
                <p className="mt-3 text-sm leading-7 text-[#414A45]">
                  {selected.data.journal}
                </p>
                {selected.data.favoriteFood && (
                  <div className="mt-4 flex items-center gap-2 rounded-2xl bg-[#FAF8F4] px-3.5 py-2.5 text-xs text-[#4C5550]">
                    <Utensils className="h-4 w-4 text-[#C85A32]" />
                    <span>
                      <strong className="text-[#1E2421]">最爱美食：</strong>
                      {selected.data.favoriteFood}
                    </span>
                  </div>
                )}
                {selected.data.budgetSpent && (
                  <div className="mt-2 flex items-center gap-2 rounded-2xl bg-[#FAF8F4] px-3.5 py-2.5 text-xs text-[#4C5550]">
                    <Wallet className="h-4 w-4 text-[#2F5D50]" />
                    <span>
                      <strong className="text-[#1E2421]">行程花费：</strong>约 ¥
                      {selected.data.budgetSpent.toLocaleString()}
                    </span>
                  </div>
                )}
              </section>

              {/* 难忘瞬间 */}
              <section className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
                <h3 className="font-serif-editorial text-base font-semibold text-[#1E2421]">
                  高光瞬间 · Highlights
                </h3>
                <ul className="mt-3 space-y-2.5">
                  {selected.data.highlights.map((item, i) => (
                    <li
                      key={i}
                      className="flex items-start gap-2.5 text-sm text-[#414A45]"
                    >
                      <span className="mt-1 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-[#2F5D50]/12 text-[11px] font-bold text-[#2F5D50]">
                        {i + 1}
                      </span>
                      <span>{item}</span>
                    </li>
                  ))}
                </ul>
              </section>

              {/* 标签 */}
              <div className="flex flex-wrap gap-2">
                {selected.data.tags.map((tag) => (
                  <span
                    key={tag}
                    className="rounded-full border border-[#E5DDD0] bg-white px-3 py-1 text-xs font-medium text-[#5A635E]"
                  >
                    #{tag}
                  </span>
                ))}
              </div>
            </>
          ) : (
            <>
              {/* 计划状态快速切换 */}
              <section className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-xs font-semibold text-[#1E2421]">
                    当前计划阶段
                  </span>
                  <div className="flex gap-1.5">
                    {(
                      [
                        { id: 'upcoming', label: '即将出发' },
                        { id: 'planning', label: '筹备中' },
                        { id: 'wishlist', label: '心愿清单' },
                      ] as const
                    ).map((s) => (
                      <button
                        key={s.id}
                        onClick={() => onUpdatePlanStatus(selected.data.id, s.id)}
                        className={`rounded-full px-3 py-1 text-xs font-medium transition ${
                          selected.data.status === s.id
                            ? 'bg-[#C85A32] text-white'
                            : 'bg-[#F3EFE7] text-[#5C6560] hover:bg-[#E7E0D3]'
                        }`}
                      >
                        {s.label}
                      </button>
                    ))}
                  </div>
                </div>

                <div className="mt-4 grid grid-cols-3 gap-2.5 text-xs">
                  <div className="rounded-2xl bg-[#FAF8F4] p-3">
                    <div className="text-[#7A837E]">目标时间</div>
                    <div className="mt-1 font-semibold text-[#1E2421]">
                      {selected.data.targetDate || selected.data.targetSeason}
                    </div>
                  </div>
                  <div className="rounded-2xl bg-[#FAF8F4] p-3">
                    <div className="text-[#7A837E]">预计天数</div>
                    <div className="mt-1 font-semibold text-[#1E2421]">
                      {selected.data.estimatedDays} 天
                    </div>
                  </div>
                  <div className="rounded-2xl bg-[#FAF8F4] p-3">
                    <div className="text-[#7A837E]">预算参考</div>
                    <div className="mt-1 font-semibold text-[#1E2421]">
                      ¥{selected.data.estimatedBudget.toLocaleString()}
                    </div>
                  </div>
                </div>

                <p className="mt-4 text-sm leading-relaxed text-[#4C5550]">
                  {selected.data.notes}
                </p>
              </section>

              {/* 行前准备清单 */}
              <section className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
                <div className="flex items-center justify-between">
                  <h3 className="font-serif-editorial text-base font-semibold text-[#1E2421]">
                    行前准备清单
                  </h3>
                  <span className="text-xs font-medium text-[#2F5D50]">
                    已完成 {selected.data.checklist.filter((c) => c.done).length} /{' '}
                    {selected.data.checklist.length}
                  </span>
                </div>

                <ul className="mt-3 space-y-2.5">
                  {selected.data.checklist.map((item) => (
                    <li key={item.id}>
                      <button
                        onClick={() => onToggleChecklist(selected.data.id, item.id)}
                        className="flex w-full items-start gap-2.5 rounded-xl px-2 py-1.5 text-left text-sm transition hover:bg-[#FAF8F4]"
                      >
                        {item.done ? (
                          <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-[#2F5D50]" />
                        ) : (
                          <Circle className="mt-0.5 h-4 w-4 shrink-0 text-[#9FA7A2]" />
                        )}
                        <span
                          className={
                            item.done ? 'text-[#8C948F] line-through' : 'text-[#2B332F]'
                          }
                        >
                          {item.text}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>

                <form onSubmit={handleAddTask} className="mt-4 flex gap-2">
                  <input
                    value={newTask}
                    onChange={(e) => setNewTask(e.target.value)}
                    placeholder="添加一项待办（如：预订机票、办理签证）..."
                    className="flex-1 rounded-full border border-[#E2DACD] bg-[#FAF8F4] px-3.5 py-2 text-xs text-[#1E2421] outline-none focus:border-[#2F5D50]"
                  />
                  <button
                    type="submit"
                    className="inline-flex items-center gap-1 rounded-full bg-[#2F5D50] px-4 py-2 text-xs font-medium text-white hover:bg-[#23483E]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    添加
                  </button>
                </form>
              </section>

              {/* 分日行程安排 */}
              <section className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
                <div className="flex items-center justify-between">
                  <h3 className="font-serif-editorial text-base font-semibold text-[#1E2421]">
                    每日行程草案
                  </h3>
                  <button
                    onClick={() => setShowAddDay((v) => !v)}
                    className="inline-flex items-center gap-1 rounded-full bg-[#F3EFE7] px-3 py-1 text-xs font-medium text-[#2F5D50] hover:bg-[#E7E0D3]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    新增一天
                  </button>
                </div>

                {showAddDay && (
                  <form
                    onSubmit={handleAddDay}
                    className="mt-3 space-y-2.5 rounded-2xl border border-[#E8E1D5] bg-[#FAF8F4] p-3.5"
                  >
                    <input
                      value={dayTitle}
                      onChange={(e) => setDayTitle(e.target.value)}
                      placeholder={`Day ${selected.data.itinerary.length + 1} 主题（如：古城漫步与咖啡馆探店）`}
                      className="w-full rounded-xl border border-[#DFD7CA] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                    />
                    <textarea
                      value={dayActivities}
                      onChange={(e) => setDayActivities(e.target.value)}
                      rows={2}
                      placeholder="具体安排，用逗号或换行分隔（如：早起看日出，逛当地市集，海边晚餐）"
                      className="w-full rounded-xl border border-[#DFD7CA] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                    />
                    <div className="flex justify-end gap-2">
                      <button
                        type="button"
                        onClick={() => setShowAddDay(false)}
                        className="rounded-full px-3 py-1 text-xs text-[#6B746F]"
                      >
                        取消
                      </button>
                      <button
                        type="submit"
                        className="rounded-full bg-[#1E2421] px-4 py-1.5 text-xs font-medium text-white"
                      >
                        保存该日行程
                      </button>
                    </div>
                  </form>
                )}

                <div className="mt-4 space-y-4">
                  {selected.data.itinerary.map((day) => (
                    <div
                      key={day.day}
                      className="relative border-l-2 border-[#E4DDD0] pl-4"
                    >
                      <span className="absolute -left-[9px] top-0.5 flex h-4 w-4 items-center justify-center rounded-full bg-[#C85A32] text-[9px] font-bold text-white">
                        {day.day}
                      </span>
                      <div className="text-xs font-semibold text-[#C85A32]">
                        DAY {day.day}
                      </div>
                      <h4 className="mt-0.5 text-sm font-semibold text-[#1E2421]">
                        {day.title}
                      </h4>
                      <ul className="mt-1.5 space-y-1 text-xs text-[#59635D]">
                        {day.activities.map((act, idx) => (
                          <li key={idx} className="flex items-start gap-1.5">
                            <span className="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-[#2F5D50]" />
                            <span>{act}</span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </section>
            </>
          )}
        </div>

        {/* 底部操作条 */}
        <div className="flex items-center justify-between border-t border-[#E8E1D5] bg-white px-6 py-4">
          <button
            onClick={() => {
              if (selected.kind === 'visited') {
                onDeleteVisited(selected.data.id);
              } else {
                onDeletePlan(selected.data.id);
              }
              onClose();
            }}
            className="inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-medium text-[#9A3E2E] transition hover:bg-[#9A3E2E]/10"
          >
            <Trash2 className="h-3.5 w-3.5" />
            删除记录
          </button>

          {selected.kind === 'plan' ? (
            <button
              onClick={() => {
                onConvertToVisited(selected.data);
                onClose();
              }}
              className="inline-flex items-center gap-1.5 rounded-full bg-[#2F5D50] px-5 py-2.5 text-xs font-semibold text-white shadow-sm transition hover:bg-[#23483E]"
            >
              <Sparkles className="h-3.5 w-3.5" />
              旅行归来 · 转为已打卡足迹
            </button>
          ) : (
            <button
              onClick={onClose}
              className="inline-flex items-center gap-1.5 rounded-full bg-[#1E2421] px-5 py-2.5 text-xs font-semibold text-white hover:bg-[#313A36]"
            >
              <Compass className="h-3.5 w-3.5" />
              返回地图
            </button>
          )}
        </div>
      </aside>
    </div>
  );
};
