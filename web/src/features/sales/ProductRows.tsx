import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import { CheckboxField, TextInput } from '../../components/form/fields';
import { FilterSelect } from '../common/FilterSelect';
import { AttributeInput, type ProductSectionProps } from './ProductSections';
import { InventoryItemPicker, ProductPicker } from './pickers';
import type { VariantValues } from './productForm';
import { useProduct } from './queries';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';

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
}: ProductSectionProps & { schema: readonly Attribute[]; canLinkStock: boolean }) {
  const { t } = useTranslation();
  const axes = schema.filter((a) => v.variant_axes.includes(a.key));
  if (axes.length === 0 || v.components.length > 0) return null;
  const rows = rowEditor(v.variants, (variants) => set({ variants }));
  return (
    <Section
      title={t('sales.products.variants')}
      hint={t('sales.products.variantsHint')}
      error={errors.variants}
    >
      {v.variants.map((x, i) => {
        const at = `variants[${i}].`;
        const n = i + 1;
        return (
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no identity before saving
          <div key={i} className="flex flex-col gap-3 rounded-lg bg-secondary p-3">
            <div className="grid @lg:grid-cols-3 gap-3">
              <TextInput
                label={t('sales.products.variantSku', { n })}
                value={x.sku}
                error={errors[`${at}sku`]}
                maxLength={40}
                onChange={(sku) => rows.update(i, { sku: sku.toUpperCase() })}
              />
              {axes.map((a) => (
                <AttributeInput
                  key={a.key}
                  a={a}
                  value={x.values[a.key] ?? ''}
                  error={errors[`${at}values.${a.key}`]}
                  onChange={(value) => rows.update(i, { values: { ...x.values, [a.key]: value } })}
                />
              ))}
              <TextInput
                label={t('sales.products.priceDelta')}
                value={x.delta}
                error={errors[`${at}price_delta_cents`]}
                inputMode="decimal"
                placeholder="0,00"
                onChange={(delta) => rows.update(i, { delta })}
              />
            </div>
            <div className="flex flex-wrap items-end gap-3">
              {canLinkStock && (
                <InventoryItemPicker
                  className="min-w-56 flex-1"
                  label={t('sales.products.fields.inventory_item_id')}
                  value={x.inventory_item_id}
                  error={errors[`${at}inventory_item_id`]}
                  onChange={(id) => rows.update(i, { inventory_item_id: id })}
                />
              )}
              <CheckboxField
                className="mb-2"
                label={t('sales.products.active')}
                checked={x.active}
                onChange={(active) => rows.update(i, { active })}
              />
              <RemoveButton
                label={t('sales.products.removeVariant', { n })}
                onPress={() => rows.remove(i)}
              />
            </div>
          </div>
        );
      })}
      <AddButton
        label={t('sales.products.addVariant')}
        isDisabled={v.variants.length >= 200}
        onPress={() => rows.add({ ...EMPTY_VARIANT, sku: v.sku ? `${v.sku}-` : '' })}
      />
    </Section>
  );
}

/** Bundle contents: products (and variants) sold together, with quantities. */
export function ComponentsSection({
  v,
  set,
  errors,
  productId,
}: ProductSectionProps & { productId?: string }) {
  const { t } = useTranslation();
  if (v.variants.length > 0) return null;
  const rows = rowEditor(v.components, (components) => set({ components }));
  return (
    <Section
      title={t('sales.products.components')}
      hint={t('sales.products.componentsHint')}
      error={errors.components}
    >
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
              onChange={(id) => rows.update(i, { product_id: id })}
            />
            <VariantSelect
              productId={c.product_id}
              value={c.variant_sku}
              error={errors[`${at}variant_sku`]}
              onChange={(sku) => rows.update(i, { variant_sku: sku })}
            />
            <TextInput
              className="w-24"
              label={t('sales.products.quantity')}
              value={c.quantity}
              inputMode="numeric"
              error={errors[`${at}quantity`]}
              onChange={(quantity) => rows.update(i, { quantity })}
            />
            <RemoveButton
              label={t('sales.products.removeComponent', { n })}
              onPress={() => rows.remove(i)}
            />
          </div>
        );
      })}
      <AddButton
        label={t('sales.products.addComponent')}
        isDisabled={v.components.length >= 20}
        onPress={() => rows.add({ product_id: '', variant_sku: '', quantity: '1' })}
      />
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
  const variants = useProduct(productId)?.variants ?? [];
  return (
    <FilterSelect
      className="w-36"
      label={t('sales.products.componentVariant')}
      value={value}
      error={error}
      isDisabled={variants.length === 0}
      onChange={onChange}
      allLabel="—"
      options={variants.map((v) => ({ id: v.sku, label: v.sku }))}
    />
  );
}
