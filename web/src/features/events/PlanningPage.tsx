import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { EventCalendar } from './calendar/EventCalendar';
import { EventModals } from './calendar/EventModals';
import type { IsoRange } from './calendar/sxEvents';
import { PlanningFilters } from './PlanningFilters';
import { eventKeys, type PlanningView } from './queries';

/** Planning state, kept in the URL. */
export interface PlanningSearch {
  view?: PlanningView;
  from?: string;
  site?: string;
  project?: string;
  mine?: boolean;
  /** Event modal (`event`) or creation modal (`event-new`), see EventModals. */
  modal?: 'event' | 'event-new';
  /** Event id of the `event` modal. */
  id?: string;
  /** Occurrence start of a recurring event (`event` modal). */
  at?: string;
  /** Prefilled slot of the `event-new` modal (`YYYY-MM-DD` or `YYYY-MM-DDTHH:mm`). */
  start?: string;
  end?: string;
}

export interface PlanningPageProps {
  search: PlanningSearch;
  onSearch: (search: PlanningSearch) => void;
}

/** Internal planning: Schedule-X calendar (month / week / day / list), filters and modals. */
export function PlanningPage({ search, onSearch }: PlanningPageProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const sites = useSites();
  const canCreate = can(Permissions.eventsCreate);
  const eventModal = useRouteOverlay('event', { keys: ['at'] });
  const createModal = useRouteOverlay('event-new', { keys: ['start', 'end'] });
  const [range, setRange] = useState<IsoRange | null>(null);
  const filters = { site: search.site, project: search.project, mine: search.mine };
  const query = useQuery({
    queryKey: [...eventKeys.occurrences(), range, filters, adminMode],
    queryFn: ({ signal }) =>
      listOccurrences({ ...(range as IsoRange), ...filters, limit: 500 }, signal),
    enabled: range !== null,
    placeholderData: keepPreviousData,
  });
  const go = (next: Partial<PlanningSearch>) => onSearch({ ...search, ...next });

  return (
    <section aria-labelledby="planning-title" data-ui>
      <PageHeader
        titleId="planning-title"
        title={t('eventsApp.title')}
        description={canCreate ? t('ui.calendar.hint') : undefined}
        actions={
          <>
            <Link
              to="/app/profile"
              hash="calendar"
              className="font-semibold text-brand-secondary text-sm underline-offset-4 hover:underline"
            >
              {t('eventsApp.myFeed')}
            </Link>
            {canCreate && (
              <Button iconLeading={Plus} size="md" onPress={() => createModal.open()}>
                {t('eventsApp.create')}
              </Button>
            )}
          </>
        }
      />
      <div className="legacy-flow">
        <PlanningFilters search={search} onChange={go} sites={sites.data} />
      </div>
      {query.isError && (
        <div className="mb-4">
          <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
        </div>
      )}
      <EventCalendar
        occurrences={query.data?.items ?? []}
        onRangeChange={setRange}
        initialView={search.view}
        initialDate={search.from}
        onOpenEvent={(id, at) => eventModal.open({ id, at })}
        onCreateSlot={canCreate ? (slot) => createModal.open(slot) : undefined}
      />
      <EventModals canCreate={canCreate} />
    </section>
  );
}
