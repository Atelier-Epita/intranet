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
import { DetailList } from '../../components/DetailList';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { ActionRow, PanelSection } from '../../components/PanelSection';
import { formatDateTime } from '../../lib/dates';
import { salesKeys } from './access';
import { FailureModal } from './FailureModal';
import { ItemStatusBadge, itemTitle, TaskStatusBadge } from './productionUi';

/** Item slide-out (`?panel=item&id=…`): tasks with status actions, group members and history. */
export function ItemPanel() {
  const { t } = useTranslation();
  const panel = useRouteOverlay('item', { param: 'panel' });
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: salesKeys.item(id),
    queryFn: ({ signal }) => getItem(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const item = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={item ? itemTitle(item) : t('sales.sections.production')}
      description={item && <ItemStatusBadge status={item.status} />}
    >
      <QueryState query={query} lines={6}>
        {(it) => <ItemDetails item={it} onOpen={(child) => panel.open({ id: child })} />}
      </QueryState>
    </AppSlideout>
  );
}

type ActionKey = 'start' | 'finish' | 'skip' | 'stop' | 'reopen';

const NEXT: Record<string, { status: TaskStatus; key: ActionKey }[]> = {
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
  const refresh = () => {
    void client.invalidateQueries({ queryKey: salesKeys.items() });
    void client.invalidateQueries({ queryKey: salesKeys.progress(item.order_id) });
  };
  const move = useMutation({
    mutationFn: (v: { task: ProductionTask; status: TaskStatus; cascade: boolean }) =>
      setTaskStatus(v.task.id, v.status, v.cascade),
    onSuccess: refresh,
  });
  const status = useMutation({
    mutationFn: (s: string) => updateItem(item.id, { status: s }),
    onSuccess: refresh,
  });
  const ungroup = useMutation({
    mutationFn: () => ungroupItem(item.id),
    onSuccess: refresh,
  });
  const assign = useMutation({
    mutationFn: (task: ProductionTask) => updateTask(task.id, { assignee_id: me.id }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: salesKeys.item(item.id) });
      refresh();
    },
  });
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
      <ActionRow>
        {item.capabilities.update && item.tasks.length === 0 && item.status !== 'done' && (
          <Button size="sm" onPress={() => status.mutate('done')}>
            {t('sales.production.markDone')}
          </Button>
        )}
        {item.capabilities.update && (item.parent_id || isGroup) && (
          <Button color="secondary" size="sm" onPress={() => ungroup.mutate()}>
            {t(isGroup ? 'sales.production.disband' : 'sales.production.leaveGroup')}
          </Button>
        )}
        {item.capabilities.report_failure && item.status !== 'failed' && item.kind !== 'group' && (
          <Button color="secondary-destructive" size="sm" onPress={() => setFailing(true)}>
            {t('sales.failure.open')}
          </Button>
        )}
      </ActionRow>
      {failing && <FailureModal item={item} onClose={() => setFailing(false)} />}
      {item.failure_reason && (
        <p className="text-error-primary text-sm">
          {t('sales.failure.because', { reason: item.failure_reason })}
        </p>
      )}
      {move.isError && <ProblemAlert error={move.error} />}
      {status.isError && <ProblemAlert error={status.error} />}
      {ungroup.isError && <ProblemAlert error={ungroup.error} />}
      {assign.isError && <ProblemAlert error={assign.error} />}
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
                  {(NEXT[task.status] ?? []).map((n) => (
                    <Button
                      key={n.status}
                      size="sm"
                      color="secondary"
                      onPress={() => move.mutate({ task, status: n.status, cascade: false })}
                    >
                      {t(`sales.production.actions.${n.key}`)}
                    </Button>
                  ))}
                  {task.assignee_id !== me.id && (
                    <Button size="sm" color="tertiary" onPress={() => assign.mutate(task)}>
                      {t('sales.production.assignMe')}
                    </Button>
                  )}
                  {isGroup && (
                    <Button
                      size="sm"
                      color="tertiary"
                      onPress={() =>
                        move.mutate({
                          task,
                          status: NEXT[task.status]?.[0]?.status ?? 'todo',
                          cascade: true,
                        })
                      }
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
