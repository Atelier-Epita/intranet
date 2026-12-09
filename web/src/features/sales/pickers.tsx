import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { getProduct, listProducts } from '../../api/sales';
import type { Product } from '../../api/salesTypes';
import { ClearablePicker } from '../finance/pickers';
import { salesKeys } from './access';

interface PickerProps {
  value: string;
  label?: string;
  'aria-label'?: string;
  error?: string;
  hint?: string;
  isDisabled?: boolean;
  className?: string;
}

/**
 * Product search-as-you-type picker (bundle components, order lines); `exclude` hides the edited
 * product, `bundles` also offers bundles and `activeOnly` hides products no longer on sale.
 */
export function ProductPicker({
  exclude,
  bundles = false,
  activeOnly = false,
  onChange,
  ...props
}: PickerProps & {
  exclude?: string;
  bundles?: boolean;
  activeOnly?: boolean;
  onChange: (id: string, product?: Product) => void;
}) {
  const { t } = useTranslation();
  const resolved = useQuery({
    queryKey: salesKeys.product(props.value),
    queryFn: ({ signal }) => getProduct(props.value, signal),
    enabled: Boolean(props.value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<Product>
      {...props}
      onChange={onChange}
      resolved={resolved.data?.name}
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
export function InventoryItemPicker({
  onChange,
  ...props
}: PickerProps & { onChange: (id: string) => void }) {
  const { t } = useTranslation();
  const linked = useQuery({
    queryKey: ['inventory', 'detail', props.value],
    queryFn: ({ signal }) => getItem(props.value, signal),
    enabled: Boolean(props.value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<Item>
      {...props}
      onChange={(id) => onChange(id)}
      resolved={linked.data?.name}
      search={async (q, signal) => (await listItems({ q, limit: 8 }, signal)).items}
      queryKey={['inventory', 'list', 'sales-picker']}
      getLabel={(i) => i.name}
      getDescription={(i) => i.short_code}
      placeholder={t('sales.products.itemPlaceholder')}
      clearLabel={t('sales.products.itemClear')}
    />
  );
}
