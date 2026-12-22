import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { getProduct, listProducts } from '../../api/sales';
import type { Product } from '../../api/salesTypes';
import { ClearablePicker, type PickerProps } from '../../components/form/ClearablePicker';
import { salesKeys } from './access';

/**
 * Product search-as-you-type picker (bundle components, order lines); `exclude` hides the edited
 * product, `bundles` also offers bundles and `activeOnly` hides products no longer on sale.
 */
export function ProductPicker({
  exclude,
  bundles = false,
  activeOnly = false,
  ...props
}: PickerProps<Product> & {
  exclude?: string;
  bundles?: boolean;
  activeOnly?: boolean;
}) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Product>
      {...props}
      resolve={getProduct}
      resolveKey={salesKeys.product(props.value)}
      search={async (q, signal) =>
        (
          await listProducts({ q, limit: 10, active: activeOnly ? 'true' : undefined }, signal)
        ).items.filter((p) => p.id !== exclude && (bundles || p.components.length === 0))
      }
      queryKey={[...salesKeys.products(), 'picker']}
      getLabel={(p) => p.name}
      getDescription={(p) => p.sku || undefined}
      placeholder={t('sales.products.pickerPlaceholder')}
      clearLabel={t('sales.products.pickerClear')}
    />
  );
}

/** Inventory item picker (stock reference of a good or a variant). */
export function InventoryItemPicker(props: PickerProps<Item>) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Item>
      {...props}
      resolve={getItem}
      resolveKey={['inventory', 'detail', props.value]}
      search={async (q, signal) => (await listItems({ q, limit: 8 }, signal)).items}
      queryKey={['inventory', 'list', 'sales-picker']}
      getLabel={(i) => i.name}
      getDescription={(i) => i.short_code}
      placeholder={t('sales.products.itemPlaceholder')}
      clearLabel={t('sales.products.itemClear')}
    />
  );
}
