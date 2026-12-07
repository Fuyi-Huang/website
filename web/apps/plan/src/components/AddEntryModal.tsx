import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  CheckCircle2,
  Image as ImageIcon,
  Loader2,
  LocateFixed,
  MapPin,
  Pencil,
  Search,
  Sparkles,
  Star,
  Upload,
  X,
} from 'lucide-react';
import { COVER_PRESETS, PRESET_CITIES } from '../data/mockData';
import { GeocodeCandidate, travelApi } from '../api/client';
import {
  Continent,
  PlanStatus,
  PresetCity,
  TravelPlan,
  VisitedPlace,
} from '../types/travel';
import { ArtworkTheme, ScenicArtwork } from './ScenicArtwork';

interface AddEntryModalProps {
  isOpen: boolean;
  initialMode: 'visited' | 'plan';
  editingPlan?: TravelPlan | null;
  onClose: () => void;
  onAddVisited: (place: Omit<VisitedPlace, 'id'>) => Promise<boolean>;
  onAddPlan: (plan: Omit<TravelPlan, 'id'>) => Promise<boolean>;
  onUpdatePlan?: (id: string, plan: Omit<TravelPlan, 'id'>) => Promise<boolean>;
}

const CONTINENTS: Continent[] = ['亚洲', '欧洲', '北美洲', '大洋洲', '非洲', '南美洲'];

const BroomIcon: React.FC<{ className?: string }> = ({ className = 'h-3.5 w-3.5' }) => (
  <svg
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.9"
    strokeLinecap="round"
    strokeLinejoin="round"
    className={className}
    aria-hidden="true"
  >
    <path d="M19.5 3.5 11 12" />
    <path d="m9.6 10.6 3.8 3.8" />
    <path d="M9.6 10.6c-2.2 1.2-4.6 3.9-5.8 7.2l2.9 1.1 1.6-1.9 1.3 2.5c2.2-.8 4.4-2.8 5.2-5.1l-5.2-3.8Z" />
  </svg>
);

export const AddEntryModal: React.FC<AddEntryModalProps> = ({
  isOpen,
  initialMode,
  editingPlan = null,
  onClose,
  onAddVisited,
  onAddPlan,
  onUpdatePlan,
}) => {
  const isEditingPlan = Boolean(editingPlan);
  const [mode, setMode] = useState<'visited' | 'plan'>(initialMode);
  const [citySearch, setCitySearch] = useState('');

  // 通用地点字段
  const [city, setCity] = useState('');
  const [country, setCountry] = useState('中国');
  const [countryCode, setCountryCode] = useState('156');
  const [continent, setContinent] = useState<Continent>('亚洲');
  const [lat, setLat] = useState('30.57');
  const [lng, setLng] = useState('104.06');
  const [coverUrl, setCoverUrl] = useState(COVER_PRESETS[0].url);
  const [coverGradient, setCoverGradient] = useState(COVER_PRESETS[0].gradient);
  const [coverTheme, setCoverTheme] = useState<ArtworkTheme>(COVER_PRESETS[0].theme);
  const [uploadingCover, setUploadingCover] = useState(false);
  const [uploadError, setUploadError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [tagsText, setTagsText] = useState('慢游, 美食, 摄影');

  // 腾讯地图自动地理编码状态
  const [geocoding, setGeocoding] = useState(false);
  const [geoCandidates, setGeoCandidates] = useState<GeocodeCandidate[]>([]);
  const [showSuggestions, setShowSuggestions] = useState(false);
  const [geoStatusText, setGeoStatusText] = useState<string | null>(null);
  const [geoWarning, setGeoWarning] = useState<string | null>(null);
  const autoGeoEnabledRef = useRef(false);
  const geoRequestSeqRef = useRef(0);

  // 已打卡专属字段
  const [startDate, setStartDate] = useState('2026-10-01');
  const [days, setDays] = useState('5');
  const [companions, setCompanions] = useState('独自旅行');
  const [rating, setRating] = useState(5);
  const [budgetSpent, setBudgetSpent] = useState('4500');
  const [summary, setSummary] = useState('');
  const [journal, setJournal] = useState('');
  const [highlightsText, setHighlightsText] = useState('');
  const [favoriteFood, setFavoriteFood] = useState('');

  // 计划专属字段
  const [planTitle, setPlanTitle] = useState('');
  const [planStatus, setPlanStatus] = useState<PlanStatus>('planning');
  const [targetDate, setTargetDate] = useState('');
  const [targetSeason, setTargetSeason] = useState('2027 春季');
  const [estimatedDays, setEstimatedDays] = useState('7');
  const [estimatedBudget, setEstimatedBudget] = useState('8000');
  const [planNotes, setPlanNotes] = useState('');
  const [checklistText, setChecklistText] = useState(
    '预订往返机票\n确定住宿区域\n整理必去景点路线'
  );

  useEffect(() => {
    if (!isOpen) return;
    autoGeoEnabledRef.current = false;
    setCitySearch('');
    setUploadError(null);
    setGeoCandidates([]);
    setShowSuggestions(false);
    setGeoStatusText(null);
    setGeoWarning(null);

    if (editingPlan) {
      setMode('plan');
      setCity(editingPlan.city);
      setCountry(editingPlan.country);
      setCountryCode(editingPlan.countryCode || '');
      setContinent(editingPlan.continent);
      setLat(String(editingPlan.lat));
      setLng(String(editingPlan.lng));
      setCoverUrl(editingPlan.coverImage || '');
      setCoverGradient(editingPlan.fallbackGradient || COVER_PRESETS[0].gradient);
      setCoverTheme(editingPlan.artworkTheme || COVER_PRESETS[0].theme);
      setTagsText((editingPlan.tags ?? []).join(', '));
      setPlanTitle(editingPlan.title);
      setPlanStatus(editingPlan.status);
      setTargetDate(editingPlan.targetDate || '');
      setTargetSeason(editingPlan.targetSeason || '');
      setEstimatedDays(String(editingPlan.estimatedDays));
      setEstimatedBudget(String(editingPlan.estimatedBudget));
      setPlanNotes(editingPlan.notes || '');
      setChecklistText((editingPlan.checklist ?? []).map((item) => item.text).join('\n'));
      return;
    }

    setMode(initialMode);
    setCity('');
    setCountry('中国');
    setCountryCode('156');
    setContinent('亚洲');
    setLat('30.57');
    setLng('104.06');
    setCoverUrl(COVER_PRESETS[0].url);
    setCoverGradient(COVER_PRESETS[0].gradient);
    setCoverTheme(COVER_PRESETS[0].theme);
    setTagsText('慢游, 美食, 摄影');
    setStartDate('2026-10-01');
    setDays('5');
    setCompanions('独自旅行');
    setRating(5);
    setBudgetSpent('4500');
    setSummary('');
    setJournal('');
    setHighlightsText('');
    setFavoriteFood('');
    setPlanTitle('');
    setPlanStatus('planning');
    setTargetDate('');
    setTargetSeason('2027 春季');
    setEstimatedDays('7');
    setEstimatedBudget('8000');
    setPlanNotes('');
    setChecklistText('预订往返机票\n确定住宿区域\n整理必去景点路线');
  }, [initialMode, isOpen, editingPlan]);

  const applyCandidate = (item: GeocodeCandidate, overwriteCityText: boolean) => {
    autoGeoEnabledRef.current = false;
    if (overwriteCityText) {
      setCity(item.city || item.title);
    }
    if (item.country) setCountry(item.country);
    if (item.countryCode) setCountryCode(item.countryCode);
    if (CONTINENTS.includes(item.continent)) {
      setContinent(item.continent);
    }
    setLat(String(item.lat));
    setLng(String(item.lng));
    if (mode === 'plan' && !planTitle.trim()) {
      setPlanTitle(`${item.city || item.title} · 深度漫游计划`);
    }
    const sourceLabel = item.source.startsWith('tencent') ? '腾讯地图' : '内置城市库';
    setGeoStatusText(
      `已通过${sourceLabel}自动定位：${item.title} (${item.lat.toFixed(4)}°, ${item.lng.toFixed(4)}°)`
    );
  };

  const triggerGeocode = async (queryText: string, openDropdown: boolean) => {
    const q = queryText.trim();
    if (q.length < 2) {
      setGeoCandidates([]);
      setShowSuggestions(false);
      return;
    }

    const reqSeq = ++geoRequestSeqRef.current;
    setGeocoding(true);
    setGeoWarning(null);
    try {
      const res = await travelApi.geocode(q);
      if (reqSeq !== geoRequestSeqRef.current) return;

      const items = res.items ?? [];
      setGeoCandidates(items);
      if (res.warning) {
        setGeoWarning(res.warning);
      }

      if (items.length > 0) {
        applyCandidate(items[0], false);
        if (openDropdown && items.length > 1) {
          setShowSuggestions(true);
        } else {
          setShowSuggestions(false);
        }
      } else {
        setGeoStatusText(null);
        setShowSuggestions(false);
      }
    } catch (err) {
      if (reqSeq !== geoRequestSeqRef.current) return;
      setGeoWarning(
        err instanceof Error ? `自动定位失败：${err.message}` : '自动定位服务暂不可用'
      );
    } finally {
      if (reqSeq === geoRequestSeqRef.current) {
        setGeocoding(false);
      }
    }
  };

  // 用户手动输入城市名后防抖 450ms 自动通过后端腾讯地图接口定位经纬度
  useEffect(() => {
    if (!isOpen || !autoGeoEnabledRef.current) return;
    const q = city.trim();
    if (q.length < 2) {
      setGeoCandidates([]);
      setShowSuggestions(false);
      setGeoStatusText(null);
      setGeoWarning(null);
      return;
    }

    const timer = window.setTimeout(() => {
      void triggerGeocode(q, true);
    }, 450);

    return () => window.clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [city, isOpen]);

  const matchedCities = useMemo(() => {
    const q = citySearch.trim().toLowerCase();
    if (!q) return PRESET_CITIES.slice(0, 10);
    return PRESET_CITIES.filter(
      (c) =>
        c.city.toLowerCase().includes(q) ||
        c.country.toLowerCase().includes(q) ||
        c.continent.includes(q)
    ).slice(0, 10);
  }, [citySearch]);

  if (!isOpen) return null;

  const handleClearAll = () => {
    autoGeoEnabledRef.current = false;
    setCitySearch('');
    setCity('');
    setCountry('');
    setCountryCode('');
    setContinent('亚洲');
    setLat('');
    setLng('');
    setCoverUrl('');
    setCoverGradient(COVER_PRESETS[0].gradient);
    setCoverTheme(COVER_PRESETS[0].theme);
    setUploadError(null);
    setGeoCandidates([]);
    setShowSuggestions(false);
    setGeoStatusText(null);
    setGeoWarning(null);
    setTagsText('');
    setStartDate('');
    setDays('');
    setCompanions('');
    setRating(5);
    setBudgetSpent('');
    setSummary('');
    setJournal('');
    setHighlightsText('');
    setFavoriteFood('');
    setPlanTitle('');
    setPlanStatus('planning');
    setTargetDate('');
    setTargetSeason('');
    setEstimatedDays('');
    setEstimatedBudget('');
    setPlanNotes('');
    setChecklistText('');
  };

  const applyPresetCity = (preset: PresetCity) => {
    autoGeoEnabledRef.current = false;
    setCity(preset.city);
    setCountry(preset.country);
    setCountryCode(preset.countryCode);
    setContinent(preset.continent);
    setLat(String(preset.lat));
    setLng(String(preset.lng));
    setShowSuggestions(false);
    setGeoWarning(null);
    setGeoStatusText(
      `已填充预设坐标：${preset.city} (${preset.lat.toFixed(4)}°, ${preset.lng.toFixed(4)}°)`
    );
    if (!planTitle) {
      setPlanTitle(`${preset.city} · 深度漫游计划`);
    }
  };

  const handleImageUpload: React.ChangeEventHandler<HTMLInputElement> = async (e) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setUploadError(null);
    setUploadingCover(true);
    try {
      const uploadedUrl = await travelApi.uploadCover(file);
      setCoverUrl(uploadedUrl);
    } catch (err) {
      setUploadError(
        err instanceof Error ? err.message : '封面上传失败，请确认后端服务已启动'
      );
    } finally {
      setUploadingCover(false);
      e.target.value = '';
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const cleanCity = city.trim();
    if (!cleanCity || submitting) return;

    const tags = tagsText
      .split(/[,，\s]+/)
      .map((t) => t.replace(/^#/, '').trim())
      .filter(Boolean);

    const parsedLat = Number.isFinite(parseFloat(lat)) ? parseFloat(lat) : 31.23;
    const parsedLng = Number.isFinite(parseFloat(lng)) ? parseFloat(lng) : 121.47;

    setSubmitting(true);
    try {
      let ok = false;
      if (mode === 'visited') {
        const effectiveStartDate = startDate || new Date().toISOString().slice(0, 10);
        const numDays = Math.max(1, parseInt(days, 10) || 4);
        const start = new Date(`${effectiveStartDate}T00:00:00`);
        const end = new Date(start.getTime() + (numDays - 1) * 86400000);
        const endDate = Number.isNaN(end.getTime())
          ? effectiveStartDate
          : end.toISOString().slice(0, 10);

        const highlights = highlightsText
          .split('\n')
          .map((s) => s.trim())
          .filter(Boolean);

        const newPlace: Omit<VisitedPlace, 'id'> = {
          city: cleanCity,
          country: country.trim() || '未知国家',
          countryCode,
          continent,
          lat: parsedLat,
          lng: parsedLng,
          startDate: effectiveStartDate,
          endDate,
          days: numDays,
          rating,
          companions: companions.trim() || '自由行',
          budgetSpent: parseInt(budgetSpent, 10) || undefined,
          coverImage: coverUrl,
          fallbackGradient: coverGradient,
          artworkTheme: coverTheme,
          tags: tags.length > 0 ? tags : ['旅行记录'],
          summary:
            summary.trim() || `在 ${cleanCity} 度过了难忘的 ${numDays} 天旅程。`,
          journal:
            journal.trim() ||
            summary.trim() ||
            `把关于 ${cleanCity} 的风与光影，收藏进个人足迹地图里。`,
          highlights:
            highlights.length > 0 ? highlights : [`漫步 ${cleanCity} 街头感受当地氛围`],
          favoriteFood: favoriteFood.trim() || undefined,
        };
        ok = await onAddVisited(newPlace);
      } else {
        const remainingOld = editingPlan ? [...(editingPlan.checklist ?? [])] : [];
        const checklist = checklistText
          .split('\n')
          .map((s) => s.trim())
          .filter(Boolean)
          .map((text, idx) => {
            const matchIdx = remainingOld.findIndex((item) => item.text === text);
            if (matchIdx >= 0) {
              const [matched] = remainingOld.splice(matchIdx, 1);
              return { id: matched.id, text, done: matched.done };
            }
            return {
              id: `c-${Date.now()}-${idx}`,
              text,
              done: false,
            };
          });

        const parsedBudget = parseInt(estimatedBudget, 10);
        const nextPlan: Omit<TravelPlan, 'id'> = {
          title: planTitle.trim() || `${cleanCity} · 旅行计划`,
          city: cleanCity,
          country: country.trim() || '未知国家',
          countryCode,
          continent,
          lat: parsedLat,
          lng: parsedLng,
          status: planStatus,
          targetDate: targetDate || undefined,
          targetSeason: targetSeason.trim() || '待定季节',
          estimatedDays: Math.max(1, parseInt(estimatedDays, 10) || 5),
          estimatedBudget: Number.isFinite(parsedBudget) ? Math.max(0, parsedBudget) : 5000,
          coverImage: coverUrl,
          fallbackGradient: coverGradient,
          artworkTheme: coverTheme,
          tags: tags.length > 0 ? tags : ['心愿之旅'],
          notes:
            planNotes.trim() || `期待前往 ${cleanCity}，探索不一样的风景与美食。`,
          checklist,
          itinerary: editingPlan
            ? editingPlan.itinerary
            : [
                {
                  day: 1,
                  title: `抵达 ${cleanCity} · 城市初印象`,
                  activities: ['办理入住稍作休整', '漫步核心街区品尝地道晚餐'],
                },
              ],
        };
        if (editingPlan && onUpdatePlan) {
          ok = await onUpdatePlan(editingPlan.id, nextPlan);
        } else {
          ok = await onAddPlan(nextPlan);
        }
      }

      if (ok) {
        onClose();
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div
        onClick={onClose}
        className="fixed inset-0 bg-[#1E2421]/50 backdrop-blur-[2px]"
      />

      <div className="relative z-10 flex max-h-[90vh] w-full max-w-2xl flex-col overflow-hidden rounded-3xl border border-[#E6DFD3] bg-[#FAF8F4] shadow-2xl">
        {/* 头部与模式切换 */}
        <div className="flex items-center justify-between border-b border-[#E8E1D5] bg-white px-6 py-4">
          {isEditingPlan ? (
            <div className="inline-flex items-center gap-1.5 rounded-full bg-[#C85A32] px-4 py-1.5 text-xs font-semibold text-white shadow-sm">
              <Pencil className="h-3.5 w-3.5" />
              更新旅行计划
            </div>
          ) : (
            <div className="flex items-center gap-2 rounded-full bg-[#F3EFE7] p-1">
              <button
                type="button"
                onClick={() => setMode('visited')}
                className={`inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-xs font-semibold transition ${
                  mode === 'visited'
                    ? 'bg-[#2F5D50] text-white shadow-sm'
                    : 'text-[#5C6560] hover:text-[#1E2421]'
                }`}
              >
                <MapPin className="h-3.5 w-3.5" />
                记录已打卡足迹
              </button>
              <button
                type="button"
                onClick={() => setMode('plan')}
                className={`inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-xs font-semibold transition ${
                  mode === 'plan'
                    ? 'bg-[#C85A32] text-white shadow-sm'
                    : 'text-[#5C6560] hover:text-[#1E2421]'
                }`}
              >
                <Sparkles className="h-3.5 w-3.5" />
                新建旅行计划
              </button>
            </div>
          )}

          <button
            type="button"
            onClick={onClose}
            className="flex h-8 w-8 items-center justify-center rounded-full text-[#6B746F] hover:bg-[#F2EDE4]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* 表单内容 */}
        <form
          onSubmit={handleSubmit}
          className="flex-1 space-y-5 overflow-y-auto px-6 py-5"
        >
          {/* 快速选择预设城市 */}
          <div className="rounded-2xl border border-[#E8E1D5] bg-white p-4">
            <label className="text-xs font-semibold text-[#1E2421]">
              快速选择热门城市（自动填充国家与地图坐标）
            </label>
            <div className="relative mt-2">
              <Search className="pointer-events-none absolute left-3 top-2.5 h-3.5 w-3.5 text-[#8C948F]" />
              <input
                value={citySearch}
                onChange={(e) => setCitySearch(e.target.value)}
                placeholder="搜城市或国家，如：成都、东京、巴黎、悉尼..."
                className="w-full rounded-full border border-[#E4DDD0] bg-[#FAF8F4] py-2 pl-8 pr-4 text-xs outline-none focus:border-[#2F5D50]"
              />
            </div>
            <div className="mt-2.5 flex flex-wrap gap-1.5">
              {matchedCities.map((c) => (
                <button
                  key={`${c.city}-${c.country}`}
                  type="button"
                  onClick={() => applyPresetCity(c)}
                  className={`rounded-full border px-2.5 py-1 text-[11px] font-medium transition ${
                    city === c.city
                      ? 'border-[#2F5D50] bg-[#2F5D50] text-white'
                      : 'border-[#E6DFD3] bg-[#FAF8F4] text-[#4C5550] hover:border-[#2F5D50]/50'
                  }`}
                >
                  {c.city} · {c.country}
                </button>
              ))}
            </div>
          </div>

          {/* 地点基本信息 + 自动定位联想 */}
          <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-3">
            <div className="relative">
              <label className="text-xs font-medium text-[#4C5550]">
                城市 / 目的地 *
              </label>
              <div className="relative mt-1">
                <input
                  required
                  value={city}
                  onChange={(e) => {
                    autoGeoEnabledRef.current = true;
                    setCity(e.target.value);
                  }}
                  onFocus={() => {
                    if (geoCandidates.length > 1) setShowSuggestions(true);
                  }}
                  placeholder="输入城市自动获取经纬度，如：深圳"
                  className="w-full rounded-xl border border-[#E2DACD] bg-white py-2 pl-3 pr-8 text-sm outline-none focus:border-[#2F5D50]"
                />
                <button
                  type="button"
                  onClick={() => void triggerGeocode(city, true)}
                  disabled={geocoding || city.trim().length < 2}
                  title="通过腾讯地图立即定位坐标"
                  className="absolute right-2 top-2 flex h-6 w-6 items-center justify-center rounded-lg text-[#2F5D50] transition hover:bg-[#EEF4F1] disabled:opacity-40"
                >
                  {geocoding ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <LocateFixed className="h-3.5 w-3.5" />
                  )}
                </button>
              </div>

              {/* 候选地点下拉联想 */}
              {showSuggestions && geoCandidates.length > 0 && (
                <div className="absolute left-0 right-0 top-full z-20 mt-1 max-h-48 overflow-y-auto rounded-2xl border border-[#E2DACD] bg-white p-1.5 shadow-xl sm:w-80">
                  <div className="flex items-center justify-between px-2.5 py-1 text-[10px] text-[#8C948F]">
                    <span>选择精准坐标点</span>
                    <button
                      type="button"
                      onClick={() => setShowSuggestions(false)}
                      className="hover:text-[#1E2421]"
                    >
                      收起
                    </button>
                  </div>
                  {geoCandidates.map((item, idx) => (
                    <button
                      key={`${item.title}-${item.lat}-${idx}`}
                      type="button"
                      onClick={() => {
                        applyCandidate(item, true);
                        setShowSuggestions(false);
                      }}
                      className="flex w-full items-start justify-between gap-2 rounded-xl px-2.5 py-2 text-left transition hover:bg-[#FAF8F4]"
                    >
                      <div className="min-w-0">
                        <div className="truncate text-xs font-semibold text-[#1E2421]">
                          {item.title}
                        </div>
                        <div className="truncate text-[11px] text-[#7A837E]">
                          {item.address || `${item.city} · ${item.country}`}
                        </div>
                      </div>
                      <span className="shrink-0 font-mono text-[10px] text-[#2F5D50]">
                        {item.lat.toFixed(2)}, {item.lng.toFixed(2)}
                      </span>
                    </button>
                  ))}
                </div>
              )}
            </div>

            <div>
              <label className="text-xs font-medium text-[#4C5550]">国家 / 地区</label>
              <input
                value={country}
                onChange={(e) => setCountry(e.target.value)}
                placeholder="例如：中国 / 日本"
                className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#2F5D50]"
              />
            </div>

            <div>
              <label className="text-xs font-medium text-[#4C5550]">大洲</label>
              <select
                value={continent}
                onChange={(e) => setContinent(e.target.value as Continent)}
                className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#2F5D50]"
              >
                {CONTINENTS.map((c) => (
                  <option key={c} value={c}>
                    {c}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {/* 坐标微调 + 自动定位状态反馈 */}
          <div className="space-y-2">
            {(geocoding || geoStatusText || geoWarning) && (
              <div className="flex flex-wrap items-center gap-2 text-[11px]">
                {geocoding && (
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-[#EEF4F1] px-3 py-1 text-[#2F5D50]">
                    <Loader2 className="h-3 w-3 animate-spin" />
                    正在通过腾讯地图自动解析经纬度...
                  </span>
                )}
                {!geocoding && geoStatusText && (
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-[#EEF4F1] px-3 py-1 text-[#2F5D50]">
                    <CheckCircle2 className="h-3 w-3" />
                    {geoStatusText}
                  </span>
                )}
                {!geocoding && geoWarning && (
                  <span className="rounded-full bg-[#FDF3E7] px-3 py-1 text-[#9C5B20]">
                    {geoWarning}
                  </span>
                )}
              </div>
            )}

            <div className="grid grid-cols-2 gap-3.5">
              <div>
                <label className="text-xs font-medium text-[#4C5550]">
                  纬度 Latitude（输入城市自动更新）
                </label>
                <input
                  value={lat}
                  onChange={(e) => setLat(e.target.value)}
                  placeholder="自动解析或手动输入"
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                />
              </div>
              <div>
                <label className="text-xs font-medium text-[#4C5550]">
                  经度 Longitude
                </label>
                <input
                  value={lng}
                  onChange={(e) => setLng(e.target.value)}
                  placeholder="自动解析或手动输入"
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                />
              </div>
            </div>
          </div>

          {/* 模式专属字段 */}
          {mode === 'visited' ? (
            <>
              <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-4">
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">出发日期</label>
                  <input
                    type="date"
                    value={startDate}
                    onChange={(e) => setStartDate(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-2.5 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">游玩天数</label>
                  <input
                    type="number"
                    min={1}
                    value={days}
                    onChange={(e) => setDays(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">同行人</label>
                  <input
                    value={companions}
                    onChange={(e) => setCompanions(e.target.value)}
                    placeholder="独自 / 好友 / 家人"
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">花费（元）</label>
                  <input
                    type="number"
                    value={budgetSpent}
                    onChange={(e) => setBudgetSpent(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
              </div>

              <div>
                <label className="text-xs font-medium text-[#4C5550]">心动评分</label>
                <div className="mt-1.5 flex items-center gap-1.5">
                  {[1, 2, 3, 4, 5].map((star) => (
                    <button
                      key={star}
                      type="button"
                      onClick={() => setRating(star)}
                      className="rounded-lg p-1 transition hover:bg-[#EFEAE0]"
                    >
                      <Star
                        className={`h-5 w-5 ${
                          star <= rating
                            ? 'fill-[#C98F2C] text-[#C98F2C]'
                            : 'text-[#CFC7B8]'
                        }`}
                      />
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <label className="text-xs font-medium text-[#4C5550]">
                  一句话印象（展示在画报卡片上）
                </label>
                <input
                  value={summary}
                  onChange={(e) => setSummary(e.target.value)}
                  placeholder="例如：海风里夹着麦芽香气，沿着八大关老街走了一整个下午。"
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#2F5D50]"
                />
              </div>

              <div>
                <label className="text-xs font-medium text-[#4C5550]">旅行随笔</label>
                <textarea
                  rows={3}
                  value={journal}
                  onChange={(e) => setJournal(e.target.value)}
                  placeholder="写下这段旅程的故事、天气、偶遇的小店或心情..."
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#2F5D50]"
                />
              </div>

              <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">
                    难忘瞬间（每行一条）
                  </label>
                  <textarea
                    rows={2}
                    value={highlightsText}
                    onChange={(e) => setHighlightsText(e.target.value)}
                    placeholder="日落时分的沿海步道&#10;藏在巷子里的手冲咖啡"
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">
                    最爱美食 & 记忆标签
                  </label>
                  <input
                    value={favoriteFood}
                    onChange={(e) => setFavoriteFood(e.target.value)}
                    placeholder="最爱美食（选填）"
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                  <input
                    value={tagsText}
                    onChange={(e) => setTagsText(e.target.value)}
                    placeholder="标签，逗号分隔：海滨, 徒步, 咖啡馆"
                    className="mt-2 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#2F5D50]"
                  />
                </div>
              </div>
            </>
          ) : (
            <>
              <div>
                <label className="text-xs font-medium text-[#4C5550]">计划主题名称</label>
                <input
                  value={planTitle}
                  onChange={(e) => setPlanTitle(e.target.value)}
                  placeholder="例如：北海道冬季雪国列车巡礼"
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#C85A32]"
                />
              </div>

              <div className="grid grid-cols-2 gap-3.5 sm:grid-cols-4">
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">计划阶段</label>
                  <select
                    value={planStatus}
                    onChange={(e) => setPlanStatus(e.target.value as PlanStatus)}
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-2.5 py-2 text-xs outline-none focus:border-[#C85A32]"
                  >
                    <option value="upcoming">即将出发</option>
                    <option value="planning">路线筹备中</option>
                    <option value="wishlist">心愿清单</option>
                  </select>
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">
                    预计日期（选填）
                  </label>
                  <input
                    type="date"
                    value={targetDate}
                    onChange={(e) => setTargetDate(e.target.value)}
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-2.5 py-2 text-xs outline-none focus:border-[#C85A32]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">目标季节</label>
                  <input
                    value={targetSeason}
                    onChange={(e) => setTargetSeason(e.target.value)}
                    placeholder="2027 秋季"
                    className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#C85A32]"
                  />
                </div>
                <div>
                  <label className="text-xs font-medium text-[#4C5550]">
                    预计天数 / 预算
                  </label>
                  <div className="mt-1 flex gap-1.5">
                    <input
                      type="number"
                      min={1}
                      value={estimatedDays}
                      onChange={(e) => setEstimatedDays(e.target.value)}
                      className="w-16 rounded-xl border border-[#E2DACD] bg-white px-2 py-2 text-xs outline-none"
                      title="预计天数"
                    />
                    <input
                      type="number"
                      value={estimatedBudget}
                      onChange={(e) => setEstimatedBudget(e.target.value)}
                      className="min-w-0 flex-1 rounded-xl border border-[#E2DACD] bg-white px-2 py-2 text-xs outline-none"
                      title="预计预算(元)"
                    />
                  </div>
                </div>
              </div>

              <div>
                <label className="text-xs font-medium text-[#4C5550]">
                  出行灵感与备注
                </label>
                <textarea
                  rows={2}
                  value={planNotes}
                  onChange={(e) => setPlanNotes(e.target.value)}
                  placeholder="为什么想去这里？有什么特别想体验的季节限定风景？"
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-sm outline-none focus:border-[#C85A32]"
                />
              </div>

              <div>
                <label className="text-xs font-medium text-[#4C5550]">
                  行前准备清单（每行一项）
                </label>
                <textarea
                  rows={3}
                  value={checklistText}
                  onChange={(e) => setChecklistText(e.target.value)}
                  className="mt-1 w-full rounded-xl border border-[#E2DACD] bg-white px-3 py-2 text-xs outline-none focus:border-[#C85A32]"
                />
              </div>
            </>
          )}

          {/* 封面图选择或上传 */}
          <div className="rounded-2xl border border-[#E8E1D5] bg-white p-4">
            <div className="flex items-center justify-between">
              <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-[#1E2421]">
                <ImageIcon className="h-3.5 w-3.5 text-[#2F5D50]" />
                封面氛围图（可选内置风景或上传本地照片）
              </span>
              <label className="inline-flex cursor-pointer items-center gap-1 rounded-full bg-[#F3EFE7] px-3 py-1 text-[11px] font-medium text-[#1E2421] hover:bg-[#E7E0D3]">
                <Upload className="h-3 w-3" />
                {uploadingCover ? '上传中...' : '上传本地图片'}
                <input
                  type="file"
                  accept="image/*"
                  disabled={uploadingCover}
                  onChange={handleImageUpload}
                  className="hidden"
                />
              </label>
            </div>
            {uploadError && (
              <p className="mt-2 text-xs text-[#B24D28]">{uploadError}</p>
            )}
            {coverUrl && (
              <div className="mt-2 flex items-center justify-between rounded-xl bg-[#FAF8F4] px-3 py-1.5 text-[11px] text-[#2F5D50]">
                <span className="truncate">已上传封面：{coverUrl}</span>
                <button
                  type="button"
                  onClick={() => setCoverUrl('')}
                  className="ml-2 shrink-0 text-[#8C948F] hover:text-[#1E2421]"
                >
                  清除
                </button>
              </div>
            )}
            <div className="mt-3 grid grid-cols-4 gap-2">
              {COVER_PRESETS.map((preset) => (
                <button
                  key={preset.name}
                  type="button"
                  onClick={() => {
                    setCoverUrl(preset.url);
                    setCoverGradient(preset.gradient);
                    setCoverTheme(preset.theme);
                  }}
                  className={`group relative h-16 overflow-hidden rounded-xl border-2 transition ${
                    !coverUrl && coverTheme === preset.theme
                      ? 'border-[#C85A32] ring-2 ring-[#C85A32]/25'
                      : 'border-transparent'
                  }`}
                  style={{ background: preset.gradient }}
                >
                  <div className="h-full w-full transition group-hover:scale-105">
                    <ScenicArtwork theme={preset.theme} />
                  </div>
                  <span className="absolute inset-x-0 bottom-0 bg-black/45 py-0.5 text-[10px] text-white">
                    {preset.name}
                  </span>
                </button>
              ))}
            </div>
          </div>

          {/* 底部提交 */}
          <div className="flex flex-wrap items-center justify-end gap-2.5 pt-2">
            <button
              type="button"
              onClick={handleClearAll}
              disabled={submitting}
              className="inline-flex items-center gap-1.5 rounded-full border border-[#E4DDD0] bg-[#FAF8F4] px-4 py-2.5 text-xs font-medium text-[#7A6B5D] transition hover:border-[#C85A32]/40 hover:bg-[#F4ECE4] hover:text-[#B24D28] disabled:opacity-50"
            >
              <BroomIcon className="h-3.5 w-3.5" />
              一键清空
            </button>
            <button
              type="button"
              onClick={onClose}
              className="rounded-full border border-[#DFD7CA] bg-white px-5 py-2.5 text-xs font-medium text-[#5C6560] hover:bg-[#F3EFE7]"
            >
              取消
            </button>
            <button
              type="submit"
              disabled={submitting || uploadingCover}
              className={`rounded-full px-6 py-2.5 text-xs font-semibold text-white shadow-sm transition disabled:opacity-60 ${
                mode === 'visited'
                  ? 'bg-[#2F5D50] hover:bg-[#23483E]'
                  : 'bg-[#C85A32] hover:bg-[#B24D28]'
              }`}
            >
              {submitting
                ? '保存中...'
                : isEditingPlan
                ? '保存计划更新'
                : mode === 'visited'
                ? '点亮这座城市'
                : '加入我的旅行计划'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
