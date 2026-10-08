import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import type { Project } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';

const DAY = 86_400_000;
export const EVENTS_WINDOW_DAYS = 90;

const LINK = 'font-medium text-brand-secondary underline-offset-4 hover:underline';

/** Upcoming occurrences of the events linked to a project (next 90 days). */
export function EventsTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [from] = useState(() => new Date(Math.floor(Date.now() / DAY) * DAY));
  const to = new Date(from.getTime() + EVENTS_WINDOW_DAYS * DAY);
  const pager = useCursorPagination(project.id);
  const allowed = can(Permissions.eventsRead);
  const query = useQuery({
    queryKey: ['events', 'occurrences', 'project', project.id, from.toISOString(), pager.cursor],
    queryFn: ({ signal }) =>
      listOccurrences(
        {
          project: project.id,
          from: from.toISOString(),
          to: to.toISOString(),
          cursor: pager.cursor,
          limit: 25,
        },
        signal,
      ),
    placeholderData: keepPreviousData,
    enabled: allowed,
  });
  if (!allowed) return <p className="text-sm text-tertiary">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-events-title">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <h3 id="project-events-title" className="font-semibold text-md text-primary">
          {t('projects.events.title', { days: EVENTS_WINDOW_DAYS })}
        </h3>
        <Link to="/app/events" search={{ project: project.id }} className={`${LINK} text-sm`}>
          {t('projects.events.planning')}
        </Link>
      </div>
      <DataTable
        label={t('projects.events.title', { days: EVENTS_WINDOW_DAYS })}
        columns={[
          {
            id: 'title',
            header: t('eventsApp.fields.title'),
            isRowHeader: true,
            cell: (o) =>
              o.busy ? (
                <span className="text-tertiary italic">{t('projects.events.busy')}</span>
              ) : (
                <Link
                  to="/app/events"
                  search={{
                    modal: 'event',
                    id: o.event_id,
                    at: o.recurring ? o.starts_at : undefined,
                  }}
                  className={LINK}
                >
                  {o.title}
                </Link>
              ),
          },
          {
            id: 'when',
            header: t('eventsApp.fields.when'),
            cell: (o) => formatDateTime(o.starts_at, i18n.language),
          },
          {
            id: 'location',
            header: t('eventsApp.fields.location'),
            hideBelow: 'sm',
            cell: (o) => o.location || '—',
          },
        ]}
        rows={query.data?.items}
        getRowId={(o) => o.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('projects.events.empty')} />}
        pagination={pager.props(query.data?.next_cursor)}
      />
    </section>
  );
}
