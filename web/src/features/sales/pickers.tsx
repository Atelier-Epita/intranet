import { useTranslation } from 'react-i18next';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { getProduct, listProducts } from '../../api/sales';
import type { Product } from '../../api/salesTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { ClearablePicker, type PickerProps } from '../../components/form/ClearablePicker';
import { formatMoney } from '../../lib/money';
import { salesKeys } from './access';
import { type Article, articleName, articlesOf, catalogPrice } from './orderLines';

/**
 * Product search-as-you-type picker (bundle components, order lines); `exclude` hides the edited
 * product, `bundles` also offers bundles, `activeOnly` hides products no longer on sale and
 * `category` keeps the products of a category and its subcategories.
 */
export function ProductPicker({
  exclude,
  bundles = false,
  activeOnly = false,
  category,
  placeholder,
  ...props
}: PickerProps<Product> & {
  exclude?: string;
  bundles?: boolean;
  activeOnly?: boolean;
  category?: string;
  placeholder?: string;
}) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Product>
      {...props}
      resolve={getProduct}
      resolveKey={salesKeys.product(props.value)}
      search={async (q, signal) =>
        (
          await listProducts(
            {
              q,
              limit: 10,
              active: activeOnly ? 'true' : undefined,
              ...(category && { category_id: category, descendants: true }),
            },
            signal,
          )
        ).items.filter((p) => p.id !== exclude && (bundles || p.components.length === 0))
      }
      queryKey={[...salesKeys.products(), 'picker', category ?? '', activeOnly, bundles]}
      getLabel={(p) => p.name}
      getDescription={(p) => p.sku || undefined}
      placeholder={placeholder ?? t('sales.products.pickerPlaceholder')}
      clearLabel={t('sales.products.pickerClear')}
    />
  );
}

/** Adds an article of a category: one entry for each variant, with its price. Always empty. */
export function ArticlePicker({
  category,
  bundles,
  label,
  placeholder,
  onPick,
}: {
  category: string;
  bundles: boolean;
  label: string;
  placeholder: string;
  onPick: (article: Article) => void;
}) {
  const { i18n } = useTranslation();
  return (
    <AsyncPicker<Article>
      label={label}
      placeholder={placeholder}
      value=""
      onChange={(_, article) => article && onPick(article)}
      search={async (q, signal) => {
        const { items } = await listProducts(
          { q, limit: 10, active: 'true', category_id: category, descendants: true },
          signal,
        );
        return articlesOf(items.filter((p) => bundles || p.components.length === 0));
      }}
      queryKey={[...salesKeys.products(), 'article-picker', category, bundles]}
      getId={(a) => a.id}
      getLabel={(a) => articleName(a.product, a.variant)}
      getDescription={({ product: p, variant }) =>
        [variant || p.sku, formatMoney(catalogPrice(p, variant), i18n.language)]
          .filter(Boolean)
          .join(' · ')
      }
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
