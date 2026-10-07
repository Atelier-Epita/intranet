import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';

const DAY = 86_400_000;
export const EVENTS_WINDOW_DAYS = 90;

/** Upcoming occurrences of the events linked to a project (next 90 days). */
export function EventsTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [from] = useState(() => new Date(Math.floor(Date.now() / DAY) * DAY));
  const to = new Date(from.getTime() + EVENTS_WINDOW_DAYS * DAY);
  const pager = useCursorPagination(project.id);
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
    enabled: can(Permissions.eventsRead),
  });
  if (!can(Permissions.eventsRead)) return <p className="muted">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-events-title">
      <div className="page-header">
        <h2 id="project-events-title">
          {t('projects.events.title', { days: EVENTS_WINDOW_DAYS })}
        </h2>
        <Link to="/app/evenements" search={{ project: project.id }}>
          {t('projects.events.planning')}
        </Link>
      </div>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.events.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((o) => (
                  <li key={o.id}>
                    {o.busy ? (
                      <span>{t('projects.events.busy')}</span>
                    ) : (
                      <Link to="/app/evenements/$eventId" params={{ eventId: o.event_id }}>
                        {o.title}
                      </Link>
                    )}
                    <span className="muted">
                      {formatDateTime(o.starts_at, i18n.language)}
                      {o.location && ` · ${o.location}`}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}
