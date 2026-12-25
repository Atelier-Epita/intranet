import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { CheckCircle, Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { completeTask, deletePlan, listPlans, updatePlan } from '../../api/inventoryOps';
import type { Item, Plan } from '../../api/inventoryTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { RowActionsMenu } from '../../components/data-table/RowActionsMenu';
import { EmptyState } from '../../components/EmptyState';
import { Notice } from '../../components/Notice';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { NotesModal } from './NotesModal';
import { PlanModal } from './PlanModal';
import { inventoryKeys } from './queries';

/** Periodic maintenance plans of an item with their open task; creation in a modal. */
export function MaintenanceTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const manage = can(Permissions.maintenanceManage);
  const [creating, setCreating] = useState(false);
  const query = useQuery({
    queryKey: inventoryKeys.sub(item.id, 'plans'),
    queryFn: ({ signal }) => listPlans({ item: item.id, limit: 50 }, signal),
  });
  return (
    <div className="flex flex-col gap-4">
      {manage && !item.deleted_at && (
        <Button size="sm" iconLeading={Plus} className="self-end" onPress={() => setCreating(true)}>
          {t('inventory.maintenance.add')}
        </Button>
      )}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <EmptyState compact title={t('inventory.maintenance.empty')} />
          ) : (
            <ul className="flex flex-col gap-3">
              {page.items.map((plan) => (
                <PlanCard key={plan.id} plan={plan} manage={manage} />
              ))}
            </ul>
          )
        }
      </QueryState>
      {creating && <PlanModal itemId={item.id} onClose={() => setCreating(false)} />}
    </div>
  );
}

function PlanCard({ plan, manage }: { plan: Plan; manage: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const problem = useProblemMessage();
  const [completing, setCompleting] = useState(false);
  const taskId = plan.open_task?.id;
  const queryKey = inventoryKeys.sub(plan.item_id, 'plans');
  const refresh = () => client.invalidateQueries({ queryKey });
  const onError = (err: unknown) => toast.error(problem(err));
  const toggle = useMutation({
    mutationFn: () => updatePlan(plan.id, { active: !plan.active }),
    onSuccess: refresh,
    onError,
  });
  const remove = useMutation({
    mutationFn: () => deletePlan(plan.id),
    onSuccess: refresh,
    onError,
  });
  const every = [
    plan.every_days ? t('inventory.maintenance.everyDays', { count: plan.every_days }) : '',
    plan.every_uses ? t('inventory.maintenance.everyUses', { count: plan.every_uses }) : '',
  ]
    .filter(Boolean)
    .join(' / ');

  return (
    <li className="bg-primary ring-secondary flex flex-col gap-3 rounded-xl p-4 shadow-xs ring-1">
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1">
          <p className="flex flex-wrap items-center gap-2">
            <strong className="text-primary">{plan.title}</strong>
            {!plan.active && <StatusBadge>{t('inventory.maintenance.inactive')}</StatusBadge>}
          </p>
          <p className="text-tertiary text-sm">{every}</p>
          {plan.next_due_at && (
            <p className="text-tertiary text-sm">
              {t('inventory.maintenance.nextDue', {
                date: formatDateTime(plan.next_due_at, i18n.language),
              })}
            </p>
          )}
        </div>
        {manage && (
          <RowActionsMenu
            label={t('inventory.maintenance.actions', { title: plan.title })}
            actions={[
              {
                id: 'toggle',
                label: plan.active
                  ? t('inventory.maintenance.pause')
                  : t('inventory.maintenance.resume'),
                onAction: () => toggle.mutate(),
              },
              {
                id: 'delete',
                label: t('common.delete'),
                destructive: true,
                onAction: async () => {
                  const title = t('inventory.maintenance.deleteConfirm', { title: plan.title });
                  if (await confirmDelete(title)) remove.mutate();
                },
              },
            ]}
          />
        )}
      </div>
      {plan.open_task && (
        <Notice tone="warning">
          <p>
            {t('inventory.maintenance.due', {
              date: formatDateTime(plan.open_task.due_at, i18n.language),
            })}
          </p>
          {manage && (
            <Button
              size="sm"
              color="secondary"
              iconLeading={CheckCircle}
              onPress={() => setCompleting(true)}
            >
              {t('inventory.maintenance.complete')}
            </Button>
          )}
        </Notice>
      )}
      {completing && taskId && (
        <NotesModal
          title={t('inventory.maintenance.complete')}
          description={plan.title}
          label={t('inventory.maintenance.notes')}
          save={(notes) => completeTask(taskId, notes)}
          invalidate={queryKey}
          success={t('inventory.maintenance.completed')}
          onClose={() => setCompleting(false)}
        />
      )}
    </li>
  );
}
