import { useTranslation } from 'react-i18next';
import { createBudget, updateBudget } from '../../api/financeOps';
import type { Budget, BudgetInput } from '../../api/financeOpsTypes';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { centsToInput, parseMoney } from '../../lib/money';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import { opt } from './lineRows';
import { currentYear, financeKeys } from './queries';

/** Form values of a budget (empty form when undefined). */
export function budgetValues(budget?: Budget, lang = 'fr') {
  return {
    site_id: budget?.site_id ?? '',
    project_id: budget?.project_id ?? '',
    name: budget?.name ?? '',
    fiscal_year: String(budget?.fiscal_year ?? currentYear()),
    amount: centsToInput(budget?.amount_cents, lang),
    notes: budget?.notes ?? '',
  };
}

/** Validates budget values and builds the input. */
export function budgetInput(v: ReturnType<typeof budgetValues>): {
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
      project_id: opt(v.project_id),
      name: v.name.trim(),
      fiscal_year: Number(v.fiscal_year),
      amount_cents: amount,
      notes: opt(v.notes),
    },
  };
}

/** Creation or edition of a site or project budget. */
export function BudgetFormModal({ budget, onClose }: { budget?: Budget; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const [v, set] = useFormValues(() => budgetValues(budget, i18n.language));
  const { errors, modal } = useFormSave({
    validate: () => budgetInput(v),
    save: (input) => (budget ? updateBudget(budget.id, input) : createBudget(input)),
    invalidate: [financeKeys.list('budgets')],
    onSaved: onClose,
  });
  const field = bindFields(v, set, errors);

  return (
    <FormModal {...modal} onClose={onClose} title={budget ? budget.name : t('finance.budgets.new')}>
      <div className="grid gap-4 @md:grid-cols-2">
        {!budget && <SiteField defaultToMember {...field('site_id')} isRequired />}
        {!budget && (
          <ProjectPicker
            label={t('finance.budgets.projectOptional')}
            site={v.site_id || undefined}
            {...field('project_id')}
          />
        )}
        <TextInput
          label={t('finance.budgets.name')}
          isRequired
          maxLength={200}
          {...field('name')}
        />
        <TextInput
          label={t('finance.fields.year')}
          isRequired
          inputMode="numeric"
          maxLength={4}
          {...field('fiscal_year')}
        />
        <TextInput
          label={t('finance.budgets.amount')}
          inputMode="decimal"
          {...field('amount', 'amount_cents')}
        />
      </div>
      <TextAreaField label={t('finance.fields.notes')} rows={2} {...field('notes')} />
    </FormModal>
  );
}
