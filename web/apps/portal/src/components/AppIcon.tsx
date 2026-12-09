import {
  AppWindow,
  BarChart3,
  BookOpen,
  Briefcase,
  Calendar,
  Camera,
  Code2,
  Compass,
  Gamepad2,
  Heart,
  Map,
  MapPinned,
  Music,
  NotebookPen,
  Plane,
  Settings,
  ShieldCheck,
  Sparkles,
  Users,
  Wallet,
  type LucideIcon,
} from 'lucide-react';

/** 管理端可选的入口图标（lucide 图标名 → 组件）。按需引入，避免打包整个图标库。 */
export const APP_ICONS: Record<string, LucideIcon> = {
  'app-window': AppWindow,
  compass: Compass,
  map: Map,
  'map-pinned': MapPinned,
  plane: Plane,
  'notebook-pen': NotebookPen,
  'book-open': BookOpen,
  calendar: Calendar,
  wallet: Wallet,
  camera: Camera,
  music: Music,
  'gamepad-2': Gamepad2,
  'bar-chart-3': BarChart3,
  'shield-check': ShieldCheck,
  settings: Settings,
  users: Users,
  heart: Heart,
  sparkles: Sparkles,
  briefcase: Briefcase,
  'code-2': Code2,
};

export function AppIcon({ name, className = 'h-5 w-5' }: { name: string; className?: string }) {
  const Icon = APP_ICONS[name] ?? AppWindow;
  return <Icon className={className} />;
}
