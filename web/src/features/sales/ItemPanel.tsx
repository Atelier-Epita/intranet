import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  getItem,
  listItemHistory,
  setTaskStatus,
  ungroupItem,
  updateItem,
  updateTask,
} from '../../api/salesProduction';
import type { ProductionItem, ProductionTask, TaskStatus } from '../../api/salesProductionTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ActionBar } from '../../components/ActionBar';
import { DetailList } from '../../components/DetailList';
import { DocModal } from '../../components/overlay/DocModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { ActionRow, PanelSection } from '../../components/PanelSection';
import { formatDateTime } from '../../lib/dates';
import { salesKeys } from './access';
import { FailureModal } from './FailureModal';
import { ItemStatusBadge, itemTitle, TaskStatusBadge } from './productionUi';

/** Item details (`?panel=item&id=…`): tasks with status actions, group members and history. */
export function ItemPanel() {
  const { t } = useTranslation();
  const panel = useRouteOverlay('item', { param: 'panel' });
  return (
    <DocModal<ProductionItem>
      panel={panel}
      queryKey={salesKeys.item}
      load={getItem}
      title={(item) => (item ? itemTitle(item) : t('sales.sections.production'))}
      status={(item) => <ItemStatusBadge status={item.status} />}
      lines={6}
    >
      {(item) => <ItemDetails item={item} onOpen={(id) => panel.open({ id })} />}
    </DocModal>
  );
}

type ActionKey = 'start' | 'finish' | 'skip' | 'stop' | 'reopen';

type Step = { status: TaskStatus; key: ActionKey };

/** Next statuses of a task; the first one is the default step of a whole group. */
const NEXT: Record<TaskStatus, [Step, ...Step[]]> = {
  todo: [
    { status: 'in_progress', key: 'start' },
    { status: 'skipped', key: 'skip' },
  ],
  in_progress: [
    { status: 'done', key: 'finish' },
    { status: 'todo', key: 'stop' },
  ],
  done: [{ status: 'todo', key: 'reopen' }],
  skipped: [{ status: 'todo', key: 'reopen' }],
  failed: [{ status: 'todo', key: 'reopen' }],
};

function ItemDetails({ item, onOpen }: { item: ProductionItem; onOpen: (id: string) => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const { me } = useSession();
  const canTask = item.capabilities.update_task;
  const action = useMutation({
    mutationFn: (run: () => Promise<unknown>) => run(),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: salesKeys.items() });
      void client.invalidateQueries({ queryKey: salesKeys.progress(item.order_id) });
    },
  });
  const move = (task: ProductionTask, status: TaskStatus, cascade = false) =>
    action.mutate(() => setTaskStatus(task.id, status, cascade));
  const isGroup = item.kind === 'group';
  const [failing, setFailing] = useState(false);
  return (
    <div className="flex flex-col gap-6">
      <DetailList
        rows={[
          [t('sales.production.code'), <code key="code">{item.code}</code>],
          ...Object.entries(item.attributes),
        ]}
      />
      {item.notes && <p className="whitespace-pre-line text-sm text-tertiary">{item.notes}</p>}
      <ActionBar>
        {item.capabilities.update && item.tasks.length === 0 && item.status !== 'done' && (
          <Button
            size="sm"
            onPress={() => action.mutate(() => updateItem(item.id, { status: 'done' }))}
          >
            {t('sales.production.markDone')}
          </Button>
        )}
        {item.capabilities.update && (item.parent_id || isGroup) && (
          <Button
            color="secondary"
            size="sm"
            onPress={() => action.mutate(() => ungroupItem(item.id))}
          >
            {t(isGroup ? 'sales.production.disband' : 'sales.production.leaveGroup')}
          </Button>
        )}
        {item.capabilities.report_failure && item.status !== 'failed' && !isGroup && (
          <Button color="secondary-destructive" size="sm" onPress={() => setFailing(true)}>
            {t('sales.failure.open')}
          </Button>
        )}
      </ActionBar>
      {failing && <FailureModal item={item} onClose={() => setFailing(false)} />}
      {item.failure_reason && (
        <p className="text-error-primary text-sm">
          {t('sales.failure.because', { reason: item.failure_reason })}
        </p>
      )}
      {action.isError && <ProblemAlert error={action.error} />}
      <PanelSection title={t('sales.production.tasks')}>
        {item.tasks.length === 0 && (
          <p className="text-sm text-tertiary">{t('sales.production.noTasks')}</p>
        )}
        <ul className="flex flex-col gap-3">
          {item.tasks.map((task) => (
            <li
              key={task.id}
              className="flex flex-col gap-2 rounded-lg border border-secondary p-3"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium text-sm">{task.name}</span>
                <TaskStatusBadge status={task.status} />
              </div>
              {task.text && (
                <p className="whitespace-pre-line text-sm text-tertiary">{task.text}</p>
              )}
              {canTask && (
                <ActionRow>
                  {NEXT[task.status].map((n) => (
                    <Button
                      key={n.status}
                      size="sm"
                      color="secondary"
                      onPress={() => move(task, n.status)}
                    >
                      {t(`sales.production.actions.${n.key}`)}
                    </Button>
                  ))}
                  {task.assignee_id !== me.id && (
                    <Button
                      size="sm"
                      color="tertiary"
                      onPress={() =>
                        action.mutate(() => updateTask(task.id, { assignee_id: me.id }))
                      }
                    >
                      {t('sales.production.assignMe')}
                    </Button>
                  )}
                  {isGroup && (
                    <Button
                      size="sm"
                      color="tertiary"
                      onPress={() => move(task, NEXT[task.status][0].status, true)}
                    >
                      {t('sales.production.applyToAll')}
                    </Button>
                  )}
                </ActionRow>
              )}
            </li>
          ))}
        </ul>
      </PanelSection>
      {isGroup && (item.children?.length ?? 0) > 0 && (
        <PanelSection title={t('sales.production.members')}>
          <ul className="flex flex-col gap-1">
            {item.children?.map((c) => (
              <li key={c.id}>
                <Button color="link-color" size="sm" onPress={() => onOpen(c.id)}>
                  {itemTitle(c)} · {c.code}
                </Button>
              </li>
            ))}
          </ul>
        </PanelSection>
      )}
      <History id={item.id} />
    </div>
  );
}

function History({ id }: { id: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.history(id),
    queryFn: ({ signal }) => listItemHistory(id, signal),
  });
  return (
    <PanelSection title={t('sales.production.history')}>
      <QueryState query={query} lines={3}>
        {(events) => (
          <ul className="flex flex-col gap-1 text-secondary text-sm">
            {events.map((e) => (
              <li key={e.id}>
                {formatDateTime(e.at, i18n.language)} —{' '}
                {t(`sales.production.events.${e.action}`, { defaultValue: e.action })}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
    </PanelSection>
  );
}
