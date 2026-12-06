import React, { useMemo, useRef, useState } from 'react';
import { geoNaturalEarth1, geoPath } from 'd3-geo';
import { feature } from 'topojson-client';
import type { Topology, GeometryCollection } from 'topojson-specification';
import type { FeatureCollection, Geometry } from 'geojson';
import worldAtlas from 'world-atlas/countries-110m.json';
import {
  Compass,
  Minus,
  Navigation,
  Plus,
  RotateCcw,
  Route,
  Sparkles,
} from 'lucide-react';
import { TravelPlan, UserProfile, VisitedPlace } from '../types/travel';

interface WorldFootprintMapProps {
  visitedPlaces: VisitedPlace[];
  travelPlans: TravelPlan[];
  profile: UserProfile;
  onSelectVisited: (place: VisitedPlace) => void;
  onSelectPlan: (plan: TravelPlan) => void;
}

type RegionPreset = 'world' | 'eastAsia' | 'europe';

interface ViewTransform {
  scale: number;
  tx: number;
  ty: number;
}

const MAP_WIDTH = 980;
const MAP_HEIGHT = 480;

const REGION_TRANSFORMS: Record<RegionPreset, ViewTransform> = {
  world: { scale: 1, tx: 0, ty: 0 },
  eastAsia: { scale: 2.55, tx: -1020, ty: -290 },
  europe: { scale: 2.8, tx: -880, ty: -140 },
};

type HoverItem =
  | { kind: 'visited'; data: VisitedPlace; x: number; y: number }
  | { kind: 'plan'; data: TravelPlan; x: number; y: number };

export const WorldFootprintMap: React.FC<WorldFootprintMapProps> = ({
  visitedPlaces,
  travelPlans,
  profile,
  onSelectVisited,
  onSelectPlan,
}) => {
  const [region, setRegion] = useState<RegionPreset>('world');
  const [transform, setTransform] = useState<ViewTransform>(REGION_TRANSFORMS.world);
  const [showRoutes, setShowRoutes] = useState(true);
  const [showFilter, setShowFilter] = useState<'all' | 'visited' | 'plans'>('all');
  const [hovered, setHovered] = useState<HoverItem | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const dragStartRef = useRef<{ x: number; y: number; tx: number; ty: number } | null>(null);
  const svgRef = useRef<SVGSVGElement | null>(null);

  const { countries, projection, pathGenerator } = useMemo(() => {
    const topology = worldAtlas as unknown as Topology<{
      countries: GeometryCollection;
    }>;
    const fc = feature(
      topology,
      topology.objects.countries
    ) as unknown as FeatureCollection<Geometry>;

    const proj = geoNaturalEarth1()
      .scale(178)
      .translate([MAP_WIDTH / 2, MAP_HEIGHT / 2 + 18]);

    const path = geoPath(proj);
    return { countries: fc.features, projection: proj, pathGenerator: path };
  }, []);

  const visitedCountryCodes = useMemo(
    () => new Set(visitedPlaces.map((p) => p.countryCode)),
    [visitedPlaces]
  );

  const plannedCountryCodes = useMemo(
    () => new Set(travelPlans.map((p) => p.countryCode)),
    [travelPlans]
  );

  const homePoint = useMemo(
    () => projection([profile.homeLng, profile.homeLat]) ?? [0, 0],
    [projection, profile.homeLat, profile.homeLng]
  );

  const switchRegion = (preset: RegionPreset) => {
    setRegion(preset);
    setTransform(REGION_TRANSFORMS[preset]);
  };

  const clampTransform = (next: ViewTransform): ViewTransform => {
    const scale = Math.min(5, Math.max(1, next.scale));
    const minTx = -MAP_WIDTH * (scale - 1) - 120;
    const maxTx = 120;
    const minTy = -MAP_HEIGHT * (scale - 1) - 90;
    const maxTy = 90;
    return {
      scale,
      tx: scale === 1 ? 0 : Math.min(maxTx, Math.max(minTx, next.tx)),
      ty: scale === 1 ? 0 : Math.min(maxTy, Math.max(minTy, next.ty)),
    };
  };

  const zoomBy = (factor: number) => {
    setTransform((prev) => {
      const nextScale = Math.min(5, Math.max(1, prev.scale * factor));
      if (nextScale === 1) return { scale: 1, tx: 0, ty: 0 };
      const cx = MAP_WIDTH / 2;
      const cy = MAP_HEIGHT / 2;
      const ratio = nextScale / prev.scale;
      return clampTransform({
        scale: nextScale,
        tx: cx - (cx - prev.tx) * ratio,
        ty: cy - (cy - prev.ty) * ratio,
      });
    });
  };

  const handleWheel: React.WheelEventHandler<SVGSVGElement> = (e) => {
    e.preventDefault();
    const factor = e.deltaY < 0 ? 1.18 : 0.85;
    zoomBy(factor);
  };

  const handlePointerDown: React.PointerEventHandler<SVGSVGElement> = (e) => {
    if ((e.target as HTMLElement).closest('[data-pin="true"]')) return;
    setIsDragging(true);
    dragStartRef.current = {
      x: e.clientX,
      y: e.clientY,
      tx: transform.tx,
      ty: transform.ty,
    };
  };

  const handlePointerMove: React.PointerEventHandler<SVGSVGElement> = (e) => {
    if (!isDragging || !dragStartRef.current || !svgRef.current) return;
    const rect = svgRef.current.getBoundingClientRect();
    const scaleX = MAP_WIDTH / rect.width;
    const scaleY = MAP_HEIGHT / rect.height;
    const dx = (e.clientX - dragStartRef.current.x) * scaleX;
    const dy = (e.clientY - dragStartRef.current.y) * scaleY;
    setTransform((prev) =>
      clampTransform({
        ...prev,
        tx: dragStartRef.current!.tx + dx,
        ty: dragStartRef.current!.ty + dy,
      })
    );
  };

  const handlePointerUp = () => {
    setIsDragging(false);
    dragStartRef.current = null;
  };

  const buildArcPath = (from: [number, number], to: [number, number]) => {
    const dx = to[0] - from[0];
    const dy = to[1] - from[1];
    const dist = Math.hypot(dx, dy);
    const mx = (from[0] + to[0]) / 2;
    const my = (from[1] + to[1]) / 2 - Math.min(75, dist * 0.22);
    return `M ${from[0]} ${from[1]} Q ${mx} ${my} ${to[0]} ${to[1]}`;
  };

  const pinScale = 1 / Math.pow(transform.scale, 0.55);

  const visibleVisited = showFilter === 'plans' ? [] : visitedPlaces;
  const visiblePlans = showFilter === 'visited' ? [] : travelPlans;

  return (
    <div className="relative overflow-hidden rounded-3xl border border-[#E6DFD3] bg-[#F5F1E8] shadow-[0_14px_40px_-24px_rgba(30,36,33,0.28)]">
      {/* 顶部控制条 */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#E6DFD3]/80 bg-[#FAF8F4]/90 px-5 py-3.5 backdrop-blur-sm">
        <div className="flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center rounded-full bg-[#2F5D50]/10 text-[#2F5D50]">
            <Compass className="h-4 w-4" />
          </div>
          <div>
            <h2 className="font-serif-editorial text-base font-semibold text-[#1E2421]">
              世界足迹与航线地图
            </h2>
            <p className="text-xs text-[#6B746F]">
              点击任意坐标点查看旅行手账，滚轮可缩放、拖拽漫游
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {/* 视角切换 */}
          <div className="flex items-center rounded-full border border-[#E4DDD0] bg-white p-0.5 text-xs">
            {(
              [
                { id: 'world', label: '全球视角' },
                { id: 'eastAsia', label: '东亚 / 国内' },
                { id: 'europe', label: '欧洲视角' },
              ] as const
            ).map((item) => (
              <button
                key={item.id}
                onClick={() => switchRegion(item.id)}
                className={`rounded-full px-3 py-1 font-medium transition-colors ${
                  region === item.id
                    ? 'bg-[#1E2421] text-white'
                    : 'text-[#5C6560] hover:text-[#1E2421]'
                }`}
              >
                {item.label}
              </button>
            ))}
          </div>

          {/* 图层筛选 */}
          <div className="flex items-center rounded-full border border-[#E4DDD0] bg-white p-0.5 text-xs">
            {(
              [
                { id: 'all', label: '全部' },
                { id: 'visited', label: `已打卡 ${visitedPlaces.length}` },
                { id: 'plans', label: `计划中 ${travelPlans.length}` },
              ] as const
            ).map((item) => (
              <button
                key={item.id}
                onClick={() => setShowFilter(item.id)}
                className={`rounded-full px-2.5 py-1 font-medium transition-colors ${
                  showFilter === item.id
                    ? 'bg-[#2F5D50] text-white'
                    : 'text-[#5C6560] hover:text-[#1E2421]'
                }`}
              >
                {item.label}
              </button>
            ))}
          </div>

          {/* 航线开关 */}
          <button
            onClick={() => setShowRoutes((v) => !v)}
            className={`inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition-colors ${
              showRoutes
                ? 'border-[#C85A32]/30 bg-[#C85A32]/10 text-[#A84522]'
                : 'border-[#E4DDD0] bg-white text-[#6B746F] hover:text-[#1E2421]'
            }`}
          >
            <Route className="h-3.5 w-3.5" />
            航线
          </button>
        </div>
      </div>

      {/* 交互式 SVG 地图画布 */}
      <div className="relative select-none bg-gradient-to-b from-[#EDF2F3] via-[#F3F5F2] to-[#EFECE4]">
        {/* 经纬背景网格装饰 */}
        <svg
          ref={svgRef}
          viewBox={`0 0 ${MAP_WIDTH} ${MAP_HEIGHT}`}
          onWheel={handleWheel}
          onPointerDown={handlePointerDown}
          onPointerMove={handlePointerMove}
          onPointerUp={handlePointerUp}
          onPointerLeave={handlePointerUp}
          className={`h-[340px] w-full sm:h-[430px] lg:h-[480px] ${
            isDragging ? 'cursor-grabbing' : 'cursor-grab'
          }`}
        >
          <defs>
            <pattern id="oceanGrid" width="48" height="48" patternUnits="userSpaceOnUse">
              <path
                d="M 48 0 L 0 0 0 48"
                fill="none"
                stroke="#2F5D50"
                strokeOpacity="0.045"
                strokeWidth="0.7"
              />
            </pattern>
          </defs>

          <rect width={MAP_WIDTH} height={MAP_HEIGHT} fill="url(#oceanGrid)" />

          <g
            transform={`translate(${transform.tx}, ${transform.ty}) scale(${transform.scale})`}
            style={{
              transition: isDragging ? 'none' : 'transform 450ms cubic-bezier(0.22, 1, 0.36, 1)',
            }}
          >
            {/* 世界各国板块 */}
            <g>
              {countries.map((geo, idx) => {
                const rawId = String(geo.id ?? '').padStart(3, '0');
                const isVisitedCountry = visitedCountryCodes.has(rawId);
                const isPlannedCountry = plannedCountryCodes.has(rawId);

                let fill = '#E5DFD2';
                if (isVisitedCountry) fill = '#A9C8BC';
                else if (isPlannedCountry) fill = '#EDD4AA';

                return (
                  <path
                    key={geo.id ?? idx}
                    d={pathGenerator(geo) ?? ''}
                    fill={fill}
                    stroke="#FAF8F4"
                    strokeWidth={0.65 / Math.sqrt(transform.scale)}
                    className="transition-colors duration-300"
                  />
                );
              })}
            </g>

            {/* 航线弧线 */}
            {showRoutes && (
              <g pointerEvents="none">
                {visibleVisited.map((place) => {
                  const pt = projection([place.lng, place.lat]);
                  if (!pt) return null;
                  return (
                    <path
                      key={`arc-v-${place.id}`}
                      d={buildArcPath(homePoint as [number, number], pt as [number, number])}
                      fill="none"
                      stroke="#2F5D50"
                      strokeOpacity="0.38"
                      strokeWidth={1.25 * pinScale}
                      strokeDasharray={`${4 * pinScale} ${3 * pinScale}`}
                    />
                  );
                })}
                {visiblePlans.map((plan) => {
                  const pt = projection([plan.lng, plan.lat]);
                  if (!pt) return null;
                  return (
                    <path
                      key={`arc-p-${plan.id}`}
                      d={buildArcPath(homePoint as [number, number], pt as [number, number])}
                      fill="none"
                      stroke="#C85A32"
                      strokeOpacity="0.42"
                      strokeWidth={1.15 * pinScale}
                      strokeDasharray={`${2.5 * pinScale} ${4.5 * pinScale}`}
                    />
                  );
                })}
              </g>
            )}

            {/* 出发原点（常驻城市） */}
            <g transform={`translate(${homePoint[0]}, ${homePoint[1]})`}>
              <circle r={4 * pinScale} fill="#1E2421" stroke="#FAF8F4" strokeWidth={1.5 * pinScale} />
              <text
                x={7 * pinScale}
                y={3.5 * pinScale}
                textAnchor="start"
                fontSize={8.5 * pinScale}
                fontWeight={600}
                fill="#4C5550"
                style={{
                  paintOrder: 'stroke',
                  stroke: '#FAF8F4',
                  strokeWidth: `${2.2 * pinScale}px`,
                }}
                className="pointer-events-none select-none"
              >
                {profile.homeCity}
              </text>
            </g>

            {/* 计划目的地标点 */}
            {visiblePlans.map((plan) => {
              const pt = projection([plan.lng, plan.lat]);
              if (!pt) return null;
              const isHovered = hovered?.kind === 'plan' && hovered.data.id === plan.id;
              return (
                <g
                  key={plan.id}
                  data-pin="true"
                  transform={`translate(${pt[0]}, ${pt[1]})`}
                  className="cursor-pointer"
                  onMouseEnter={() =>
                    setHovered({ kind: 'plan', data: plan, x: pt[0], y: pt[1] })
                  }
                  onMouseLeave={() => setHovered(null)}
                  onClick={() => onSelectPlan(plan)}
                >
                  <circle
                    r={9 * pinScale}
                    fill="#C85A32"
                    fillOpacity="0.28"
                    className="map-pulse"
                  />
                  <circle
                    r={(isHovered ? 7.2 : 5.6) * pinScale}
                    fill="#C85A32"
                    stroke="#FFFFFF"
                    strokeWidth={2 * pinScale}
                  />
                  <text
                    y={14.5 * pinScale}
                    textAnchor="middle"
                    fontSize={9.5 * pinScale}
                    fontWeight={600}
                    fill="#9A3C1C"
                    style={{
                      paintOrder: 'stroke',
                      stroke: '#FAF8F4',
                      strokeWidth: `${2.5 * pinScale}px`,
                    }}
                  >
                    {plan.city.split(' / ')[0]}
                  </text>
                </g>
              );
            })}

            {/* 已打卡目的地标点 */}
            {visibleVisited.map((place) => {
              const pt = projection([place.lng, place.lat]);
              if (!pt) return null;
              const isHovered = hovered?.kind === 'visited' && hovered.data.id === place.id;
              return (
                <g
                  key={place.id}
                  data-pin="true"
                  transform={`translate(${pt[0]}, ${pt[1]})`}
                  className="cursor-pointer"
                  onMouseEnter={() =>
                    setHovered({ kind: 'visited', data: place, x: pt[0], y: pt[1] })
                  }
                  onMouseLeave={() => setHovered(null)}
                  onClick={() => onSelectVisited(place)}
                >
                  <circle
                    r={(isHovered ? 8.2 : 6.4) * pinScale}
                    fill="#2F5D50"
                    stroke="#FFFFFF"
                    strokeWidth={2.2 * pinScale}
                  />
                  <circle r={2 * pinScale} fill="#FAF8F4" />
                  <text
                    x={
                      place.city === '大理'
                        ? -8 * pinScale
                        : place.city === '京都'
                        ? 8 * pinScale
                        : 0
                    }
                    y={
                      place.city === '大理'
                        ? 3 * pinScale
                        : place.city === '清迈'
                        ? 15 * pinScale
                        : -10.5 * pinScale
                    }
                    textAnchor={
                      place.city === '大理'
                        ? 'end'
                        : place.city === '京都'
                        ? 'start'
                        : 'middle'
                    }
                    fontSize={9.5 * pinScale}
                    fontWeight={600}
                    fill="#1D3D34"
                    style={{
                      paintOrder: 'stroke',
                      stroke: '#FAF8F4',
                      strokeWidth: `${2.8 * pinScale}px`,
                    }}
                  >
                    {place.city}
                  </text>
                </g>
              );
            })}
          </g>
        </svg>

        {/* 左下角图例 */}
        <div className="pointer-events-none absolute bottom-4 left-4 flex flex-wrap items-center gap-3 rounded-2xl border border-[#E6DFD3]/90 bg-[#FAF8F4]/92 px-3.5 py-2 text-xs text-[#4C5550] shadow-sm backdrop-blur-md">
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-[#2F5D50] ring-2 ring-white" />
            已打卡足迹
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-full bg-[#C85A32] ring-2 ring-[#C85A32]/25" />
            旅行计划
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="h-2.5 w-2.5 rounded-sm bg-[#A9C8BC]" />
            已点亮国家
          </span>
        </div>

        {/* 右下角缩放按钮 */}
        <div className="absolute bottom-4 right-4 flex items-center gap-1 rounded-2xl border border-[#E6DFD3] bg-[#FAF8F4]/95 p-1 shadow-sm backdrop-blur-md">
          <button
            onClick={() => zoomBy(1.3)}
            title="放大地图"
            className="flex h-8 w-8 items-center justify-center rounded-xl text-[#3E4642] transition hover:bg-[#EAE3D7]"
          >
            <Plus className="h-4 w-4" />
          </button>
          <button
            onClick={() => zoomBy(0.75)}
            title="缩小地图"
            className="flex h-8 w-8 items-center justify-center rounded-xl text-[#3E4642] transition hover:bg-[#EAE3D7]"
          >
            <Minus className="h-4 w-4" />
          </button>
          <button
            onClick={() => switchRegion('world')}
            title="重置视角"
            className="flex h-8 w-8 items-center justify-center rounded-xl text-[#3E4642] transition hover:bg-[#EAE3D7]"
          >
            <RotateCcw className="h-3.5 w-3.5" />
          </button>
        </div>

        {/* 悬停浮窗卡片 */}
        {hovered && (
          <div className="pointer-events-none absolute left-4 top-4 z-10 w-64 rounded-2xl border border-[#E6DFD3] bg-white/95 p-3.5 shadow-lg backdrop-blur-md">
            <div className="flex items-center justify-between gap-2">
              <span
                className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                  hovered.kind === 'visited'
                    ? 'bg-[#2F5D50]/12 text-[#2F5D50]'
                    : 'bg-[#C85A32]/12 text-[#C85A32]'
                }`}
              >
                {hovered.kind === 'visited' ? (
                  <>
                    <Navigation className="h-3 w-3" /> 已打卡
                  </>
                ) : (
                  <>
                    <Sparkles className="h-3 w-3" /> 旅行计划
                  </>
                )}
              </span>
              <span className="text-[11px] text-[#7A837E]">
                {hovered.kind === 'visited'
                  ? hovered.data.startDate.slice(0, 7)
                  : hovered.data.targetSeason}
              </span>
            </div>
            <h3 className="mt-2 font-serif-editorial text-base font-semibold text-[#1E2421]">
              {hovered.data.city}
              <span className="ml-1.5 text-xs font-normal text-[#7A837E]">
                {hovered.data.country}
              </span>
            </h3>
            <p className="mt-1 line-clamp-2 text-xs leading-relaxed text-[#5C6560]">
              {hovered.kind === 'visited' ? hovered.data.summary : hovered.data.notes}
            </p>
            <div className="mt-2 text-[11px] font-medium text-[#2F5D50]">
              点击标点查看完整手账 →
            </div>
          </div>
        )}
      </div>
    </div>
  );
};
