import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCategory, listCategories, setMatchCategory } from '../../api/financeOps';
import {
  CATEGORY_DIRECTIONS,
  type CategoryDirection,
  type FinanceCategory,
  type MatchTransaction,
} from '../../api/financeOpsTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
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
export function fitting(categories: FinanceCategory[], amountCents: number): FinanceCategory[] {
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
  const client = useQueryClient();
  const [value, setValue] = useState(tx.category ?? '');
  const save = useMutation({
    mutationFn: () => setMatchCategory(tx.id, value),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.all });
      toast.success(t('finance.payments.categories.saved'));
      onClose();
    },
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
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.payments.categories.pickTitle')}
      description={tx.counterparty}
      onSubmit={() => value && save.mutate()}
      isSubmitting={save.isPending}
      error={save.error}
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
  const client = useQueryClient();
  const [v, setV] = useState({ group: '', name: '', direction: 'both' as CategoryDirection });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<typeof v>) => setV((cur) => ({ ...cur, ...patch }));
  const create = useMutation({
    mutationFn: () => createCategory(site, { ...v, group: v.group.trim(), name: v.name.trim() }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: financeKeys.list('categories') });
      toast.success(t('finance.payments.categories.created'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, create.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.payments.categories.newTitle')}
      onSubmit={() => {
        const found: Record<string, string> = {};
        for (const k of ['name', 'group'] as const) {
          if (!v[k].trim()) found[k] = 'required';
          else if (v[k].trim().length > 100) found[k] = 'max';
        }
        setErrors(found);
        if (Object.keys(found).length === 0) create.mutate();
      }}
      isSubmitting={create.isPending}
      error={create.error}
      submitLabel={t('finance.payments.categories.create')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('finance.payments.categories.name')}
          isRequired
          maxLength={100}
          value={v.name}
          onChange={(name) => set({ name })}
          error={all.name}
        />
        <TextInput
          label={t('finance.payments.categories.group')}
          hint={t('finance.payments.categories.groupHint', { groups: groups.join(', ') })}
          isRequired
          maxLength={100}
          value={v.group}
          onChange={(group) => set({ group })}
          error={all.group}
        />
        <SelectField
          label={t('finance.payments.categories.direction')}
          value={v.direction}
          onChange={(d) => set({ direction: d as CategoryDirection })}
          options={CATEGORY_DIRECTIONS.map((d) => ({
            id: d,
            label: t(`finance.payments.categories.directions.${d}`),
          }))}
        />
      </div>
    </FormModal>
  );
}
