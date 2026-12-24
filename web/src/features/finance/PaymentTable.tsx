import { useTranslation } from 'react-i18next';
import type { Payment } from '../../api/financeOpsTypes';
import { type Column, DataTable, type DataTableProps } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { Money } from './ui';

export interface PaymentTableProps
  extends Pick<DataTableProps<Payment>, 'query' | 'pagination' | 'sort' | 'onSortChange'> {
  empty?: string;
}

/** Recorded payments (history page and document details). */
export function PaymentTable({ empty, ...list }: PaymentTableProps) {
  const { t, i18n } = useTranslation();
  const columns: Column<Payment>[] = [
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      isRowHeader: true,
      cell: (p) => formatDate(p.date, i18n.language),
    },
    {
      id: 'direction',
      sortable: true,
      header: t('finance.payments.direction'),
      cell: (p) => (
        <StatusBadge tone={p.incoming ? 'success' : 'gray'}>
          {t(p.incoming ? 'finance.payments.in' : 'finance.payments.out')}
        </StatusBadge>
      ),
    },
    {
      id: 'method',
      sortable: true,
      header: t('finance.payments.method'),
      hideBelow: 'md',
      cell: (p) => t(`finance.payments.methods.${p.method}`),
    },
    {
      id: 'reference',
      sortable: true,
      header: t('finance.payments.reference'),
      hideBelow: 'lg',
      cell: (p) => p.reference || '—',
    },
    {
      id: 'amount',
      sortable: true,
      header: t('finance.payments.amountShort'),
      className: 'text-right whitespace-nowrap',
      cell: (p) => <Money cents={p.amount_cents} />,
    },
    {
      id: 'fees',
      sortable: true,
      header: t('finance.payments.fees'),
      className: 'text-right whitespace-nowrap',
      hideBelow: 'lg',
      cell: (p) => (p.fees_cents ? <Money cents={p.fees_cents} /> : '—'),
    },
    {
      id: 'allocations',
      header: t('finance.payments.allocations'),
      hideBelow: 'md',
      cell: (p) => (
        <span className="flex flex-wrap gap-1">
          {p.allocations.map((a) => (
            <StatusBadge key={`${a.kind}-${a.id}`} dot={false}>
              {t(`finance.payments.kinds.${a.kind}`)} <Money cents={a.amount_cents} />
            </StatusBadge>
          ))}
        </span>
      ),
    },
  ];
  return (
    <DataTable
      label={t('finance.sections.payments')}
      columns={columns}
      {...list}
      getRowId={(p) => p.id}
      empty={<EmptyState compact title={empty ?? t('finance.payments.empty')} />}
    />
  );
}
