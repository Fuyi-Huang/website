import { SectionHeader } from '@website/ui';
import { PlanBoard } from '../components/PlanBoard';
import { useTravelData } from '../state/TravelDataContext';

export function PlansPage() {
  const { travelPlans, select, openEntryModal, toggleChecklist, convertToVisited } = useTravelData();

  return (
    <div className="space-y-6">
      <SectionHeader
        eyebrow="JOURNEY PLANNER"
        eyebrowClass="text-[#C85A32]"
        title="我的旅行计划"
        description="把想去的地方按阶段规划，出发前逐项打勾，归来后一键点亮足迹地图。"
      />
      <PlanBoard
        plans={travelPlans}
        onSelectPlan={(plan) => select('plan', plan.id)}
        onEditPlan={(plan) => openEntryModal('plan', plan)}
        onToggleChecklist={(planId, itemId) => void toggleChecklist(planId, itemId)}
        onConvertToVisited={(plan) => void convertToVisited(plan)}
        onOpenAddPlan={() => openEntryModal('plan')}
      />
    </div>
  );
}
