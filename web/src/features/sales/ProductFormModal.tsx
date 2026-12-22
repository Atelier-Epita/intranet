import { useTranslation } from 'react-i18next';
import { createProduct, getProduct, updateProduct } from '../../api/sales';
import { PRODUCT_KINDS, type Product } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput, ToggleField } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { AppModal } from '../../components/overlay/AppModal';
import { formatRate, VAT_RATES } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { PartyPicker } from '../finance/pickers';
import { salesKeys } from './access';
import { ProductAssets } from './ProductAssets';
import { ProductDetails } from './ProductDetails';
import { ComponentsSection, VariantsSection } from './ProductRows';
import { AttributesSection, TasksSection } from './ProductSections';
import { InventoryItemPicker } from './pickers';
import { productInput, productValues, salesFieldErrors } from './productForm';
import { useAllCategories } from './queries';
import { Section } from './rows';

interface ProductFormModalProps {
  /** Product to edit; undefined to create one. */
  id?: string;
  onClose: () => void;
}

/** Creation or edition of a product (read-only details without the update right). */
export function ProductFormModal({ id, onClose }: ProductFormModalProps) {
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
      {(product) => <ProductForm product={product} onClose={onClose} />}
    </LoadedForm>
  );
}

function ProductForm({ product, onClose }: { product?: Product; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [v, set] = useFormValues(() => productValues(product, i18n.language));
  const categories = useAllCategories();
  const category = categories.find((c) => c.id === v.category_id);
  const schema = category?.attributes ?? [];
  const form = useFormSave({
    validate: () => productInput(v, schema),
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
          {can(P.salesAssetRead) && <ProductAssets productId={product.id} />}
        </div>
      </AppModal>
    );
  }

  const all = salesFieldErrors(form.errors);
  const field = bindFields(v, set, all);

  return (
    <FormModal variant="slideout" onClose={onClose} title={title} size="xl" {...form.modal}>
      <div className="grid gap-4 sm:grid-cols-2">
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
            ...categories.map((c) => ({ id: c.id, label: c.name })),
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
          <div className="grid gap-4 sm:grid-cols-2">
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
