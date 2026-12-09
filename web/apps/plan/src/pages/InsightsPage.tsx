import { SectionHeader } from '@website/ui';
import { InsightsView } from '../components/InsightsView';
import { useTravelData } from '../state/TravelDataContext';

export function InsightsPage() {
  const { visitedPlaces, travelPlans, profile, exportJson, importJson, resetDemo } = useTravelData();

  return (
    <div className="space-y-6">
      <SectionHeader
        eyebrow="TRAVEL INSIGHTS"
        eyebrowClass="text-[#3B6E8C]"
        title="旅行年度报告与数据管理"
        description="回顾你的步履数据、解锁成就徽章，或导出数据库 JSON 快照备份。"
      />
      <InsightsView
        visitedPlaces={visitedPlaces}
        travelPlans={travelPlans}
        profile={profile}
        onExportJson={() => void exportJson()}
        onImportJson={importJson}
        onResetDemo={() => void resetDemo()}
      />
    </div>
  );
}
