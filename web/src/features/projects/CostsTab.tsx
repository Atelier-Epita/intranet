import { useQuery } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { costEntriesApi, projectCosts } from '../../api/projects';
import type { CostEntry, CostEntryInput, Project, ProjectCosts } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { capable, formatCents, parseEuros, projectKeys } from './queries';
import { useSubList } from './useSubList';

export interface CostValues {
  label: string;
  amount: string;
  date: string;
}

/** Validates a manual cost entry and builds the input. */
export function costInput(v: CostValues): {
  input?: CostEntryInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const cents = parseEuros(v.amount);
  if (!v.label.trim()) errors.label = 'required';
  if (cents === undefined || cents === 0) errors.amount_cents = 'invalid';
  if (!/^\d{4}-\d{2}-\d{2}$/.test(v.date)) errors.date = 'datetime';
  if (Object.keys(errors).length > 0 || cents === undefined) return { errors };
  return {
    errors,
    input: { label: v.label.trim(), amount_cents: cents, currency: 'EUR', date: v.date },
  };
}

const today = () => new Date().toISOString().slice(0, 10);
const valuesOf = (c?: CostEntry): CostValues => ({
  label: c?.label ?? '',
  amount: c ? (c.amount_cents / 100).toFixed(2) : '',
  date: c?.date ?? today(),
});

/** Aggregated costs (manual entries, inventory consumption, purchases later) and manual entries. */
export function CostsTab({ project }: { project: Project }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const summary = useQuery({
    queryKey: projectKeys.sub(project.id, 'costs'),
    queryFn: ({ signal }) => projectCosts(project.id, signal),
  });
  const list = useSubList(project.id, 'cost-entries', costEntriesApi);
  const editable = capable(project, 'update');
  const current = list.query.data?.items.find((c) => c.id === list.editing);

  return (
    <section aria-labelledby="costs-title">
      <h2 id="costs-title">{t('projects.tabs.costs')}</h2>
      <QueryState query={summary}>{(costs) => <CostSummary costs={costs} />}</QueryState>
      <div className="page-header">
        <h3>{t('projects.costs.entries')}</h3>
        {editable && list.editing === null && (
          <button type="button" className="button" onClick={() => list.edit('new')}>
            {t('projects.costs.add')}
          </button>
        )}
      </div>
      {list.editing !== null && (
        <CostForm
          key={list.editing}
          initial={valuesOf(current)}
          errors={list.errors}
          pending={list.save.isPending}
          error={list.save.error}
          onCancel={() => list.edit(null)}
          onSubmit={(input) => list.save.mutate({ id: current?.id, input })}
          onInvalid={list.setErrors}
        />
      )}
      {list.remove.isError && <ProblemAlert error={list.remove.error} />}
      <QueryState query={list.query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('projects.costs.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((c) => (
                  <li key={c.id}>
                    <span>
                      {c.label} <span className="muted">{formatDate(c.date, lang)}</span>
                    </span>
                    <span className="actions">
                      <strong>{formatCents(c.amount_cents, lang)}</strong>
                      {editable && (
                        <>
                          <button
                            type="button"
                            className="button button-small"
                            aria-label={t('projects.editOne', { name: c.label })}
                            onClick={() => list.edit(c.id)}
                          >
                            {t('common.edit')}
                          </button>
                          <ConfirmAction
                            danger
                            label={t('common.remove')}
                            message={t('projects.removeConfirm', { name: c.label })}
                            onConfirm={() => list.remove.mutateAsync(c.id)}
                          />
                        </>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...list.pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}

function CostSummary({ costs }: { costs: ProjectCosts }) {
  const { t, i18n } = useTranslation();
  const money = (c: number) => formatCents(c, i18n.language);
  const na = t('projects.costs.unavailable');
  return (
    <>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('projects.costs.manual')}</dt>
          <dd>{money(costs.manual.total_cents)}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('projects.costs.inventory')}</dt>
          <dd>{costs.inventory.available ? money(costs.inventory.total_cents) : na}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('projects.costs.purchases')}</dt>
          <dd>{costs.purchases.available ? money(costs.purchases.total_cents) : na}</dd>
        </div>
        <div className="dl-row">
          <dt>{t('projects.costs.total')}</dt>
          <dd>
            <strong>{money(costs.total_cents)}</strong>
          </dd>
        </div>
      </dl>
      {costs.inventory.lines.length > 0 && (
        <div className="table-wrap">
          <table className="table">
            <caption>{t('projects.costs.consumption')}</caption>
            <thead>
              <tr>
                <th scope="col">{t('projects.costs.item')}</th>
                <th scope="col">{t('projects.needs.quantity')}</th>
                <th scope="col">{t('projects.costs.cost')}</th>
              </tr>
            </thead>
            <tbody>
              {costs.inventory.lines.map((l) => (
                <tr key={l.item_id}>
                  <td>{l.name || l.item_id}</td>
                  <td>
                    {l.quantity} {l.unit}
                  </td>
                  <td>{money(l.cost_cents)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}

interface CostFormProps {
  initial: CostValues;
  errors: Record<string, string>;
  pending: boolean;
  error: unknown;
  onSubmit: (input: CostEntryInput) => void;
  onInvalid: (errors: Record<string, string>) => void;
  onCancel: () => void;
}

function CostForm({
  initial,
  errors,
  pending,
  error,
  onSubmit,
  onInvalid,
  onCancel,
}: CostFormProps) {
  const { t } = useTranslation();
  const [v, setV] = useState(initial);
  const set = (key: keyof CostValues, value: string) => setV({ ...v, [key]: value });
  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = costInput(v);
    if (input) onSubmit(input);
    else onInvalid(found);
  }
  return (
    <form noValidate onSubmit={submit} className="section form-grid">
      <Field name="label" label={t('projects.costs.label')} error={errors.label} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={200}
            value={v.label}
            onChange={(e) => set('label', e.target.value)}
          />
        )}
      </Field>
      <Field
        name="amount"
        label={t('projects.costs.amount')}
        hint={t('projects.costs.amountHint')}
        error={errors.amount_cents}
        required
      >
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            inputMode="decimal"
            value={v.amount}
            onChange={(e) => set('amount', e.target.value)}
          />
        )}
      </Field>
      <Field name="date" label={t('projects.costs.date')} error={errors.date} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            type="date"
            value={v.date}
            onChange={(e) => set('date', e.target.value)}
          />
        )}
      </Field>
      {error ? <ProblemAlert error={error} /> : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
