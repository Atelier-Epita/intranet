import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { createPromotion, getPromotion, updatePromotion } from '../../api/sales';
import {
  PROMOTION_KINDS,
  PROMOTION_SCOPES,
  PROMOTION_STACKINGS,
  type Promotion,
  type PromotionKind,
} from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { FormModal } from '../../components/form/FormModal';
import {
  CheckboxField,
  SelectField,
  TextAreaField,
  TextInput,
  ToggleField,
} from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { AppModal } from '../../components/overlay/AppModal';
import { Permissions as P } from '../../lib/permissions';
import { toggle } from '../../lib/toggle';
import { salesKeys } from './access';
import { ProductPicker } from './pickers';
import { promotionInput, promotionValues } from './promotionForm';
import { useAllCategories, useProduct } from './queries';

interface PromotionFormModalProps {
  /** Promotion to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
}

/** Creation or edition of a promotion (read-only without the update right). */
export function PromotionFormModal({ id, onClose }: PromotionFormModalProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm
      id={id}
      queryKey={salesKeys.promotion}
      load={getPromotion}
      onClose={onClose}
      title={t('sales.open')}
      size="lg"
      lines={6}
    >
      {(promotion) => <PromotionForm promotion={promotion} onClose={onClose} />}
    </LoadedForm>
  );
}

function PromotionForm({ promotion, onClose }: { promotion?: Promotion; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [v, set] = useFormValues(() => promotionValues(promotion, i18n.language));
  const readOnly = Boolean(promotion) && !can(P.salesPromotionUpdate);
  const categories = useAllCategories({ enabled: v.scope === 'category' });
  const form = useFormSave({
    validate: () => promotionInput(v),
    save: (input) => (promotion ? updatePromotion(promotion.id, input) : createPromotion(input)),
    invalidate: [salesKeys.promotions()],
    onSaved: onClose,
  });
  const all = form.errors;
  const field = bindFields(v, set, all);
  const percent = v.kind === 'percent';

  const title = promotion ? promotion.name : t('sales.promotions.new');
  const fields = (
    <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-4">
      <div className="grid @md:grid-cols-2 gap-4">
        <TextInput
          label={t('sales.promotions.fields.name')}
          isRequired
          maxLength={200}
          {...field('name')}
        />
        <TextInput
          label={t('sales.promotions.fields.code')}
          maxLength={40}
          hint={t('sales.promotions.codeHint')}
          value={v.code}
          error={all.code}
          onChange={(code) => set({ code: code.toUpperCase() })}
        />
        <SelectField
          label={t('sales.promotions.fields.kind')}
          isRequired
          value={v.kind}
          onChange={(kind) => set({ kind: kind as PromotionKind, value: '' })}
          options={PROMOTION_KINDS.map((k) => ({ id: k, label: t(`sales.promotions.kinds.${k}`) }))}
        />
        <TextInput
          label={t(percent ? 'sales.promotions.fields.percent' : 'sales.promotions.fields.amount')}
          isRequired
          inputMode="decimal"
          {...field('value')}
        />
        <SelectField
          label={t('sales.promotions.fields.scope')}
          isRequired
          hint={t(`sales.promotions.scopeHints.${v.scope}`)}
          {...field('scope')}
          options={PROMOTION_SCOPES.map((s) => ({
            id: s,
            label: t(`sales.promotions.scopes.${s}`),
          }))}
        />
        <SelectField
          label={t('sales.promotions.fields.stacking')}
          hint={t(`sales.promotions.stackingHints.${v.stacking}`)}
          {...field('stacking')}
          options={PROMOTION_STACKINGS.map((s) => ({
            id: s,
            label: t(`sales.promotions.stackings.${s}`),
          }))}
        />
        <DateField label={t('sales.promotions.fields.starts_on')} {...field('starts_on')} />
        <DateField
          label={t('sales.promotions.fields.ends_on')}
          min={v.starts_on || undefined}
          {...field('ends_on')}
        />
        <TextInput
          label={t('sales.promotions.fields.min_order')}
          inputMode="decimal"
          hint={t('sales.promotions.minOrderHint')}
          {...field('min_order')}
        />
      </div>
      {v.scope === 'product' && (
        <ProductTargets
          ids={v.product_ids}
          error={all.product_ids}
          onChange={(product_ids) => set({ product_ids })}
        />
      )}
      {v.scope === 'category' && (
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-1 font-medium text-secondary text-sm">
            {t('sales.promotions.fields.category_ids')}
          </legend>
          {categories.map((c) => (
            <CheckboxField
              key={c.id}
              label={c.name}
              checked={v.category_ids.includes(c.id)}
              onChange={(on) => set({ category_ids: toggle(v.category_ids, c.id, on) })}
            />
          ))}
          {all.category_ids && (
            <p className="text-error-primary text-sm">{t('validation.required')}</p>
          )}
        </fieldset>
      )}
      <ToggleField
        label={t('sales.promotions.fields.active')}
        hint={t('sales.promotions.activeHint')}
        checked={v.active}
        onChange={(active) => set({ active })}
      />
      <TextAreaField
        label={t('sales.promotions.fields.description')}
        rows={3}
        maxLength={2000}
        {...field('description')}
      />
    </fieldset>
  );
  if (readOnly) {
    return (
      <AppModal onClose={onClose} title={title} size="lg" shareable>
        {fields}
      </AppModal>
    );
  }
  return (
    <FormModal
      onClose={onClose}
      title={title}
      size="lg"
      shareable={Boolean(promotion)}
      {...form.modal}
    >
      {fields}
    </FormModal>
  );
}

function ProductTargets({
  ids,
  error,
  onChange,
}: {
  ids: string[];
  error?: string;
  onChange: (ids: string[]) => void;
}) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-2">
      {/* Remounted after each pick to start a new search. */}
      <ProductPicker
        key={ids.length}
        bundles
        label={t('sales.promotions.fields.product_ids')}
        value=""
        error={error}
        onChange={(id) => id && !ids.includes(id) && onChange([...ids, id])}
      />
      <ul className="flex flex-wrap gap-2">
        {ids.map((id) => (
          <li key={id}>
            <TargetChip id={id} onRemove={() => onChange(ids.filter((i) => i !== id))} />
          </li>
        ))}
      </ul>
    </div>
  );
}

function TargetChip({ id, onRemove }: { id: string; onRemove: () => void }) {
  const { t } = useTranslation();
  const name = useProduct(id, { retry: false })?.name ?? id;
  return (
    <span className="inline-flex items-center gap-1 rounded-full bg-secondary py-0.5 pr-1 pl-3 text-sm ring-1 ring-secondary">
      {name}
      <Button
        size="sm"
        color="tertiary"
        aria-label={t('sales.promotions.removeTarget', { name })}
        onPress={onRemove}
      >
        ×
      </Button>
    </span>
  );
}
