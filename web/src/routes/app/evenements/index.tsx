import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { PlanningPage, type PlanningSearch } from '../../../features/events/PlanningPage';
import { VIEWS } from '../../../features/events/queries';
import { isIsoDay } from '../../../lib/dates';
import { Permissions } from '../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export const Route = createFileRoute('/app/evenements/')({
  beforeLoad: guard(Permissions.eventsRead),
  validateSearch: (search: Record<string, unknown>): PlanningSearch => ({
    view: VIEWS.find((v) => v === search.view),
    from: isIsoDay(search.from) ? search.from : undefined,
    site: str(search.site),
    project: str(search.project),
    mine: search.mine === true || search.mine === 'true' ? true : undefined,
  }),
  component: PlanningRoute,
});

function PlanningRoute() {
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  return <PlanningPage search={search} onSearch={(next) => navigate({ search: next })} />;
}
