import React, { useMemo, useRef } from 'react';
import {
  Award,
  Calendar,
  Compass,
  Download,
  Globe2,
  RotateCcw,
  Sparkles,
  Upload,
  Wallet,
} from 'lucide-react';
import { Continent, TravelPlan, UserProfile, VisitedPlace } from '../types/travel';

interface InsightsViewProps {
  visitedPlaces: VisitedPlace[];
  travelPlans: TravelPlan[];
  profile: UserProfile;
  onExportJson: () => void;
  onImportJson: (file: File) => void;
  onResetDemo: () => void;
}

const ALL_CONTINENTS: Continent[] = [
  '亚洲',
  '欧洲',
  '北美洲',
  '大洋洲',
  '非洲',
  '南美洲',
];

export const InsightsView: React.FC<InsightsViewProps> = ({
  visitedPlaces,
  travelPlans,
  profile,
  onExportJson,
  onImportJson,
  onResetDemo,
}) => {
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const stats = useMemo(() => {
    const countries = new Set(visitedPlaces.map((p) => p.country));
    const continents = new Set(visitedPlaces.map((p) => p.continent));
    const totalDays = visitedPlaces.reduce((acc, p) => acc + p.days, 0);
    const totalSpent = visitedPlaces.reduce((acc, p) => acc + (p.budgetSpent ?? 0), 0);

    // 按年份统计
    const yearMap = new Map<string, { trips: number; days: number }>();
    visitedPlaces.forEach((p) => {
      const yr = p.startDate.slice(0, 4);
      const curr = yearMap.get(yr) ?? { trips: 0, days: 0 };
      yearMap.set(yr, { trips: curr.trips + 1, days: curr.days + p.days });
    });
    const byYear = Array.from(yearMap.entries()).sort((a, b) =>
      a[0].localeCompare(b[0])
    );

    // 标签词频
    const tagMap = new Map<string, number>();
    visitedPlaces.forEach((p) => {
      p.tags.forEach((t) => tagMap.set(t, (tagMap.get(t) ?? 0) + 1));
    });
    const topTags = Array.from(tagMap.entries())
      .sort((a, b) => b[1] - a[1])
      .slice(0, 8);

    // 大洲分布
    const continentCounts = ALL_CONTINENTS.map((c) => ({
      name: c,
      visited: visitedPlaces.filter((p) => p.continent === c).length,
      planned: travelPlans.filter((p) => p.continent === c).length,
    }));

    return {
      countryCount: countries.size,
      continentCount: continents.size,
      totalDays,
      totalSpent,
      byYear,
      topTags,
      continentCounts,
    };
  }, [visitedPlaces, travelPlans]);

  const badges = [
    {
      title: '世界初探者',
      desc: '累计打卡 5 座及以上城市',
      unlocked: visitedPlaces.length >= 5,
      accent: 'bg-[#2F5D50]/12 text-[#2F5D50]',
    },
    {
      title: '跨洲旅人',
      desc: '足迹跨越 2 个及以上大洲',
      unlocked: stats.continentCount >= 2,
      accent: 'bg-[#3B6E8C]/12 text-[#3B6E8C]',
    },
    {
      title: '慢游收藏家',
      desc: '累计在路上的天数超过 30 天',
      unlocked: stats.totalDays >= 30,
      accent: 'bg-[#C98F2C]/15 text-[#9C6C19]',
    },
    {
      title: '行动派规划师',
      desc: '维护 3 个及以上未来旅行计划',
      unlocked: travelPlans.length >= 3,
      accent: 'bg-[#C85A32]/12 text-[#B24D28]',
    },
  ];

  const maxYearDays = Math.max(1, ...stats.byYear.map(([, v]) => v.days));

  return (
    <div className="space-y-8">
      {/* 顶部总览指标卡 */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
          <div className="flex items-center justify-between text-xs text-[#6B746F]">
            <span>已点亮国家/地区</span>
            <Globe2 className="h-4 w-4 text-[#2F5D50]" />
          </div>
          <div className="mt-3 font-serif-editorial text-3xl font-bold text-[#1E2421]">
            {stats.countryCount}
            <span className="ml-1 text-sm font-normal text-[#8C948F]">/ 195</span>
          </div>
          <p className="mt-1 text-xs text-[#7A837E]">
            覆盖 {stats.continentCount} 个大洲
          </p>
        </div>

        <div className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
          <div className="flex items-center justify-between text-xs text-[#6B746F]">
            <span>累计在路上</span>
            <Calendar className="h-4 w-4 text-[#C85A32]" />
          </div>
          <div className="mt-3 font-serif-editorial text-3xl font-bold text-[#1E2421]">
            {stats.totalDays}
            <span className="ml-1 text-sm font-normal text-[#8C948F]">天</span>
          </div>
          <p className="mt-1 text-xs text-[#7A837E]">
            平均每次出行{' '}
            {visitedPlaces.length
              ? (stats.totalDays / visitedPlaces.length).toFixed(1)
              : 0}{' '}
            天
          </p>
        </div>

        <div className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
          <div className="flex items-center justify-between text-xs text-[#6B746F]">
            <span>年度探索目标</span>
            <Compass className="h-4 w-4 text-[#3B6E8C]" />
          </div>
          <div className="mt-3 font-serif-editorial text-3xl font-bold text-[#1E2421]">
            {visitedPlaces.length}
            <span className="ml-1 text-sm font-normal text-[#8C948F]">
              / {profile.annualGoalCities} 城
            </span>
          </div>
          <p className="mt-1 text-xs text-[#2F5D50]">
            {visitedPlaces.length >= profile.annualGoalCities
              ? '已达成年度打卡目标 🎉'
              : `还差 ${profile.annualGoalCities - visitedPlaces.length} 座城市`}
          </p>
        </div>

        <div className="rounded-3xl border border-[#E8E1D5] bg-white p-5">
          <div className="flex items-center justify-between text-xs text-[#6B746F]">
            <span>已记录旅行投入</span>
            <Wallet className="h-4 w-4 text-[#C98F2C]" />
          </div>
          <div className="mt-3 font-serif-editorial text-3xl font-bold text-[#1E2421]">
            ¥{(stats.totalSpent / 1000).toFixed(1)}k
          </div>
          <p className="mt-1 text-xs text-[#7A837E]">
            每一笔都是换回山海记忆的船票
          </p>
        </div>
      </div>

      {/* 图表区：年度旅行节奏 + 大洲探索 */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <section className="rounded-3xl border border-[#E8E1D5] bg-white p-6 lg:col-span-7">
          <h3 className="font-serif-editorial text-lg font-semibold text-[#1E2421]">
            年度旅行节奏
          </h3>
          <p className="mt-1 text-xs text-[#6B746F]">
            按出发年份统计的出行次数与累计停留天数
          </p>

          <div className="mt-6 space-y-4">
            {stats.byYear.map(([year, data]) => (
              <div key={year} className="space-y-1.5">
                <div className="flex items-center justify-between text-xs">
                  <span className="font-semibold text-[#1E2421]">{year} 年</span>
                  <span className="text-[#5C6560]">
                    {data.trips} 次出行 · {data.days} 天
                  </span>
                </div>
                <div className="h-3 w-full overflow-hidden rounded-full bg-[#F3EFE7]">
                  <div
                    className="h-full rounded-full bg-gradient-to-r from-[#2F5D50] to-[#5F9582] transition-all duration-500"
                    style={{ width: `${Math.max(12, (data.days / maxYearDays) * 100)}%` }}
                  />
                </div>
              </div>
            ))}
          </div>

          {/* 偏爱的旅行关键词 */}
          <div className="mt-7 border-t border-[#F0EAE0] pt-5">
            <h4 className="text-xs font-semibold text-[#1E2421]">我的旅行关键词</h4>
            <div className="mt-3 flex flex-wrap gap-2">
              {stats.topTags.map(([tag, count]) => (
                <span
                  key={tag}
                  className="inline-flex items-center gap-1.5 rounded-full bg-[#FAF8F4] px-3 py-1 text-xs text-[#4C5550] ring-1 ring-[#E8E1D5]"
                >
                  #{tag}
                  <span className="text-[10px] font-semibold text-[#C85A32]">
                    ×{count}
                  </span>
                </span>
              ))}
            </div>
          </div>
        </section>

        {/* 六大洲探索矩阵 */}
        <section className="rounded-3xl border border-[#E8E1D5] bg-white p-6 lg:col-span-5">
          <h3 className="font-serif-editorial text-lg font-semibold text-[#1E2421]">
            六大洲探索进度
          </h3>
          <p className="mt-1 text-xs text-[#6B746F]">
            已打卡足迹与未来计划分布
          </p>

          <div className="mt-5 space-y-3">
            {stats.continentCounts.map((item) => (
              <div
                key={item.name}
                className="flex items-center justify-between rounded-2xl bg-[#FAF8F4] px-4 py-3"
              >
                <span className="text-sm font-medium text-[#1E2421]">{item.name}</span>
                <div className="flex items-center gap-3 text-xs">
                  <span className="rounded-full bg-[#2F5D50]/12 px-2.5 py-0.5 font-medium text-[#2F5D50]">
                    已去 {item.visited}
                  </span>
                  <span className="rounded-full bg-[#C85A32]/12 px-2.5 py-0.5 font-medium text-[#C85A32]">
                    计划 {item.planned}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>

      {/* 成就徽章墙 */}
      <section className="rounded-3xl border border-[#E8E1D5] bg-white p-6">
        <div className="flex items-center gap-2">
          <Award className="h-5 w-5 text-[#C98F2C]" />
          <h3 className="font-serif-editorial text-lg font-semibold text-[#1E2421]">
            旅人成就徽章
          </h3>
        </div>
        <div className="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {badges.map((b) => (
            <div
              key={b.title}
              className={`rounded-2xl border p-4 transition ${
                b.unlocked
                  ? 'border-[#E6DFD3] bg-[#FAF8F4]'
                  : 'border-dashed border-[#E2DACD] bg-white opacity-60'
              }`}
            >
              <div className="flex items-center justify-between">
                <span
                  className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                    b.unlocked ? b.accent : 'bg-[#EFEAE0] text-[#7A837E]'
                  }`}
                >
                  <Sparkles className="h-3 w-3" />
                  {b.unlocked ? '已解锁' : '待点亮'}
                </span>
              </div>
              <h4 className="mt-3 font-serif-editorial text-base font-bold text-[#1E2421]">
                {b.title}
              </h4>
              <p className="mt-1 text-xs text-[#6B746F]">{b.desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* 后端数据持久化 & JSON 快照备份 */}
      <section className="rounded-3xl border border-[#E8E1D5] bg-[#1E2421] p-6 text-white">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <span className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[#E6B86A]">
              MYSQL CLOUD STORAGE
            </span>
            <h3 className="mt-1 font-serif-editorial text-xl font-bold">
              数据库同步 & JSON 快照备份
            </h3>
            <p className="mt-1 max-w-xl text-xs leading-relaxed text-white/70">
              你的所有打卡足迹、旅行计划与行前清单已实时同步至 Go + MySQL 后端服务。你仍可随时导出全量 JSON 快照留存，或一键导入恢复。
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <button
              onClick={onExportJson}
              className="inline-flex items-center gap-1.5 rounded-full bg-white px-4 py-2 text-xs font-semibold text-[#1E2421] transition hover:bg-[#F2EDE4]"
            >
              <Download className="h-3.5 w-3.5" />
              导出 JSON 备份
            </button>

            <button
              onClick={() => fileInputRef.current?.click()}
              className="inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-white/10 px-4 py-2 text-xs font-medium text-white transition hover:bg-white/20"
            >
              <Upload className="h-3.5 w-3.5" />
              导入恢复
            </button>
            <input
              ref={fileInputRef}
              type="file"
              accept="application/json"
              className="hidden"
              onChange={(e) => {
                const file = e.target.files?.[0];
                if (file) onImportJson(file);
                e.target.value = '';
              }}
            />

            <button
              onClick={onResetDemo}
              className="inline-flex items-center gap-1.5 rounded-full border border-white/15 px-3.5 py-2 text-xs text-white/75 transition hover:border-white/35 hover:text-white"
            >
              <RotateCcw className="h-3.5 w-3.5" />
              重置示例数据
            </button>
          </div>
        </div>
      </section>
    </div>
  );
};
