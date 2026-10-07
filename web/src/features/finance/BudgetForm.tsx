import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createBudget, updateBudget } from '../../api/financeOps';
import type { Budget, BudgetInput } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { centsToInput, parseMoney } from '../../lib/money';
import { ProjectPicker } from '../projects/ProjectPicker';
import { SensitiveHint, SiteSelect } from './common';
import { currentYear, financeKeys } from './queries';

export interface BudgetValues {
  site_id: string;
  project_id: string;
  name: string;
  fiscal_year: string;
  amount: string;
  notes: string;
}

/** Validates budget values and builds the input. */
export function budgetInput(v: BudgetValues): {
  input?: BudgetInput;
  errors: Record<string, string>;
} {
  const errors: Record<string, string> = {};
  const amount = v.amount.trim() ? parseMoney(v.amount) : 0;
  if (!v.site_id) errors.site_id = 'required';
  if (!v.name.trim()) errors.name = 'required';
  if (!/^\d{4}$/.test(v.fiscal_year)) errors.fiscal_year = 'invalid';
  if (amount === undefined) errors.amount_cents = 'amount';
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      site_id: v.site_id,
      project_id: v.project_id || undefined,
      name: v.name.trim(),
      fiscal_year: Number(v.fiscal_year),
      amount_cents: amount,
      notes: v.notes.trim() || undefined,
    },
  };
}

/** Creation or edition of a site or project budget (sensitive). */
export function BudgetForm({ budget, onDone }: { budget?: Budget; onDone: () => void }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const [v, setV] = useState<BudgetValues>(() => ({
    site_id: budget?.site_id ?? '',
    project_id: budget?.project_id ?? '',
    name: budget?.name ?? '',
    fiscal_year: String(budget?.fiscal_year ?? currentYear()),
    amount: centsToInput(budget?.amount_cents, i18n.language),
    notes: budget?.notes ?? '',
  }));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<BudgetValues>) => setV((cur) => ({ ...cur, ...patch }));
  const save = useMutation({
    mutationFn: (input: BudgetInput) =>
      budget ? updateBudget(budget.id, input) : createBudget(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.list('budgets') });
      onDone();
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const { input, errors: found } = budgetInput(v);
    setErrors(found);
    if (input) save.mutate(input);
  }

  const text = (key: 'name' | 'fiscal_year' | 'amount', label: string, extra: object = {}) => (
    <Field
      name={key}
      label={label}
      error={errors[key === 'amount' ? 'amount_cents' : key]}
      required={key !== 'amount'}
    >
      {(a11y) => (
        <input
          {...a11y}
          {...extra}
          className="input"
          value={v[key]}
          onChange={(e) => set({ [key]: e.target.value })}
        />
      )}
    </Field>
  );

  return (
    <form noValidate onSubmit={submit} className="section form-grid">
      {!budget && (
        <SiteSelect
          value={v.site_id}
          onChange={(s) => set({ site_id: s })}
          required
          error={errors.site_id}
        />
      )}
      {!budget && (
        <Field name="project_id" label={t('finance.budgets.projectOptional')}>
          {(a11y) => (
            <ProjectPicker
              {...a11y}
              site={v.site_id || undefined}
              value={v.project_id}
              onChange={(id) => set({ project_id: id })}
            />
          )}
        </Field>
      )}
      {text('name', t('finance.budgets.name'), { maxLength: 200 })}
      {text('fiscal_year', t('finance.fields.year'), { inputMode: 'numeric', maxLength: 4 })}
      {text('amount', t('finance.budgets.amount'), { inputMode: 'decimal' })}
      <Field name="notes" label={t('finance.fields.notes')}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={2}
            value={v.notes}
            onChange={(e) => set({ notes: e.target.value })}
          />
        )}
      </Field>
      <SensitiveHint />
      {save.isError && <ProblemAlert error={save.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={save.isPending}>
          {t('common.save')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
