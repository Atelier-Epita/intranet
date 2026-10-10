import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { CalendarPlus01, Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import type { Occurrence } from '../../api/eventTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { useSites } from '../members/queries';
import { EventCalendar } from './calendar/EventCalendar';
import { type EventModalName, EventModals } from './calendar/EventModals';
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
  /** Open modal, see EventModals. */
  modal?: EventModalName;
  /** Event id of the `event` and `event-edit` modals. */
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
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const sites = useSites();
  const canCreate = can(Permissions.eventsCreate);
  const eventModal = useRouteOverlay('event', { keys: ['at'] });
  const createModal = useRouteOverlay('event-new', { keys: ['start', 'end'] });
  const feedModal = useRouteOverlay('calendar-feed');
  const [range, setRange] = useState<IsoRange | null>(null);
  const filters = { site: search.site, project: search.project, mine: search.mine };
  const query = useQuery({
    queryKey: [...eventKeys.occurrences(), range, filters, adminMode],
    queryFn: async ({ signal }) => {
      const items: Occurrence[] = [];
      let cursor: string | undefined;
      do {
        const page = await listOccurrences(
          { ...(range as IsoRange), ...filters, limit: 200, cursor },
          signal,
        );
        items.push(...page.items);
        cursor = page.next_cursor;
      } while (cursor && !signal.aborted);
      return { items };
    },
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
            <Button
              color="secondary"
              size="md"
              iconLeading={CalendarPlus01}
              onPress={() => feedModal.open()}
            >
              {t('eventsApp.myFeed')}
            </Button>
            {canCreate && (
              <Button iconLeading={Plus} size="md" onPress={() => createModal.open()}>
                {t('eventsApp.create')}
              </Button>
            )}
          </>
        }
      />
      <PlanningFilters search={search} onChange={go} sites={sites.data} />
      {query.isError && (
        <div className="mb-4">
          <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
        </div>
      )}
      <EventCalendar
        key={i18n.language}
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
