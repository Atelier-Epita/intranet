import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { PlanningPage, type PlanningSearch } from '../../../features/events/PlanningPage';
import { EVENT_MODALS, VIEWS } from '../../../features/events/search';
import { isIsoDay } from '../../../lib/dates';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';
import { searchText } from '../../../lib/searchText';

export const Route = createFileRoute('/app/events/')({
  head: memberHead('eventsApp.title'),
  beforeLoad: guard(Permissions.eventsRead),
  validateSearch: (search: Record<string, unknown>): PlanningSearch => ({
    view: VIEWS.find((v) => v === search.view),
    from: isIsoDay(search.from) ? search.from : undefined,
    site: searchText(search.site),
    project: searchText(search.project),
    mine: search.mine === true || search.mine === 'true' ? true : undefined,
    modal: EVENT_MODALS.find((m) => m === search.modal),
    id: searchText(search.id),
    at: searchText(search.at),
    start: searchText(search.start),
    end: searchText(search.end),
  }),
  component: PlanningRoute,
});

function PlanningRoute() {
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  return <PlanningPage search={search} onSearch={(next) => navigate({ search: next })} />;
}
