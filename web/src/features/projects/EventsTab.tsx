import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import type { Project } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { SectionHeader } from '../../components/SectionHeader';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';

const DAY = 86_400_000;
const WINDOW_DAYS = 90;

const LINK = 'font-medium text-brand-secondary underline-offset-4 hover:underline';

/** Upcoming occurrences of the events linked to a project (next 90 days). */
export function EventsTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [from] = useState(() => new Date(Math.floor(Date.now() / DAY) * DAY));
  const to = new Date(from.getTime() + WINDOW_DAYS * DAY);
  const allowed = can(Permissions.eventsRead);
  const list = usePagedList(
    ['events', 'occurrences', 'project'],
    { project: project.id, from: from.toISOString(), to: to.toISOString() },
    listOccurrences,
    { enabled: allowed },
  );
  const title = t('projects.events.title', { days: WINDOW_DAYS });
  if (!allowed) return <p className="text-sm text-tertiary">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-events-title">
      <SectionHeader title={title} titleId="project-events-title">
        <Link to="/app/events" search={{ project: project.id }} className={`${LINK} text-sm`}>
          {t('projects.events.planning')}
        </Link>
      </SectionHeader>
      <DataTable
        label={title}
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
        {...list}
        getRowId={(o) => o.id}
        empty={<EmptyState compact title={t('projects.events.empty')} />}
      />
    </section>
  );
}
