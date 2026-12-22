import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getPurchase, listBudgets, requestPurchase, updatePurchase } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { Permissions } from '../../lib/permissions';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { ProjectPicker } from '../projects/ProjectPicker';
import type { EditorProps } from './DocumentListPage';
import { LineEditor } from './LineEditor';
import { PartyPicker, StockItemPicker } from './pickers';
import { purchaseInput, purchaseValues } from './purchaseForm';
import { currentYear, financeKeys } from './queries';
import { useStoreDoc } from './useStoreDoc';

/** Purchase request editor: budget, supplier, lines linked to consumables. */
export function PurchaseFormModal({ id, ...props }: EditorProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm
      id={id}
      queryKey={(docId) => financeKeys.detail('purchases', docId)}
      load={getPurchase}
      onClose={props.onClose}
      title={t('common.edit')}
      size="xl"
      lines={8}
    >
      {(purchase) => <PurchaseForm purchase={purchase} {...props} />}
    </LoadedForm>
  );
}

function PurchaseForm({
  purchase,
  onClose,
  onCreated,
}: Omit<EditorProps, 'id'> & { purchase?: Purchase }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const store = useStoreDoc('purchases');
  const [v, set] = useFormValues(() => purchaseValues(purchase, i18n.language));
  const budgets = useQuery({
    queryKey: [...financeKeys.list('budgets'), 'choice', v.site_id, v.project_id],
    queryFn: ({ signal }) =>
      listBudgets(
        { site: v.site_id, project: v.project_id, year: currentYear(), limit: 100 },
        signal,
      ),
    enabled: Boolean(v.site_id),
  });
  const { errors, modal } = useFormSave({
    validate: () => purchaseInput(purchase ? { ...v, site_id: purchase.site_id } : v),
    save: (input) => (purchase ? updatePurchase(purchase.id, input) : requestPurchase(input)),
    success: t(purchase ? 'common.saved' : 'finance.purchases.requested'),
    onSaved: (saved) => {
      void store(saved);
      if (purchase) onClose();
      else onCreated(saved);
    },
  });
  const field = bindFields(v, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={purchase ? purchase.title : t('finance.purchases.new')}
      size="xl"
      submitLabel={purchase ? t('common.save') : t('finance.purchases.submit')}
    >
      <div className="grid @md:grid-cols-2 gap-4">
        {!purchase && (
          <SiteField
            defaultToMember
            value={v.site_id}
            onChange={(s) => set({ site_id: s, budget_id: '' })}
            isRequired
            error={errors.site_id}
          />
        )}
        <TextInput
          label={t('finance.fields.title')}
          isRequired
          maxLength={200}
          {...field('title')}
        />
        <ProjectPicker
          label={t('finance.fields.project')}
          site={v.site_id || undefined}
          value={v.project_id}
          onChange={(p) => set({ project_id: p, budget_id: '' })}
          error={errors.project_id}
        />
        <FilterSelect
          label={t('finance.fields.budget')}
          hint={t('finance.purchases.budgetHint')}
          {...field('budget_id')}
          allLabel={t('finance.none')}
          options={(budgets.data?.items ?? []).map((b) => ({ id: b.id, label: b.name }))}
        />
        {can(Permissions.supplierRead) && (
          <PartyPicker
            party="suppliers"
            label={t('finance.fields.supplier')}
            {...field('supplier_id')}
          />
        )}
        <TextInput
          label={t('finance.purchases.account')}
          hint={t('finance.purchases.accountHint')}
          inputMode="numeric"
          maxLength={8}
          {...field('account')}
        />
      </div>
      <TextAreaField
        label={t('finance.purchases.justification')}
        rows={3}
        {...field('justification')}
      />
      <LineEditor
        rows={v.rows}
        onChange={(rows) => set({ rows })}
        errors={errors}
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
