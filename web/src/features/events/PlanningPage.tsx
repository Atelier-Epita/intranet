import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import type { Occurrence } from '../../api/eventTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { EventList } from '../../components/EventList';
import { Pagination } from '../../components/Pagination';
import { addDays, dayRange, formatDay, isoDay, startOfDayIso } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useSites } from '../members/queries';
import styles from './Events.module.css';
import { PlanningFilters } from './PlanningFilters';
import { eventKeys, type PlanningView, VIEW_DAYS, VIEWS, weekStart } from './queries';

/** Planning state, kept in the URL. */
export interface PlanningSearch {
  view?: PlanningView;
  from?: string;
  site?: string;
  project?: string;
  mine?: boolean;
  /** Event modal (`event`) or creation modal (`event-new`), see EventCalendar. */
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

/** Internal planning: agenda (5 days) or week view, filters and navigation. */
export function PlanningPage({ search, onSearch }: PlanningPageProps) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const sites = useSites();
  const view = search.view ?? 'list';
  const length = VIEW_DAYS[view];
  const today = isoDay(new Date());
  const anchor = search.from ?? today;
  const from = view === 'week' ? weekStart(anchor) : anchor;
  const days = dayRange(from, length);
  const filters = { site: search.site, project: search.project, mine: search.mine };
  const range = { from: startOfDayIso(from), to: startOfDayIso(addDays(from, length)) };
  const pager = useCursorPagination(JSON.stringify([range, filters]));
  const query = useQuery({
    queryKey: [...eventKeys.occurrences(), range, filters, pager.cursor, adminMode],
    queryFn: ({ signal }) =>
      listOccurrences({ ...range, ...filters, limit: 200, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const go = (next: Partial<PlanningSearch>) => onSearch({ ...search, ...next });
  const siteName = (id: string) => sites.data?.find((s) => s.id === id)?.name ?? id;

  return (
    <section aria-labelledby="planning-title">
      <div className="page-header">
        <h1 id="planning-title">{t('eventsApp.title')}</h1>
        <div className="actions">
          {can(Permissions.eventsCreate) && (
            <Link to="/app/events/new" className="button button-primary">
              {t('eventsApp.create')}
            </Link>
          )}
          <Link to="/app/profile" hash="calendar" className="button">
            {t('eventsApp.myFeed')}
          </Link>
        </div>
      </div>
      <div className={styles.toolbar}>
        <fieldset className={styles.views}>
          <legend className="visually-hidden">{t('eventsApp.views.label')}</legend>
          {VIEWS.map((v) => (
            <button
              key={v}
              type="button"
              className={v === view ? 'button button-primary' : 'button'}
              aria-pressed={v === view}
              onClick={() => go({ view: v })}
            >
              {t(`eventsApp.views.${v}`)}
            </button>
          ))}
        </fieldset>
        <div className="actions">
          <button
            type="button"
            className="button"
            onClick={() => go({ from: addDays(from, -length) })}
          >
            <span aria-hidden="true">←</span> {t('eventsApp.earlier')}
          </button>
          <button type="button" className="button" onClick={() => go({ from: undefined })}>
            {t('eventsApp.today')}
          </button>
          <button
            type="button"
            className="button"
            onClick={() => go({ from: addDays(from, length) })}
          >
            {t('eventsApp.later')} <span aria-hidden="true">→</span>
          </button>
        </div>
        <p className={styles.period} aria-live="polite">
          {t('events.period', {
            from: formatDay(from, i18n.language),
            to: formatDay(days[days.length - 1] ?? from, i18n.language),
          })}
        </p>
      </div>
      <PlanningFilters search={search} onChange={go} sites={sites.data} />
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <EventList
              events={page.items}
              days={days}
              today={today}
              headingLevel="h2"
              layout={view === 'list' ? 'list' : 'grid'}
              siteName={siteName}
              renderTitle={(o) => <OccurrenceLink occurrence={o} />}
              renderExtra={(o) => <OccurrenceBadges occurrence={o} />}
            />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function OccurrenceLink({ occurrence: o }: { occurrence: Occurrence }) {
  return (
    <Link
      to="/app/events/$eventId"
      params={{ eventId: o.event_id }}
      search={o.recurring ? { at: o.starts_at } : {}}
    >
      {o.title}
    </Link>
  );
}

function OccurrenceBadges({ occurrence: o }: { occurrence: Occurrence }) {
  const { t } = useTranslation();
  if (o.visibility !== 'private' && !o.recurring) return null;
  return (
    <p className={styles.badges}>
      {o.visibility === 'private' && <span className="badge">{t('eventsApp.private')}</span>}
      {o.recurring && <span className="badge">{t('eventsApp.recurring')}</span>}
    </p>
  );
}
