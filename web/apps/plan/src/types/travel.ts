// 领域类型统一来自 OpenAPI 契约（server/api/openapi/plan.yaml）生成的 ../api/schema.d.ts，
// 修改字段请先改契约再执行 npm run gen:api --workspace=@website/plan。
import type { components } from '../api/schema';

type Schemas = components['schemas'];

export type Continent = Schemas['Continent'];
export type PlanStatus = Schemas['PlanStatus'];
export type VisitedPlace = Schemas['VisitedPlace'];
export type ChecklistItem = Schemas['ChecklistItem'];
export type DayItinerary = Schemas['DayItinerary'];
export type TravelPlan = Schemas['TravelPlan'];
export type UserProfile = Schemas['UserProfile'];
export type Insights = Schemas['Insights'];
export type GeocodeCandidate = Schemas['GeocodeCandidate'];
export type GeocodeSearchResult = Schemas['GeocodeSearchResult'];
export type BackupPayload = Schemas['BackupPayload'];

/** 新增足迹弹窗中的预设城市（纯前端数据，不经过接口） */
export interface PresetCity {
  city: string;
  country: string;
  countryCode: string;
  continent: Continent;
  lat: number;
  lng: number;
}
