import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProduct, getProduct, listCategories, updateProduct } from '../../api/sales';
import {
  PRODUCT_KINDS,
  type Product,
  type ProductInput,
  type ProductKind,
} from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput, ToggleField } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { formatRate, VAT_RATES } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { PartyPicker } from '../finance/pickers';
import { salesKeys } from './access';
import { ProductAssets } from './ProductAssets';
import { ProductDetails } from './ProductDetails';
import { ComponentsSection, VariantsSection } from './ProductRows';
import { AttributesSection, Section, TasksSection } from './ProductSections';
import { InventoryItemPicker } from './pickers';
import { type ProductValues, productInput, productValues, salesFieldErrors } from './productForm';

interface ProductFormModalProps {
  /** Product to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
}

/** Creation or edition of a product (read-only details without the update right). */
export function ProductFormModal({ id, onClose }: ProductFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.product(id ?? ''),
    queryFn: ({ signal }) => getProduct(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <ProductForm onClose={onClose} />;
  if (query.data) return <ProductForm product={query.data} onClose={onClose} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('sales.open')} size="lg">
      <QueryState query={query} lines={6}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function ProductForm({ product, onClose }: { product?: Product; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const [v, setV] = useState<ProductValues>(() => productValues(product, i18n.language));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<ProductValues>) => setV((cur) => ({ ...cur, ...patch }));
  const categories = useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => listCategories({ limit: 200 }, signal),
  });
  const category = categories.data?.items.find((c) => c.id === v.category_id);
  const schema = category?.attributes ?? [];
  const save = useMutation({
    mutationFn: (input: ProductInput) =>
      product ? updateProduct(product.id, input) : createProduct(input),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: salesKeys.products() });
      toast.success(t('common.saved'));
      onClose();
    },
  });

  const title = product ? product.name : t('sales.products.new');
  if (product && !can(P.salesProductUpdate)) {
    return (
      <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={title} size="lg">
        <div className="flex flex-col gap-6">
          <ProductDetails product={product} categoryName={category?.name} />
          {can(P.salesAssetRead) && <ProductAssets productId={product.id} />}
        </div>
      </AppModal>
    );
  }

  const all = salesFieldErrors(mergeFieldErrors(errors, save.error));
  const text = (
    key: 'sku' | 'name' | 'unit' | 'price' | 'cost' | 'supplier_ref',
    errorKey: string,
    extra: Partial<Parameters<typeof TextInput>[0]> = {},
  ) => (
    <TextInput
      label={t(`sales.products.fields.${key}`)}
      value={v[key]}
      onChange={(value) => set({ [key]: key === 'sku' ? value.toUpperCase() : value })}
      error={all[errorKey]}
      {...extra}
    />
  );

  return (
    <FormModal
      isOpen
      variant="slideout"
      onOpenChange={(o) => !o && onClose()}
      title={title}
      size="xl"
      onSubmit={() => {
        const { input, errors: found } = productInput(v, schema);
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {text('name', 'name', { isRequired: true, maxLength: 200 })}
        {text('sku', 'sku', { maxLength: 40, hint: t('sales.products.skuHint') })}
        <SelectField
          label={t('sales.products.fields.kind')}
          isRequired
          value={v.kind}
          onChange={(kind) => set({ kind: kind as ProductKind })}
          options={PRODUCT_KINDS.map((k) => ({
            id: k,
            label: t(`sales.kinds.${k}`),
            supportingText: t(`sales.kindHints.${k}`),
          }))}
        />
        <SelectField
          label={t('sales.products.fields.category_id')}
          value={v.category_id}
          error={all.category_id}
          onChange={(id) => set({ category_id: id, variant_axes: [], variants: [] })}
          hint={t('sales.products.categoryHint')}
          options={[
            { id: '', label: t('sales.products.noCategory') },
            ...(categories.data?.items ?? []).map((c) => ({ id: c.id, label: c.name })),
          ]}
        />
        {text('price', 'price_cents', {
          isRequired: true,
          inputMode: 'decimal',
          hint: t('sales.products.priceHint'),
        })}
        <SelectField
          label={t('sales.products.fields.vat')}
          value={v.vat}
          error={all.vat_rate_bp}
          onChange={(vat) => set({ vat })}
          options={VAT_RATES.map((r) => ({ id: String(r), label: formatRate(r, i18n.language) }))}
        />
        {text('cost', 'cost_cents', { inputMode: 'decimal', hint: t('sales.products.costHint') })}
        {text('unit', 'unit', { maxLength: 16, placeholder: t('sales.products.unitPlaceholder') })}
      </div>
      <ToggleField
        label={t('sales.products.fields.active')}
        hint={t('sales.products.activeHint')}
        checked={v.active}
        onChange={(active) => set({ active })}
      />
      <TextAreaField
        label={t('sales.products.fields.description')}
        hint={t('sales.products.descriptionHint')}
        rows={3}
        maxLength={5000}
        value={v.description}
        error={all.description}
        onChange={(description) => set({ description })}
      />
      {(can(P.supplierRead) || can(P.inventoryRead)) && (
        <Section title={t('sales.products.sourcing')}>
          <div className="grid gap-4 sm:grid-cols-2">
            {can(P.supplierRead) && (
              <PartyPicker
                party="suppliers"
                label={t('sales.products.fields.supplier_id')}
                value={v.supplier_id}
                error={all.supplier_id}
                onChange={(id) => set({ supplier_id: id })}
              />
            )}
            {can(P.supplierRead) &&
              text('supplier_ref', 'supplier_ref', { maxLength: 100, isDisabled: !v.supplier_id })}
            {can(P.inventoryRead) && v.kind === 'good' && v.variants.length === 0 && (
              <InventoryItemPicker
                label={t('sales.products.fields.inventory_item_id')}
                value={v.inventory_item_id}
                error={all.inventory_item_id}
                onChange={(id) => set({ inventory_item_id: id })}
              />
            )}
          </div>
        </Section>
      )}
      <AttributesSection v={v} set={set} errors={all} schema={schema} />
      <VariantsSection
        v={v}
        set={set}
        errors={all}
        schema={schema}
        canLinkStock={can(P.inventoryRead)}
      />
      <ComponentsSection v={v} set={set} errors={all} productId={product?.id} />
      <TasksSection v={v} set={set} errors={all} />
      {product && can(P.salesAssetRead) && <ProductAssets productId={product.id} />}
    </FormModal>
  );
}
