import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listProductionTasks } from '../../../api/projectProduction';
import type {
  ProductionEvent,
  ProductionLoad,
  ProjectProduction,
} from '../../../api/projectProductionTypes';
import { PanelSection } from '../../../components/PanelSection';
import { formatDateTime } from '../../../lib/dates';
import { MemberName } from '../MemberName';
import { productionKeys, refreshProduction } from './queries';
import { TaskList } from './TaskList';

/** Open tasks by person. */
function Workload({ loads }: { loads: ProductionLoad[] }) {
  const { t } = useTranslation();
  return (
    <PanelSection title={t('projects.production.workload.title')}>
      {loads.length === 0 && (
        <p className="text-sm text-tertiary">{t('projects.production.workload.empty')}</p>
      )}
      <ul className="flex flex-col gap-1.5 text-sm">
        {loads.map((l) => (
          <li key={l.assignee ?? ''} className="flex flex-wrap justify-between gap-x-3">
            <span className="min-w-0 truncate font-medium text-primary">
              {l.assignee ? (
                <MemberName id={l.assignee} />
              ) : (
                t('projects.production.workload.nobody')
              )}
            </span>
            <span className="text-secondary tabular-nums">
              {t('projects.production.workload.value', { todo: l.todo, progress: l.in_progress })}
            </span>
          </li>
        ))}
      </ul>
    </PanelSection>
  );
}

/** Lines of the history: when, who, what. */
export function EventList({ events }: { events: ProductionEvent[] }) {
  const { t, i18n } = useTranslation();
  const what = ({ action, detail }: ProductionEvent) => {
    const known = t(`projects.production.events.${action as 'created'}`, { defaultValue: action });
    const status = detail?.status;
    if (action !== 'status' || !status) return known;
    return `${known} : ${t(`projects.production.statuses.${status as 'todo'}`, { defaultValue: status })}`;
  };
  return (
    <ul className="flex flex-col gap-1.5 text-sm">
      {events.map((e) => (
        <li key={e.id} className="text-secondary">
          <span className="font-medium text-primary">{what(e)}</span>
          <span className="block text-tertiary text-xs">
            {formatDateTime(e.at, i18n.language)} · <MemberName id={e.actor} />
          </span>
        </li>
      ))}
    </ul>
  );
}

const FEW = 6;

function Activity({ events }: { events: ProductionEvent[] }) {
  const { t } = useTranslation();
  const [all, setAll] = useState(false);
  return (
    <PanelSection title={t('projects.production.activity.title')}>
      {events.length === 0 && (
        <p className="text-sm text-tertiary">{t('projects.production.activity.empty')}</p>
      )}
      <EventList events={all ? events : events.slice(0, FEW)} />
      {events.length > FEW && !all && (
        <button
          type="button"
          className="touch-target relative cursor-pointer self-start font-semibold text-brand-secondary text-sm outline-focus-ring focus-visible:outline-2"
          onClick={() => setAll(true)}
        >
          {t('projects.production.activity.more')}
        </button>
      )}
    </PanelSection>
  );
}

/** Tasks done once for the whole order. */
function OrderTasks({ project, canChange }: { project: string; canChange: boolean }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: productionKeys.tasks(project),
    queryFn: ({ signal }) =>
      listProductionTasks(project, { order_level: true, limit: 100 }, signal),
  });
  const tasks = query.data?.items ?? [];
  if (tasks.length === 0) return null;
  return (
    <PanelSection title={t('projects.production.orderTasks')}>
      <TaskList
        tasks={tasks}
        canChange={canChange}
        onChanged={() => refreshProduction(client, project)}
      />
    </PanelSection>
  );
}

/** Who works on what, the tasks of the whole order and the latest changes. */
export function ProductionActivity({
  project,
  data,
  canChange,
}: {
  project: string;
  data: ProjectProduction;
  canChange: boolean;
}) {
  return (
    <div className="@container">
      <div className="grid @2xl:grid-cols-2 gap-x-10 gap-y-6">
        <div className="flex min-w-0 flex-col gap-6">
          <OrderTasks project={project} canChange={canChange} />
          <Workload loads={data.workload} />
        </div>
        <Activity events={data.activity} />
      </div>
    </div>
  );
}
