import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createBudget, updateBudget } from '../../api/financeOps';
import type { Budget, BudgetInput } from '../../api/financeOpsTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { centsToInput, parseMoney } from '../../lib/money';
import { ProjectPicker } from '../projects/ProjectPicker';
import { currentYear, financeKeys } from './queries';
import { SensitiveNotice, SiteField } from './ui';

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
export function BudgetFormModal({ budget, onClose }: { budget?: Budget; onClose: () => void }) {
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
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={budget ? budget.name : t('finance.budgets.new')}
      onSubmit={() => {
        const { input, errors: found } = budgetInput(v);
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <SensitiveNotice />
      <div className="grid gap-4 sm:grid-cols-2">
        {!budget && (
          <SiteField
            defaultToMember
            value={v.site_id}
            onChange={(s) => set({ site_id: s })}
            isRequired
            error={all.site_id}
          />
        )}
        {!budget && (
          <ProjectPicker
            label={t('finance.budgets.projectOptional')}
            site={v.site_id || undefined}
            value={v.project_id}
            onChange={(p) => set({ project_id: p })}
          />
        )}
        <TextInput
          label={t('finance.budgets.name')}
          isRequired
          maxLength={200}
          value={v.name}
          onChange={(name) => set({ name })}
          error={all.name}
        />
        <TextInput
          label={t('finance.fields.year')}
          isRequired
          inputMode="numeric"
          maxLength={4}
          value={v.fiscal_year}
          onChange={(fiscal_year) => set({ fiscal_year })}
          error={all.fiscal_year}
        />
        <TextInput
          label={t('finance.budgets.amount')}
          inputMode="decimal"
          value={v.amount}
          onChange={(amount) => set({ amount })}
          error={all.amount_cents}
        />
      </div>
      <TextAreaField
        label={t('finance.fields.notes')}
        rows={2}
        value={v.notes}
        onChange={(notes) => set({ notes })}
      />
    </FormModal>
  );
}
