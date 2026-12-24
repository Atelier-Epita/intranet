import { useTranslation } from 'react-i18next';
import type { Item } from '../../api/inventoryTypes';
import type { Column } from '../../components/data-table/DataTable';
import { StatusBadge } from '../../components/StatusBadge';
import { ItemStatusBadge } from './ItemStatusBadge';
import { formatQuantity } from './queries';

/** Columns of the items table (secondary ones hidden on small screens). */
export function useItemColumns(): Column<Item>[] {
  const { t, i18n } = useTranslation();
  return [
    {
      id: 'name',
      sortable: true,
      header: t('inventory.fields.name'),
      isRowHeader: true,
      className: 'min-w-44 whitespace-normal',
      cell: (item) => (
        <div className="flex min-w-0 flex-col gap-1">
          <span className="break-words">{item.name}</span>
          <span className="@min-[38rem]:hidden font-mono font-normal text-tertiary text-xs">
            {item.short_code}
          </span>
          <span className="flex flex-wrap gap-1 empty:hidden">
            <span className="@lg:hidden">
              <ItemStatusBadge status={item.status} />
            </span>
            {(item.deleted_at || item.low_stock) && (
              <span className="contents">
                {item.deleted_at && (
                  <StatusBadge tone="error">{t('inventory.deleted')}</StatusBadge>
                )}
                {item.low_stock && (
                  <StatusBadge tone="warning">{t('inventory.lowStock')}</StatusBadge>
                )}
              </span>
            )}
          </span>
        </div>
      ),
    },
    {
      id: 'code',
      sortable: true,
      header: t('inventory.fields.code'),
      hideBelow: 'md',
      cell: (item) => <code className="whitespace-nowrap text-sm">{item.short_code}</code>,
    },
    {
      id: 'kind',
      sortable: true,
      header: t('inventory.fields.kind'),
      hideBelow: 'lg',
      cell: (item) => t(`inventory.kinds.${item.kind}`),
    },
    {
      id: 'status',
      sortable: true,
      header: t('inventory.fields.status'),
      hideBelow: 'sm',
      cell: (item) => <ItemStatusBadge status={item.status} />,
    },
    {
      id: 'site',
      sortable: true,
      header: t('inventory.fields.site'),
      hideBelow: 'lg',
      cell: (item) => item.site_id,
    },
    {
      id: 'quantity',
      sortable: true,
      header: t('inventory.fields.quantity'),
      hideBelow: 'sm',
      className: 'whitespace-nowrap',
      cell: (item) =>
        item.kind === 'consumable'
          ? formatQuantity(
              item.quantity,
              t(`inventory.units.${item.unit ?? 'piece'}`),
              i18n.language,
            )
          : '—',
    },
  ];
}
