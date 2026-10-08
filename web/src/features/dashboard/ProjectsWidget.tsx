import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Folder } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listProjects } from '../../api/projects';
import type { ProjectStatus } from '../../api/projectTypes';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { projectKeys } from '../projects/queries';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

const TONES: Partial<Record<ProjectStatus, StatusTone>> = {
  in_progress: 'brand',
  quoted: 'blue',
  delivered: 'success',
  cancelled: 'error',
};

/** Projects the user takes part in. */
export function ProjectsWidget() {
  const { t } = useTranslation();
  const filters = { mine: true, limit: 5 };
  const query = useQuery({
    queryKey: [...projectKeys.lists(), 'dashboard', filters],
    queryFn: ({ signal }) => listProjects(filters, signal),
  });
  return (
    <Widget
      title={t('dashboard.projects.title')}
      icon={Folder}
      more={{ to: '/app/projects' }}
      query={query}
      empty={t('dashboard.projects.empty')}
      isEmpty={(page) => page.items.length === 0}
    >
      {(page) => (
        <WidgetList>
          {page.items.map((p) => (
            <WidgetRow
              key={p.id}
              title={
                <Link
                  to="/app/projects/$projectId"
                  params={{ projectId: p.id }}
                  className={rowLink}
                >
                  {p.name}
                </Link>
              }
              meta={p.tags.length > 0 ? p.tags.join(' · ') : undefined}
              aside={
                <StatusBadge tone={TONES[p.status] ?? 'gray'}>
                  {t(`projects.statuses.${p.status}`)}
                </StatusBadge>
              }
            />
          ))}
        </WidgetList>
      )}
    </Widget>
  );
}
