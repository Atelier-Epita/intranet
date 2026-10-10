import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getPurchase, listBudgets, requestPurchase, updatePurchase } from '../../api/financeOps';
import type { Purchase, PurchaseInput } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { ProjectPicker } from '../projects/ProjectPicker';
import { LineEditor } from './LineEditor';
import { PartyPicker, StockItemPicker } from './pickers';
import { type PurchaseValues, purchaseInput, purchaseValues } from './purchaseForm';
import { currentYear, financeKeys } from './queries';
import { SiteField } from './ui';

const NONE = 'none';

export interface PurchaseFormModalProps {
  /** Request to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
  onCreated: (p: Purchase) => void;
}

/** Purchase request editor: budget, supplier, lines linked to consumables. */
export function PurchaseFormModal({ id, onClose, onCreated }: PurchaseFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: financeKeys.detail('purchases', id ?? ''),
    queryFn: ({ signal }) => getPurchase(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <PurchaseForm onClose={onClose} onCreated={onCreated} />;
  if (query.data)
    return <PurchaseForm purchase={query.data} onClose={onClose} onCreated={onCreated} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('common.edit')} size="xl">
      <QueryState query={query} lines={8}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function PurchaseForm({
  purchase,
  onClose,
  onCreated,
}: Omit<PurchaseFormModalProps, 'id'> & { purchase?: Purchase }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [v, setV] = useState<PurchaseValues>(() => purchaseValues(purchase, i18n.language));
  const [errors, setErrors] = useState<Record<string, string>>({});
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
  const save = useMutation({
    mutationFn: (input: PurchaseInput) =>
      purchase ? updatePurchase(purchase.id, input) : requestPurchase(input),
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
      toast.success(t(purchase ? 'common.saved' : 'finance.purchases.requested'));
      if (purchase) onClose();
      else onCreated(p);
    },
  });
  const all = mergeFieldErrors(errors, save.error);

  function submit() {
    const { input, errors: found } = purchaseInput(
      purchase ? { ...v, site_id: purchase.site_id } : v,
    );
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={purchase ? purchase.title : t('finance.purchases.new')}
      size="xl"
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={purchase ? t('common.save') : t('finance.purchases.submit')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {!purchase && (
          <SiteField
            defaultToMember
            value={v.site_id}
            onChange={(s) => set({ site_id: s, budget_id: '' })}
            isRequired
            error={all.site_id}
          />
        )}
        <TextInput
          label={t('finance.fields.title')}
          isRequired
          maxLength={200}
          value={v.title}
          onChange={(title) => set({ title })}
          error={all.title}
        />
        <ProjectPicker
          label={t('finance.fields.project')}
          site={v.site_id || undefined}
          value={v.project_id}
          onChange={(p) => set({ project_id: p, budget_id: '' })}
          error={all.project_id}
        />
        <SelectField
          label={t('finance.fields.budget')}
          hint={t('finance.purchases.budgetHint')}
          value={v.budget_id || NONE}
          onChange={(b) => set({ budget_id: b === NONE ? '' : b })}
          error={all.budget_id}
          options={[
            { id: NONE, label: t('finance.none') },
            ...(budgets.data?.items ?? []).map((b) => ({ id: b.id, label: b.name })),
          ]}
        />
        {can(Permissions.supplierRead) && (
          <PartyPicker
            party="suppliers"
            label={t('finance.fields.supplier')}
            value={v.supplier_id}
            onChange={(s) => set({ supplier_id: s })}
            error={all.supplier_id}
          />
        )}
        <TextInput
          label={t('finance.purchases.account')}
          hint={t('finance.purchases.accountHint')}
          inputMode="numeric"
          maxLength={8}
          value={v.account}
          onChange={(account) => set({ account })}
          error={all.account}
        />
      </div>
      <TextAreaField
        label={t('finance.purchases.justification')}
        rows={3}
        value={v.justification}
        onChange={(justification) => set({ justification })}
      />
      <LineEditor
        rows={v.rows}
        onChange={(rows) => set({ rows })}
        errors={all}
        extra={(row, update, i) => (
          <StockItemPicker
            label={t('finance.purchases.item')}
            value={row.itemId ?? ''}
            site={v.site_id || undefined}
            line={i + 1}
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
    </FormModal>
  );
}
