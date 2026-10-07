import { useQuery } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listBudgets } from '../../api/financeOps';
import type { Purchase, PurchaseInput } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { Field } from '../../components/Field';
import { Permissions } from '../../lib/permissions';
import { ProjectPicker } from '../projects/ProjectPicker';
import { SiteSelect } from './common';
import { LineEditor } from './LineEditor';
import { emptyRow, type LineRow, rowsFromLines, rowsToLines } from './lineRows';
import { PartyPicker } from './PartyPicker';
import { currentYear, financeKeys } from './queries';
import { StockItemPicker } from './StockItemPicker';

export interface PurchaseValues {
  site_id: string;
  project_id: string;
  budget_id: string;
  supplier_id: string;
  title: string;
  justification: string;
  account: string;
  rows: LineRow[];
}

export function purchaseValues(p?: Purchase, lang = 'fr'): PurchaseValues {
  return {
    site_id: p?.site_id ?? '',
    project_id: p?.project_id ?? '',
    budget_id: p?.budget_id ?? '',
    supplier_id: p?.supplier_id ?? '',
    title: p?.title ?? '',
    justification: p?.justification ?? '',
    account: p?.account ?? '',
    rows: p?.lines?.length ? rowsFromLines(p.lines, lang) : [emptyRow(lang)],
  };
}

/** Validates a purchase request and builds the input. */
export function purchaseInput(v: PurchaseValues): {
  input?: PurchaseInput;
  errors: Record<string, string>;
} {
  const { lines, errors } = rowsToLines(v.rows);
  if (!v.site_id) errors.site_id = 'required';
  if (!v.title.trim()) errors.title = 'required';
  else if (v.title.trim().length > 200) errors.title = 'max';
  if (lines.length === 0) errors.lines = 'count';
  if (v.account.trim() && !/^6\d{2,7}$/.test(v.account.trim())) errors.account = 'account';
  if (Object.keys(errors).length > 0) return { errors };
  const opt = (s: string) => s.trim() || undefined;
  return {
    errors,
    input: {
      site_id: v.site_id,
      project_id: opt(v.project_id),
      budget_id: opt(v.budget_id),
      supplier_id: opt(v.supplier_id),
      title: v.title.trim(),
      justification: opt(v.justification),
      account: opt(v.account),
      lines,
    },
  };
}

export interface PurchaseFormProps {
  initial: PurchaseValues;
  serverErrors?: Record<string, string>;
  pending: boolean;
  error: unknown;
  onSubmit: (input: PurchaseInput) => void;
  siteLocked?: boolean;
}

/** Purchase request: budget (site or project), supplier, lines linked to consumables. */
export function PurchaseForm(props: PurchaseFormProps) {
  const { initial, serverErrors = {}, pending, error, onSubmit, siteLocked } = props;
  const { t } = useTranslation();
  const { can } = useSession();
  const [v, setV] = useState(initial);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const all = { ...serverErrors, ...errors };
  const set = (patch: Partial<PurchaseValues>) => setV((cur) => ({ ...cur, ...patch }));
  const budgets = useQuery({
    queryKey: [...financeKeys.list('budgets'), 'choice', v.site_id, v.project_id],
    queryFn: ({ signal }) =>
      listBudgets(
        { site: v.site_id, project: v.project_id || undefined, year: currentYear(), limit: 100 },
        signal,
      ),
    enabled: Boolean(v.site_id),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = purchaseInput(v);
    setErrors(found);
    if (input) onSubmit(input);
  }

  return (
    <form noValidate onSubmit={submit}>
      <div className="form-grid">
        {!siteLocked && (
          <SiteSelect
            value={v.site_id}
            onChange={(s) => set({ site_id: s, budget_id: '' })}
            required
            error={all.site_id}
          />
        )}
        <Field name="title" label={t('finance.fields.title')} error={all.title} required>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={200}
              value={v.title}
              onChange={(e) => set({ title: e.target.value })}
            />
          )}
        </Field>
        <Field name="project_id" label={t('finance.fields.project')} error={all.project_id}>
          {(a11y) => (
            <ProjectPicker
              {...a11y}
              site={v.site_id || undefined}
              value={v.project_id}
              onChange={(id) => set({ project_id: id, budget_id: '' })}
            />
          )}
        </Field>
        <Field
          name="budget_id"
          label={t('finance.fields.budget')}
          hint={t('finance.purchases.budgetHint')}
          error={all.budget_id}
        >
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={v.budget_id}
              onChange={(e) => set({ budget_id: e.target.value })}
            >
              <option value="">{t('finance.none')}</option>
              {budgets.data?.items.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.name}
                </option>
              ))}
            </select>
          )}
        </Field>
        {can(Permissions.supplierRead) && (
          <Field name="supplier_id" label={t('finance.fields.supplier')} error={all.supplier_id}>
            {(a11y) => (
              <PartyPicker
                {...a11y}
                party="suppliers"
                value={v.supplier_id}
                onChange={(id) => set({ supplier_id: id })}
              />
            )}
          </Field>
        )}
        <Field
          name="account"
          label={t('finance.purchases.account')}
          hint={t('finance.purchases.accountHint')}
          error={all.account}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              inputMode="numeric"
              maxLength={8}
              value={v.account}
              onChange={(e) => set({ account: e.target.value })}
            />
          )}
        </Field>
      </div>
      <Field name="justification" label={t('finance.purchases.justification')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={3}
            value={v.justification}
            onChange={(e) => set({ justification: e.target.value })}
          />
        )}
      </Field>
      <LineEditor
        rows={v.rows}
        onChange={(rows) => set({ rows })}
        errors={all}
        extraLabel={t('finance.purchases.item')}
        extra={(row, update) => (
          <StockItemPicker
            value={row.itemId ?? ''}
            site={v.site_id || undefined}
            line={v.rows.indexOf(row) + 1}
            onChange={(itemId, name, unit) =>
              update({
                itemId: itemId || undefined,
                ...(name && !row.description ? { description: name } : {}),
                ...(unit && !row.unit ? { unit } : {}),
              })
            }
          />
        )}
      />
      {error ? <ProblemAlert error={error} /> : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('finance.purchases.submit')}
        </button>
      </div>
    </form>
  );
}
