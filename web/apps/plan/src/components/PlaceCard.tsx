import React from 'react';
import { Calendar, MapPin, Star, Users } from 'lucide-react';
import { VisitedPlace } from '../types/travel';
import { SmartImage } from './SmartImage';

interface PlaceCardProps {
  place: VisitedPlace;
  onClick: () => void;
}

export const PlaceCard: React.FC<PlaceCardProps> = ({ place, onClick }) => {
  return (
    <article
      onClick={onClick}
      className="group flex cursor-pointer flex-col overflow-hidden rounded-3xl border border-[#E8E1D5] bg-white shadow-[0_10px_28px_-22px_rgba(30,36,33,0.3)] transition-all duration-300 hover:-translate-y-1 hover:border-[#D5C9B6] hover:shadow-[0_18px_38px_-20px_rgba(30,36,33,0.28)]"
    >
      {/* 封面图区域 */}
      <div className="relative h-52 w-full overflow-hidden">
        <SmartImage
          src={place.coverImage}
          alt={`${place.city} - ${place.country}`}
          fallbackGradient={place.fallbackGradient}
          artworkTheme={place.artworkTheme}
          className="h-full w-full transition-transform duration-700 group-hover:scale-105"
        />
        <div className="pointer-events-none absolute inset-0 bg-gradient-to-t from-black/65 via-black/10 to-transparent" />

        {/* 左上角国家与大洲 */}
        <div className="absolute left-3.5 top-3.5 inline-flex items-center gap-1 rounded-full bg-white/90 px-2.5 py-1 text-[11px] font-medium text-[#1E2421] shadow-sm backdrop-blur-md">
          <MapPin className="h-3 w-3 text-[#2F5D50]" />
          {place.country} · {place.continent}
        </div>

        {/* 右上角星级 */}
        <div className="absolute right-3.5 top-3.5 inline-flex items-center gap-1 rounded-full bg-black/45 px-2.5 py-1 text-[11px] font-medium text-[#F6D379] backdrop-blur-md">
          <Star className="h-3 w-3 fill-[#F6D379]" />
          {place.rating}.0
        </div>

        {/* 左下角城市标题与日期 */}
        <div className="absolute bottom-3.5 left-4 right-4 text-white">
          <h3 className="font-serif-editorial text-2xl font-bold tracking-tight drop-shadow-sm">
            {place.city}
          </h3>
          <div className="mt-1 flex items-center gap-3 text-xs text-white/85">
            <span className="inline-flex items-center gap-1">
              <Calendar className="h-3.5 w-3.5" />
              {place.startDate.replace(/-/g, '.')} · {place.days} 天
            </span>
            <span className="inline-flex items-center gap-1">
              <Users className="h-3.5 w-3.5" />
              {place.companions}
            </span>
          </div>
        </div>
      </div>

      {/* 内容正文 */}
      <div className="flex flex-1 flex-col justify-between p-5">
        <div>
          <p className="line-clamp-2 text-sm leading-relaxed text-[#4E5752]">
            {place.summary}
          </p>

          {/* 亮点预览 */}
          {place.highlights[0] && (
            <div className="mt-3.5 rounded-2xl bg-[#FAF8F4] px-3.5 py-2.5 text-xs text-[#59635D]">
              <span className="font-medium text-[#2F5D50]">难忘瞬间：</span>
              {place.highlights[0]}
            </div>
          )}
        </div>

        {/* 底部标签 */}
        <div className="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-[#F0EAE0] pt-3.5">
          <div className="flex flex-wrap gap-1.5">
            {place.tags.slice(0, 3).map((tag) => (
              <span
                key={tag}
                className="rounded-full bg-[#F3EFE7] px-2.5 py-0.5 text-[11px] font-medium text-[#5C6560]"
              >
                #{tag}
              </span>
            ))}
          </div>
          <span className="text-xs font-medium text-[#C85A32] transition-transform group-hover:translate-x-0.5">
            翻阅手账 →
          </span>
        </div>
      </div>
    </article>
  );
};
