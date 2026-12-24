import { useTranslation } from 'react-i18next';
import type { Product } from '../../api/salesTypes';
import type { Column } from '../../components/data-table/DataTable';
import { StatusBadge } from '../../components/StatusBadge';
import { ProductPrice } from './ProductPrice';

/** Columns of the product list; `categoryName` resolves a category id. */
export function useProductColumns(categoryName: (id?: string) => string): Column<Product>[] {
  const { t } = useTranslation();
  return [
    {
      id: 'name',
      sortable: true,
      header: t('sales.products.fields.name'),
      isRowHeader: true,
      cell: (p) => (
        <span className="flex flex-col">
          <span className="block max-w-[max(12rem,30cqi)] truncate font-medium">{p.name}</span>
          {p.sku && <code className="text-tertiary text-xs">{p.sku}</code>}
        </span>
      ),
    },
    {
      id: 'kind',
      sortable: true,
      header: t('sales.products.fields.kind'),
      hideBelow: 'sm',
      cell: (p) => t(`sales.kinds.${p.kind}`),
    },
    {
      id: 'category',
      header: t('sales.products.fields.category_id'),
      hideBelow: 'md',
      cell: (p) => categoryName(p.category_id),
    },
    {
      id: 'price',
      header: t('sales.products.priceHT'),
      cell: (p) => <ProductPrice product={p} />,
    },
    {
      id: 'variants',
      header: t('sales.products.variantsShort'),
      hideBelow: 'lg',
      cell: (p) =>
        p.components.length > 0
          ? t('sales.products.bundleOf', { count: p.components.length })
          : p.variants.length || '—',
    },
    {
      id: 'status',
      sortable: true,
      header: t('sales.products.fields.active'),
      hideBelow: 'sm',
      cell: (p) => (
        <StatusBadge tone={p.active ? 'success' : 'gray'}>
          {t(p.active ? 'sales.products.active' : 'sales.products.inactive')}
        </StatusBadge>
      ),
    },
  ];
}
