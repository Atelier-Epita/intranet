import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getProduct } from '../../api/sales';
import type { Attribute } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { salesKeys } from './access';
import { AttributeInput, RemoveButton, Section } from './ProductSections';
import { InventoryItemPicker, ProductPicker } from './pickers';
import type { ComponentValues, ProductValues, VariantValues } from './productForm';

interface SectionProps {
  v: ProductValues;
  set: (patch: Partial<ProductValues>) => void;
  errors: FieldErrors;
}

const EMPTY_VARIANT: VariantValues = {
  sku: '',
  values: {},
  delta: '',
  inventory_item_id: '',
  active: true,
};

/** Variants: one row per combination of the axis values (own SKU, price delta, stock item). */
export function VariantsSection({
  v,
  set,
  errors,
  schema,
  canLinkStock,
}: SectionProps & { schema: readonly Attribute[]; canLinkStock: boolean }) {
  const { t } = useTranslation();
  const axes = schema.filter((a) => v.variant_axes.includes(a.key));
  if (axes.length === 0 || v.components.length > 0) return null;
  const update = (i: number, patch: Partial<VariantValues>) =>
    set({ variants: v.variants.map((x, j) => (j === i ? { ...x, ...patch } : x)) });
  return (
    <Section title={t('sales.products.variants')} hint={t('sales.products.variantsHint')}>
      {errors.variants && (
        <p role="alert" className="text-error-primary text-sm">
          {t(`validation.${errors.variants}` as 'validation.invalid')}
        </p>
      )}
      {v.variants.map((x, i) => {
        const at = `variants[${i}].`;
        const n = i + 1;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
            <div className="grid gap-3 sm:grid-cols-3">
              <TextInput
                label={t('sales.products.variantSku', { n })}
                value={x.sku}
                error={errors[`${at}sku`]}
                maxLength={40}
                onChange={(sku) => update(i, { sku: sku.toUpperCase() })}
              />
              {axes.map((a) => (
                <AttributeInput
                  key={a.key}
                  a={a}
                  value={x.values[a.key] ?? ''}
                  error={errors[`${at}values.${a.key}`]}
                  onChange={(value) => update(i, { values: { ...x.values, [a.key]: value } })}
                />
              ))}
              <TextInput
                label={t('sales.products.priceDelta')}
                value={x.delta}
                error={errors[`${at}price_delta_cents`]}
                inputMode="decimal"
                placeholder="0,00"
                onChange={(delta) => update(i, { delta })}
              />
            </div>
            <div className="flex flex-wrap items-end gap-3">
              {canLinkStock && (
                <InventoryItemPicker
                  className="min-w-56 flex-1"
                  label={t('sales.products.fields.inventory_item_id')}
                  value={x.inventory_item_id}
                  error={errors[`${at}inventory_item_id`]}
                  onChange={(id) => update(i, { inventory_item_id: id })}
                />
              )}
              <CheckboxField
                className="mb-2"
                label={t('sales.products.active')}
                checked={x.active}
                onChange={(active) => update(i, { active })}
              />
              <RemoveButton
                label={t('sales.products.removeVariant', { n })}
                onPress={() => set({ variants: v.variants.filter((_, j) => j !== i) })}
              />
            </div>
          </div>
        );
      })}
      <Button
        className="self-start"
        color="secondary"
        size="sm"
        iconLeading={Plus}
        isDisabled={v.variants.length >= 200}
        onPress={() =>
          set({ variants: [...v.variants, { ...EMPTY_VARIANT, sku: v.sku ? `${v.sku}-` : '' }] })
        }
      >
        {t('sales.products.addVariant')}
      </Button>
    </Section>
  );
}

/** Bundle contents: products (and variants) sold together, with quantities. */
export function ComponentsSection({
  v,
  set,
  errors,
  productId,
}: SectionProps & { productId?: string }) {
  const { t } = useTranslation();
  if (v.variants.length > 0) return null;
  const update = (i: number, patch: Partial<ComponentValues>) =>
    set({ components: v.components.map((x, j) => (j === i ? { ...x, ...patch } : x)) });
  return (
    <Section title={t('sales.products.components')} hint={t('sales.products.componentsHint')}>
      {errors.components && (
        <p role="alert" className="text-error-primary text-sm">
          {t(`validation.${errors.components}` as 'validation.invalid')}
        </p>
      )}
      {v.components.map((c, i) => {
        const at = `components[${i}].`;
        const n = i + 1;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="flex flex-wrap items-end gap-3">
            <ProductPicker
              className="min-w-56 flex-[2]"
              label={t('sales.products.componentProduct', { n })}
              value={c.product_id}
              exclude={productId}
              error={errors[`${at}product_id`]}
              onChange={(id, p) => update(i, { product_id: id, label: p?.name ?? '' })}
            />
            <VariantSelect
              productId={c.product_id}
              value={c.variant_sku}
              error={errors[`${at}variant_sku`]}
              onChange={(sku) => update(i, { variant_sku: sku })}
            />
            <TextInput
              className="w-24"
              label={t('sales.products.quantity')}
              value={c.quantity}
              inputMode="numeric"
              error={errors[`${at}quantity`]}
              onChange={(quantity) => update(i, { quantity })}
            />
            <RemoveButton
              label={t('sales.products.removeComponent', { n })}
              onPress={() => set({ components: v.components.filter((_, j) => j !== i) })}
            />
          </div>
        );
      })}
      <Button
        className="self-start"
        color="secondary"
        size="sm"
        iconLeading={Plus}
        isDisabled={v.components.length >= 20}
        onPress={() =>
          set({
            components: [
              ...v.components,
              { product_id: '', label: '', variant_sku: '', quantity: '1' },
            ],
          })
        }
      >
        {t('sales.products.addComponent')}
      </Button>
    </Section>
  );
}

/** Variant of a component product, chosen among the variants of the picked product. */
function VariantSelect({
  productId,
  value,
  error,
  onChange,
}: {
  productId: string;
  value: string;
  error?: string;
  onChange: (sku: string) => void;
}) {
  const { t } = useTranslation();
  const product = useQuery({
    queryKey: salesKeys.product(productId),
    queryFn: ({ signal }) => getProduct(productId, signal),
    enabled: Boolean(productId),
    staleTime: 5 * 60_000,
  });
  const variants = product.data?.variants ?? [];
  return (
    <SelectField
      className="w-36"
      label={t('sales.products.componentVariant')}
      value={value || NONE}
      error={error}
      isDisabled={variants.length === 0}
      onChange={(sku) => onChange(sku === NONE ? '' : sku)}
      options={[{ id: NONE, label: '—' }, ...variants.map((v) => ({ id: v.sku, label: v.sku }))]}
    />
  );
}

const NONE = 'none';
