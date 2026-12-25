import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCategory, listCategories, setMatchCategory } from '../../api/financeOps';
import {
  CATEGORY_DIRECTIONS,
  type CategoryDirection,
  type FinanceCategory,
  type MatchTransaction,
} from '../../api/financeOpsTypes';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { financeKeys } from './queries';

/** Categories usable on a site, grouped for manual correction. */
export function useCategories(site: string) {
  return useQuery({
    queryKey: [...financeKeys.list('categories'), site],
    queryFn: ({ signal }) => listCategories(site, signal),
    enabled: Boolean(site),
    staleTime: 5 * 60_000,
  });
}

/** Categories that fit the direction of a bank movement. */
function fitting(categories: FinanceCategory[], amountCents: number): FinanceCategory[] {
  const want: CategoryDirection = amountCents >= 0 ? 'credit' : 'debit';
  return categories.filter((c) => c.direction === 'both' || c.direction === want);
}

/** Picks the reviewed category of a transaction; the suggested ones are labelled with their score. */
export function CategoryPickerModal({
  tx,
  categories,
  onClose,
}: {
  tx: MatchTransaction;
  categories: FinanceCategory[];
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [value, setValue] = useState(tx.category ?? '');
  const { modal } = useFormSave({
    validate: () => ({ input: value || undefined }),
    save: (category) => setMatchCategory(tx.id, category),
    invalidate: [financeKeys.all],
    success: t('finance.payments.categories.saved'),
    onSaved: onClose,
  });
  const scores = new Map((tx.category_suggestions ?? []).map((s) => [s.id, s.score]));
  const options = fitting(categories, tx.amount_cents)
    .toSorted((a, b) => (scores.get(b.id) ?? 0) - (scores.get(a.id) ?? 0))
    .map((c) => ({
      id: c.id,
      label: `${c.group} — ${c.name}`,
      supportingText: scores.has(c.id)
        ? t('finance.payments.categories.suggestedScore', { score: scores.get(c.id) })
        : undefined,
    }));
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.payments.categories.pickTitle')}
      description={tx.counterparty}
      submitLabel={t('finance.payments.categories.save')}
    >
      <SelectField
        label={t('finance.payments.categories.field')}
        isRequired
        value={value}
        onChange={setValue}
        options={options}
      />
    </FormModal>
  );
}

const nameError = (text: string) => (!text ? 'required' : text.length > 100 ? 'max' : undefined);

/** Creates a custom category in an existing or a new group. */
export function CategoryFormModal({
  site,
  groups,
  onClose,
}: {
  site: string;
  groups: string[];
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const [v, set] = useFormValues({ group: '', name: '', direction: 'both' as CategoryDirection });
  const { errors, modal } = useFormSave({
    validate: () => {
      const input = { ...v, group: v.group.trim(), name: v.name.trim() };
      return { input, errors: { name: nameError(input.name), group: nameError(input.group) } };
    },
    save: (input) => createCategory(site, input),
    invalidate: [financeKeys.list('categories')],
    success: t('finance.payments.categories.created'),
    onSaved: onClose,
  });
  const field = bindFields(v, set, errors);
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.payments.categories.newTitle')}
      submitLabel={t('finance.payments.categories.create')}
    >
      <div className="grid gap-4 @md:grid-cols-2">
        <TextInput
          label={t('finance.payments.categories.name')}
          isRequired
          maxLength={100}
          {...field('name')}
        />
        <TextInput
          label={t('finance.payments.categories.group')}
          hint={t('finance.payments.categories.groupHint', { groups: groups.join(', ') })}
          isRequired
          maxLength={100}
          {...field('group')}
        />
        <SelectField
          label={t('finance.payments.categories.direction')}
          {...field('direction')}
          options={CATEGORY_DIRECTIONS.map((d) => ({
            id: d,
            label: t(`finance.payments.categories.directions.${d}`),
          }))}
        />
      </div>
    </FormModal>
  );
}
