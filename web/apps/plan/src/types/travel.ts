import type { ArtworkTheme } from '../components/ScenicArtwork';

export type Continent = '亚洲' | '欧洲' | '北美洲' | '大洋洲' | '非洲' | '南美洲';

export type PlanStatus = 'upcoming' | 'planning' | 'wishlist';

export interface VisitedPlace {
  id: string;
  city: string;
  country: string;
  countryCode: string; // ISO 3166-1 numeric code (e.g. "156" for China, "392" for Japan)
  continent: Continent;
  lat: number;
  lng: number;
  startDate: string; // YYYY-MM-DD
  endDate: string;   // YYYY-MM-DD
  days: number;
  rating: number; // 1 - 5
  companions: string;
  budgetSpent?: number; // RMB
  coverImage: string;
  fallbackGradient: string;
  artworkTheme?: ArtworkTheme;
  tags: string[];
  summary: string;
  journal: string;
  highlights: string[];
  favoriteFood?: string;
}

export interface ChecklistItem {
  id: string;
  text: string;
  done: boolean;
}

export interface DayItinerary {
  id?: string;
  day: number;
  title: string;
  activities: string[];
}

export interface TravelPlan {
  id: string;
  title: string;
  city: string;
  country: string;
  countryCode: string;
  continent: Continent;
  lat: number;
  lng: number;
  status: PlanStatus;
  targetDate?: string; // YYYY-MM-DD (upcoming/planning 可填具体日期)
  targetSeason: string; // 如 "2027 秋季"
  estimatedDays: number;
  estimatedBudget: number; // RMB
  coverImage: string;
  fallbackGradient: string;
  artworkTheme?: ArtworkTheme;
  tags: string[];
  notes: string;
  checklist: ChecklistItem[];
  itinerary: DayItinerary[];
}

export interface UserProfile {
  name: string;
  tagline: string;
  homeCity: string;
  homeLat: number;
  homeLng: number;
  annualGoalCities: number;
}

export interface PresetCity {
  city: string;
  country: string;
  countryCode: string;
  continent: Continent;
  lat: number;
  lng: number;
}

export type ActiveTab = 'explore' | 'visited' | 'plans' | 'insights';
