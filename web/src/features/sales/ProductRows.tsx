import { useTranslation } from 'react-i18next';
import { TextInput } from '../../components/form/fields';
import { FilterSelect } from '../common/FilterSelect';
import { variantLabel } from './orderLines';
import type { ProductSectionProps } from './ProductSections';
import { ProductPicker } from './pickers';
import { useProduct } from './queries';
import { AddButton, RemoveButton, rowEditor, Section } from './rows';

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
      options={variants.map((v) => ({ id: v.sku, label: variantLabel(v) }))}
    />
  );
}
