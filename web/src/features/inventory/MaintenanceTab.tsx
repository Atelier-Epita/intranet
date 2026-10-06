import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  completeTask,
  createPlan,
  deletePlan,
  listPlans,
  updatePlan,
} from '../../api/inventoryOps';
import type { Item, Plan } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { inventoryKeys } from './queries';

/** Periodic maintenance plans of an item, their open task and a plan form. */
export function MaintenanceTab({ item }: { item: Item }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const manage = can(Permissions.maintenanceManage);
  const query = useQuery({
    queryKey: inventoryKeys.sub(item.id, 'plans'),
    queryFn: ({ signal }) => listPlans({ item: item.id, limit: 50 }, signal),
  });
  return (
    <>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('inventory.maintenance.empty')}</p>
          ) : (
            <ul className="list-plain">
              {page.items.map((plan) => (
                <PlanRow key={plan.id} plan={plan} manage={manage} />
              ))}
            </ul>
          )
        }
      </QueryState>
      {manage && !item.deleted_at && <PlanForm itemId={item.id} />}
    </>
  );
}

function PlanRow({ plan, manage }: { plan: Plan; manage: boolean }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [notes, setNotes] = useState('');
  const refresh = () =>
    client.invalidateQueries({ queryKey: inventoryKeys.sub(plan.item_id, 'plans') });
  const complete = useMutation({
    mutationFn: (taskId: string) => completeTask(taskId, notes),
    onSuccess: () => {
      setNotes('');
      return refresh();
    },
  });
  const toggle = useMutation({
    mutationFn: () => updatePlan(plan.id, { active: !plan.active }),
    onSuccess: refresh,
  });
  const remove = useMutation({ mutationFn: () => deletePlan(plan.id), onSuccess: refresh });
  const every = [
    plan.every_days ? t('inventory.maintenance.everyDays', { count: plan.every_days }) : '',
    plan.every_uses ? t('inventory.maintenance.everyUses', { count: plan.every_uses }) : '',
  ]
    .filter(Boolean)
    .join(' / ');
  const error = complete.error ?? toggle.error ?? remove.error;

  return (
    <li>
      <div>
        <strong>{plan.title}</strong> <span className="muted">{every}</span>{' '}
        {!plan.active && <span className="badge">{t('inventory.maintenance.inactive')}</span>}
        {plan.next_due_at && (
          <p className="muted hint">
            {t('inventory.maintenance.nextDue', {
              date: formatDateTime(plan.next_due_at, i18n.language),
            })}
          </p>
        )}
        {plan.open_task && (
          <p className="warning">
            {t('inventory.maintenance.due', {
              date: formatDateTime(plan.open_task.due_at, i18n.language),
            })}
          </p>
        )}
      </div>
      {manage && (
        <div className="actions">
          {plan.open_task && (
            <>
              <label htmlFor={`${id}-notes`} className="visually-hidden">
                {t('inventory.maintenance.notes')}
              </label>
              <input
                id={`${id}-notes`}
                className="input"
                placeholder={t('inventory.maintenance.notes')}
                maxLength={4000}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
              />
              <button
                type="button"
                className="button button-primary"
                disabled={complete.isPending}
                onClick={() => plan.open_task && complete.mutate(plan.open_task.id)}
              >
                {t('inventory.maintenance.complete')}
              </button>
            </>
          )}
          <button type="button" className="button" onClick={() => toggle.mutate()}>
            {plan.active ? t('inventory.maintenance.pause') : t('inventory.maintenance.resume')}
          </button>
          <ConfirmAction
            danger
            label={t('common.delete')}
            message={t('inventory.maintenance.deleteConfirm', { title: plan.title })}
            onConfirm={() => remove.mutateAsync()}
          />
        </div>
      )}
      {error && <ProblemAlert error={error} />}
    </li>
  );
}

function PlanForm({ itemId }: { itemId: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [form, setForm] = useState({ title: '', description: '', every_days: '', every_uses: '' });
  const mutation = useMutation({
    mutationFn: () =>
      createPlan({
        item_id: itemId,
        title: form.title.trim(),
        description: form.description || undefined,
        every_days: Number(form.every_days) || undefined,
        every_uses: Number(form.every_uses) || undefined,
      }),
    onSuccess: () => {
      setForm({ title: '', description: '', every_days: '', every_uses: '' });
      return client.invalidateQueries({ queryKey: inventoryKeys.sub(itemId, 'plans') });
    },
  });
  const noPeriod = !Number(form.every_days) && !Number(form.every_uses);
  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (form.title.trim() && !noPeriod) mutation.mutate();
  }
  const set = (key: keyof typeof form) => (value: string) => setForm({ ...form, [key]: value });
  return (
    <form className="section" onSubmit={onSubmit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('inventory.maintenance.add')}</h2>
      <div className="form-grid">
        <div className="field">
          <label htmlFor={`${id}-t`}>{t('inventory.maintenance.planTitle')}</label>
          <input
            id={`${id}-t`}
            className="input"
            required
            maxLength={200}
            value={form.title}
            onChange={(e) => set('title')(e.target.value)}
          />
        </div>
        {(['every_days', 'every_uses'] as const).map((key) => (
          <div className="field" key={key}>
            <label htmlFor={`${id}-${key}`}>{t(`inventory.maintenance.${key}`)}</label>
            <input
              id={`${id}-${key}`}
              className="input"
              type="number"
              min={0}
              value={form[key]}
              onChange={(e) => set(key)(e.target.value)}
            />
          </div>
        ))}
        <div className="field">
          <label htmlFor={`${id}-d`}>{t('inventory.fields.description')}</label>
          <textarea
            id={`${id}-d`}
            className="input"
            value={form.description}
            onChange={(e) => set('description')(e.target.value)}
          />
        </div>
      </div>
      <p className="muted hint">{t('inventory.maintenance.periodHint')}</p>
      <button type="submit" className="button" disabled={mutation.isPending || noPeriod}>
        {t('inventory.maintenance.create')}
      </button>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </form>
  );
}
