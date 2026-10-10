import type { UseQueryResult } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { Payment } from '../../api/financeOpsTypes';
import type { Page } from '../../api/types';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import type { PaginationProps } from '../../components/Pagination';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { Money } from './ui';

export interface PaymentTableProps {
  query: UseQueryResult<Page<Payment>>;
  pagination: PaginationProps;
  empty?: string;
}

/** Recorded payments (history page and document slide-outs). */
export function PaymentTable({ query, pagination, empty }: PaymentTableProps) {
  const { t, i18n } = useTranslation();
  const columns: Column<Payment>[] = [
    {
      id: 'date',
      header: t('finance.fields.date'),
      isRowHeader: true,
      cell: (p) => formatDate(p.date, i18n.language),
    },
    {
      id: 'direction',
      header: t('finance.payments.direction'),
      cell: (p) => (
        <StatusBadge tone={p.incoming ? 'success' : 'gray'}>
          {t(p.incoming ? 'finance.payments.in' : 'finance.payments.out')}
        </StatusBadge>
      ),
    },
    {
      id: 'method',
      header: t('finance.payments.method'),
      hideBelow: 'md',
      cell: (p) => t(`finance.payments.methods.${p.method}`),
    },
    {
      id: 'reference',
      header: t('finance.payments.reference'),
      hideBelow: 'lg',
      cell: (p) => p.reference || '—',
    },
    {
      id: 'amount',
      header: t('finance.payments.amountShort'),
      className: 'text-right whitespace-nowrap',
      cell: (p) => <Money cents={p.amount_cents} />,
    },
    {
      id: 'fees',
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
      rows={query.data?.items}
      getRowId={(p) => p.id}
      isLoading={query.isPending}
      error={query.error}
      onRetry={() => query.refetch()}
      empty={<EmptyState compact title={empty ?? t('finance.payments.empty')} />}
      pagination={pagination}
    />
  );
}
