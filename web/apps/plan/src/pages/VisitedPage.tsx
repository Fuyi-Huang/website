import { useMemo, useState } from 'react';
import { Compass, LayoutGrid, ListTree, Search, Star } from 'lucide-react';
import { EmptyState, SectionHeader } from '@website/ui';
import { PlaceCard } from '../components/PlaceCard';
import { SmartImage } from '../components/SmartImage';
import { useTravelData } from '../state/TravelDataContext';
import type { Continent, VisitedPlace } from '../types/travel';

const CONTINENT_FILTERS = ['全部', '亚洲', '欧洲', '北美洲', '大洋洲', '非洲', '南美洲'] as const;

export function VisitedPage() {
  const { visitedPlaces, sortedVisited, summaryStats, select } = useTravelData();
  const [searchQuery, setSearchQuery] = useState('');
  const [continentFilter, setContinentFilter] = useState<'全部' | Continent>('全部');
  const [viewMode, setViewMode] = useState<'grid' | 'timeline'>('grid');

  const filtered = useMemo(() => {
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

  const timelineGroups = useMemo(() => {
    const map = new Map<string, VisitedPlace[]>();
    filtered.forEach((p) => {
      const yr = p.startDate.slice(0, 4);
      map.set(yr, [...(map.get(yr) ?? []), p]);
    });
    return Array.from(map.entries()).sort((a, b) => b[0].localeCompare(a[0]));
  }, [filtered]);

  const toggleClass = (active: boolean) =>
    `inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-medium transition ${
      active ? 'bg-[#1E2421] text-white' : 'text-[#5C6560] hover:text-[#1E2421]'
    }`;

  return (
    <div className="space-y-6">
      <SectionHeader
        eyebrow="FOOTPRINTS ARCHIVE"
        title="我去过的地方"
        description={`共记录 ${visitedPlaces.length} 座城市、${summaryStats.totalDays} 天旅途回忆`}
        actions={
          <div className="flex items-center gap-1 rounded-full border border-[#E4DDD0] bg-white p-1">
            <button onClick={() => setViewMode('grid')} className={toggleClass(viewMode === 'grid')}>
              <LayoutGrid className="h-3.5 w-3.5" />
              画报网格
            </button>
            <button onClick={() => setViewMode('timeline')} className={toggleClass(viewMode === 'timeline')}>
              <ListTree className="h-3.5 w-3.5" />
              年份时间轴
            </button>
          </div>
        }
      />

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
          {CONTINENT_FILTERS.map((c) => (
            <button
              key={c}
              onClick={() => setContinentFilter(c)}
              className={`rounded-full px-3 py-1.5 text-xs font-medium transition ${
                continentFilter === c ? 'bg-[#2F5D50] text-white' : 'bg-[#F5F1E9] text-[#5C6560] hover:bg-[#EAE3D7]'
              }`}
            >
              {c}
            </button>
          ))}
        </div>
      </div>

      {filtered.length === 0 ? (
        <EmptyState
          icon={<Compass className="h-10 w-10 text-[#9FA7A2]" />}
          title="没有找到匹配的足迹记录"
          description="试试清除筛选条件，或者记录一座你刚去过的新城市。"
        />
      ) : viewMode === 'grid' ? (
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
          {filtered.map((place) => (
            <PlaceCard key={place.id} place={place} onClick={() => select('visited', place.id)} />
          ))}
        </div>
      ) : (
        <div className="space-y-10">
          {timelineGroups.map(([year, places]) => (
            <div key={year} className="relative">
              <div className="sticky top-20 z-10 mb-4 inline-flex items-center gap-2 rounded-full bg-[#1E2421] px-4 py-1.5 font-serif-editorial text-sm font-bold text-white shadow-sm">
                <span>{year} 年</span>
                <span className="text-xs font-normal text-white/70">· {places.length} 段旅程</span>
              </div>

              <div className="ml-4 space-y-5 border-l-2 border-[#E2DACD] pl-6">
                {places.map((place) => (
                  <div
                    key={place.id}
                    onClick={() => select('visited', place.id)}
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
                        <p className="mt-2 text-sm leading-relaxed text-[#525B56]">{place.summary}</p>
                      </div>
                      <div className="mt-3 flex flex-wrap gap-1.5">
                        {place.tags.map((t) => (
                          <span key={t} className="rounded-full bg-[#F5F1E9] px-2.5 py-0.5 text-[11px] text-[#5C6560]">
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
  );
}
