import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createProduct, getProduct, updateProduct } from '../../api/sales';
import { PRODUCT_KINDS, type Product, type ProductInput } from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput, ToggleField } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { AppModal } from '../../components/overlay/AppModal';
import { Skeleton } from '../../components/Skeleton';
import { formatRate, VAT_RATES } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { PartyPicker } from '../finance/pickers';
import { salesKeys } from './access';
import { categoryOptions } from './categoryTree';
import { OptionGroupsSection, PersonalizationSection } from './OptionSections';
import { ProductAssets } from './ProductAssets';
import { ProductConfigurationDetails } from './ProductConfigurationDetails';
import { ProductDetails } from './ProductDetails';
import { ComponentsSection, VariantsSection } from './ProductRows';
import { AttributesSection, TasksSection } from './ProductSections';
import { InventoryItemPicker } from './pickers';
import {
  defaultValues,
  productInput,
  productValues,
  reprefill,
  salesFieldErrors,
} from './productForm';
import { useAllCategories, useEffectiveCategory } from './queries';
import { Section } from './rows';

interface ProductFormModalProps {
  /** Product to edit; undefined to create one. */
  id?: string;
  /** Category of a new product. */
  category?: string;
  onClose: () => void;
}

/** Creation or edition of a product (read-only details without the update right). */
export function ProductFormModal({ id, category, onClose }: ProductFormModalProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm
      id={id}
      queryKey={salesKeys.product}
      load={getProduct}
      onClose={onClose}
      title={t('sales.open')}
      size="lg"
      lines={6}
    >
      {(product) => <ProductForm product={product} initialCategory={category} onClose={onClose} />}
    </LoadedForm>
  );
}

function ProductForm({
  product,
  initialCategory = '',
  onClose,
}: {
  product?: Product;
  initialCategory?: string;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [v, set] = useFormValues(() => ({
    ...productValues(product, i18n.language),
    ...(product ? {} : { category_id: initialCategory }),
  }));
  const categories = useAllCategories();
  const category = categories.find((c) => c.id === v.category_id);
  const effective = useEffectiveCategory(v.category_id);
  const above = v.category_id ? effective.data : undefined;
  const schema = above?.attributes ?? [];
  // Without the schema the attributes would be lost.
  const isReady = !v.category_id || above !== undefined;

  // A new product follows the defaults of its category until the user types something else.
  const [prefill, setPrefill] = useState(() => defaultValues());
  const next = defaultValues(above?.defaults);
  if (!product && isReady && JSON.stringify(next) !== JSON.stringify(prefill)) {
    setPrefill(next);
    set(reprefill(v, prefill, next));
  }

  const form = useFormSave<ProductInput, Product>({
    validate: () =>
      isReady
        ? productInput(
            v,
            schema,
            (above?.fields ?? []).map((f) => f.key),
          )
        : {},
    save: (input) => (product ? updateProduct(product.id, input) : createProduct(input)),
    invalidate: [salesKeys.products()],
    onSaved: onClose,
  });

  const title = product ? product.name : t('sales.products.new');
  if (product && !can(P.salesProductUpdate)) {
    return (
      <AppModal onClose={onClose} title={title} size="lg">
        <div className="flex flex-col gap-6">
          <ProductDetails product={product} categoryName={category?.name} />
          <ProductConfigurationDetails id={product.id} />
          {can(P.salesAssetRead) && <ProductAssets productId={product.id} />}
        </div>
      </AppModal>
    );
  }

  const all = salesFieldErrors(form.errors);
  const field = bindFields(v, set, all);

  return (
    <FormModal onClose={onClose} title={title} size="xl" {...form.modal}>
      <div className="grid @md:grid-cols-2 gap-4">
        <TextInput
          label={t('sales.products.fields.name')}
          isRequired
          maxLength={200}
          {...field('name')}
        />
        <TextInput
          label={t('sales.products.fields.sku')}
          maxLength={40}
          hint={t('sales.products.skuHint')}
          {...field('sku')}
          onChange={(sku) => set({ sku: sku.toUpperCase() })}
        />
        <SelectField
          label={t('sales.products.fields.kind')}
          isRequired
          {...field('kind')}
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
            ...categoryOptions(categories),
          ]}
        />
        <TextInput
          label={t('sales.products.fields.price')}
          isRequired
          inputMode="decimal"
          hint={t('sales.products.priceHint')}
          {...field('price', 'price_cents')}
        />
        <SelectField
          label={t('sales.products.fields.vat')}
          {...field('vat', 'vat_rate_bp')}
          options={VAT_RATES.map((r) => ({ id: String(r), label: formatRate(r, i18n.language) }))}
        />
        <TextInput
          label={t('sales.products.fields.cost')}
          inputMode="decimal"
          hint={t('sales.products.costHint')}
          {...field('cost', 'cost_cents')}
        />
        <TextInput
          label={t('sales.products.fields.unit')}
          maxLength={16}
          placeholder={t('sales.products.unitPlaceholder')}
          {...field('unit')}
        />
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
        {...field('description')}
      />
      {(can(P.supplierRead) || can(P.inventoryRead)) && (
        <Section title={t('sales.products.sourcing')}>
          <div className="grid @md:grid-cols-2 gap-4">
            {can(P.supplierRead) && (
              <PartyPicker
                party="suppliers"
                label={t('sales.products.fields.supplier_id')}
                {...field('supplier_id')}
              />
            )}
            {can(P.supplierRead) && (
              <TextInput
                label={t('sales.products.fields.supplier_ref')}
                maxLength={100}
                isDisabled={!v.supplier_id}
                {...field('supplier_ref')}
              />
            )}
            {can(P.inventoryRead) && v.kind === 'good' && v.variants.length === 0 && (
              <InventoryItemPicker
                label={t('sales.products.fields.inventory_item_id')}
                {...field('inventory_item_id')}
              />
            )}
          </div>
        </Section>
      )}
      {effective.isError && (
        <ProblemAlert error={effective.error} onRetry={() => effective.refetch()} />
      )}
      {v.category_id && effective.isPending && <Skeleton lines={2} />}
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
      <OptionGroupsSection
        groups={v.option_groups}
        onChange={(option_groups) => set({ option_groups })}
        errors={all}
        categories={categories}
        inherited={above?.option_groups}
      />
      <PersonalizationSection
        fields={v.fields}
        onChange={(fields) => set({ fields })}
        errors={all}
        inherited={above?.fields}
      />
      {product && can(P.salesAssetRead) && <ProductAssets productId={product.id} />}
    </FormModal>
  );
}
