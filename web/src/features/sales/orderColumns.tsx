import { useTranslation } from 'react-i18next';
import type { Order } from '../../api/salesTypes';
import type { Column } from '../../components/data-table/DataTable';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { useSiteName } from '../common/SiteField';
import { CustomerName, OrderStatusBadge } from './orderUi';

/** Columns of the order list. */
export function useOrderColumns(): Column<Order>[] {
  const { t, i18n } = useTranslation();
  const siteName = useSiteName();
  return [
    {
      id: 'number',
      sortable: true,
      header: t('sales.orders.fields.number'),
      isRowHeader: true,
      cell: (o) => (
        <span className="flex flex-col">
          <code className="text-sm font-medium">{o.number}</code>
          {o.subject && (
            <span className="text-tertiary block max-w-[max(12rem,30cqi)] truncate text-xs">
              {o.subject}
            </span>
          )}
        </span>
      ),
    },
    {
      id: 'customer',
      header: t('sales.orders.fields.customer'),
      hideBelow: 'sm',
      cell: (o) => <CustomerName id={o.customer_id} />,
    },
    {
      id: 'date',
      sortable: true,
      header: t('sales.orders.fields.created_at'),
      hideBelow: 'md',
      cell: (o) => formatDate(o.created_at, i18n.language),
    },
    {
      id: 'site',
      sortable: true,
      header: t('sales.orders.fields.site'),
      hideBelow: 'lg',
      cell: (o) => siteName(o.site_id),
    },
    {
      id: 'delivery',
      sortable: true,
      header: t('sales.orders.fields.delivery_date'),
      hideBelow: 'lg',
      cell: (o) => (o.delivery_date ? formatDate(o.delivery_date, i18n.language) : '—'),
    },
    {
      id: 'total',
      sortable: true,
      header: t('sales.orders.fields.total'),
      className: 'text-right tabular-nums whitespace-nowrap',
      cell: (o) => formatMoney(o.totals.gross_cents, i18n.language),
    },
    {
      id: 'status',
      sortable: true,
      header: t('sales.orders.fields.status'),
      cell: (o) => <OrderStatusBadge status={o.status} />,
    },
  ];
}
