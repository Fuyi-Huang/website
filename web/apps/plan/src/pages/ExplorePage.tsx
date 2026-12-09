import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Calendar, Check, Edit3, Globe2, MapPin, PlaneTakeoff } from 'lucide-react';
import { PlaceCard } from '../components/PlaceCard';
import { SmartImage } from '../components/SmartImage';
import { WorldFootprintMap } from '../components/WorldFootprintMap';
import { useTravelData } from '../state/TravelDataContext';

const STAT_CARD = 'rounded-2xl border border-[#E8E1D5] bg-white p-4 text-left transition';

export function ExplorePage() {
  const { profile, visitedPlaces, travelPlans, sortedVisited, summaryStats, select, updateProfile } = useTravelData();

  const [editingProfile, setEditingProfile] = useState(false);
  const [draftName, setDraftName] = useState(profile.name);
  const [draftTagline, setDraftTagline] = useState(profile.tagline);

  const saveProfile = async () => {
    if (await updateProfile(draftName, draftTagline)) setEditingProfile(false);
  };

  return (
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
                <button onClick={() => setEditingProfile(false)} className="rounded-full px-3 py-1 text-xs text-[#6B746F]">
                  取消
                </button>
                <button
                  onClick={() => void saveProfile()}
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
              <p className="mt-2 max-w-2xl text-sm leading-relaxed text-[#5C6560] sm:text-base">{profile.tagline}</p>
            </div>
          )}
        </div>

        {/* 右侧统计指标网格 */}
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:col-span-5 lg:grid-cols-2">
          <Link to="/visited" className={`${STAT_CARD} hover:border-[#2F5D50]/50`}>
            <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
              <span>打卡城市</span>
              <MapPin className="h-3.5 w-3.5 text-[#2F5D50]" />
            </div>
            <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">{summaryStats.cities}</div>
          </Link>

          <Link to="/insights" className={`${STAT_CARD} hover:border-[#2F5D50]/50`}>
            <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
              <span>点亮国家/地区</span>
              <Globe2 className="h-3.5 w-3.5 text-[#3B6E8C]" />
            </div>
            <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">{summaryStats.countries}</div>
          </Link>

          <Link to="/insights" className={`${STAT_CARD} hover:border-[#2F5D50]/50`}>
            <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
              <span>累计在路上</span>
              <Calendar className="h-3.5 w-3.5 text-[#C98F2C]" />
            </div>
            <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#1E2421]">
              {summaryStats.totalDays}
              <span className="ml-1 text-xs font-normal text-[#8C948F]">天</span>
            </div>
          </Link>

          <Link to="/plans" className={`${STAT_CARD} hover:border-[#C85A32]/50`}>
            <div className="flex items-center justify-between text-[11px] text-[#7A837E]">
              <span>待出发计划</span>
              <PlaneTakeoff className="h-3.5 w-3.5 text-[#C85A32]" />
            </div>
            <div className="mt-1.5 font-serif-editorial text-2xl font-bold text-[#C85A32]">{summaryStats.plans}</div>
          </Link>
        </div>
      </section>

      {/* 交互式足迹世界地图 */}
      <WorldFootprintMap
        visitedPlaces={visitedPlaces}
        travelPlans={travelPlans}
        profile={profile}
        onSelectVisited={(p) => select('visited', p.id)}
        onSelectPlan={(p) => select('plan', p.id)}
      />

      {/* 最近打卡回忆 */}
      <section className="space-y-5">
        <div className="flex items-end justify-between gap-4">
          <div>
            <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#2F5D50]">RECENT MEMORIES</span>
            <h2 className="mt-1 font-serif-editorial text-2xl font-bold text-[#1E2421]">最近走过的地方</h2>
          </div>
          <Link to="/visited" className="text-xs font-semibold text-[#C85A32] hover:underline">
            查看全部 {visitedPlaces.length} 个足迹 →
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
          {sortedVisited.slice(0, 3).map((place) => (
            <PlaceCard key={place.id} place={place} onClick={() => select('visited', place.id)} />
          ))}
        </div>
      </section>

      {/* 下一站旅行计划预览 */}
      <section className="space-y-5">
        <div className="flex items-end justify-between gap-4">
          <div>
            <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#C85A32]">NEXT HORIZONS</span>
            <h2 className="mt-1 font-serif-editorial text-2xl font-bold text-[#1E2421]">下一站 · 旅行计划</h2>
          </div>
          <Link to="/plans" className="text-xs font-semibold text-[#2F5D50] hover:underline">
            管理全部 {travelPlans.length} 个计划 →
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-5 md:grid-cols-2">
          {travelPlans.slice(0, 2).map((plan) => {
            const done = plan.checklist.filter((c) => c.done).length;
            return (
              <div
                key={plan.id}
                onClick={() => select('plan', plan.id)}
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
                    <p className="mt-1.5 line-clamp-2 text-xs leading-relaxed text-[#5C6560]">{plan.notes}</p>
                  </div>
                  <div className="mt-4 flex items-center justify-between text-xs">
                    <span className="text-[#2F5D50]">
                      准备进度：{done}/{plan.checklist.length} 项
                    </span>
                    <span className="font-medium text-[#1E2421]">查看行程 →</span>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </section>
    </div>
  );
}
