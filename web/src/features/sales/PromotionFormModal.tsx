import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  createPromotion,
  getProduct,
  getPromotion,
  listCategories,
  updatePromotion,
} from '../../api/sales';
import {
  PROMOTION_KINDS,
  PROMOTION_SCOPES,
  PROMOTION_STACKINGS,
  type PromotionInput,
  type PromotionKind,
  type PromotionScope,
  type PromotionStacking,
} from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import {
  CheckboxField,
  SelectField,
  TextAreaField,
  TextInput,
  ToggleField,
} from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';
import { ProductPicker } from './pickers';
import { type PromotionValues, promotionInput, promotionValues, toggleId } from './promotionForm';

interface PromotionFormModalProps {
  /** Promotion to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
}

/** Creation or edition of a promotion (read-only without the update right). */
export function PromotionFormModal({ id, onClose }: PromotionFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.promotion(id ?? ''),
    queryFn: ({ signal }) => getPromotion(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <PromotionForm onClose={onClose} />;
  if (query.data) return <PromotionForm promotion={query.data} onClose={onClose} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('sales.open')} size="lg">
      <QueryState query={query} lines={6}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function PromotionForm({
  promotion,
  onClose,
}: {
  promotion?: Awaited<ReturnType<typeof getPromotion>>;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [v, setV] = useState<PromotionValues>(() => promotionValues(promotion, i18n.language));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<PromotionValues>) => setV((cur) => ({ ...cur, ...patch }));
  const readOnly = Boolean(promotion) && !can(P.salesPromotionUpdate);
  const categories = useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => listCategories({ limit: 200 }, signal),
    enabled: v.scope === 'category',
  });
  const save = useMutation({
    mutationFn: (input: PromotionInput) =>
      promotion ? updatePromotion(promotion.id, input) : createPromotion(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: salesKeys.promotions() });
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);
  const percent = v.kind === 'percent';

  const title = promotion ? promotion.name : t('sales.promotions.new');
  const fields = (
    <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('sales.promotions.fields.name')}
          isRequired
          maxLength={200}
          value={v.name}
          error={all.name}
          onChange={(name) => set({ name })}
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
          value={v.value}
          error={all.value}
          onChange={(value) => set({ value })}
        />
        <SelectField
          label={t('sales.promotions.fields.scope')}
          isRequired
          value={v.scope}
          hint={t(`sales.promotions.scopeHints.${v.scope}`)}
          onChange={(scope) => set({ scope: scope as PromotionScope })}
          options={PROMOTION_SCOPES.map((s) => ({
            id: s,
            label: t(`sales.promotions.scopes.${s}`),
          }))}
        />
        <SelectField
          label={t('sales.promotions.fields.stacking')}
          value={v.stacking}
          hint={t(`sales.promotions.stackingHints.${v.stacking}`)}
          onChange={(stacking) => set({ stacking: stacking as PromotionStacking })}
          options={PROMOTION_STACKINGS.map((s) => ({
            id: s,
            label: t(`sales.promotions.stackings.${s}`),
          }))}
        />
        <DateField
          label={t('sales.promotions.fields.starts_on')}
          value={v.starts_on}
          error={all.starts_on}
          onChange={(starts_on) => set({ starts_on })}
        />
        <DateField
          label={t('sales.promotions.fields.ends_on')}
          value={v.ends_on}
          error={all.ends_on}
          min={v.starts_on || undefined}
          onChange={(ends_on) => set({ ends_on })}
        />
        <TextInput
          label={t('sales.promotions.fields.min_order')}
          inputMode="decimal"
          hint={t('sales.promotions.minOrderHint')}
          value={v.min_order}
          error={all.min_order}
          onChange={(min_order) => set({ min_order })}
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
          {(categories.data?.items ?? []).map((c) => (
            <CheckboxField
              key={c.id}
              label={c.name}
              checked={v.category_ids.includes(c.id)}
              onChange={(on) => set({ category_ids: toggleId(v.category_ids, c.id, on) })}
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
        value={v.description}
        error={all.description}
        onChange={(description) => set({ description })}
      />
    </fieldset>
  );
  if (readOnly) {
    return (
      <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={title} size="lg">
        {fields}
      </AppModal>
    );
  }
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={title}
      size="lg"
      onSubmit={() => {
        const { input, errors: found } = promotionInput(v);
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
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
  const product = useQuery({
    queryKey: salesKeys.product(id),
    queryFn: ({ signal }) => getProduct(id, signal),
    retry: false,
    staleTime: 5 * 60_000,
  });
  const name = product.data?.name ?? id;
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
