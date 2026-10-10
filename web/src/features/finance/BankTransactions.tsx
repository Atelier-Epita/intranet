import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  type BankAccount,
  type BankTransaction,
  listAccounts,
  listTransactions,
  type TransactionFilters,
} from '../../api/bank';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { DateRangeField } from '../../components/form/DateField';
import { SelectField } from '../../components/form/fields';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate, formatDateTime } from '../../lib/dates';
import { bankKeys } from './queries';
import { ALL, Money } from './ui';
import { usePagedList } from './usePagedList';

function useAccounts(site: string) {
  return useQuery({
    queryKey: [...bankKeys.list('accounts'), site],
    queryFn: ({ signal }) => listAccounts({ site: site || undefined, limit: 100 }, signal),
  });
}

/** Accounts of the readable sites (masked IBAN, balance snapshot). */
export function BankAccounts({ site }: { site: string }) {
  const { t, i18n } = useTranslation();
  const query = useAccounts(site);
  const columns: Column<BankAccount>[] = [
    {
      id: 'name',
      header: t('finance.bank.account'),
      isRowHeader: true,
      cell: (a) => (
        <span className="flex flex-wrap items-center gap-1.5">
          {a.name}
          {a.status === 'disconnected' && (
            <StatusBadge>{t('finance.bank.disconnected')}</StatusBadge>
          )}
        </span>
      ),
    },
    {
      id: 'iban',
      header: t('finance.bank.iban'),
      hideBelow: 'sm',
      cell: (a) => (
        <>
          <code aria-hidden="true">{a.iban_masked ?? '—'}</code>
          <span className="sr-only">
            {t('finance.bank.ibanMasked', { iban: a.iban_masked ?? '' })}
          </span>
        </>
      ),
    },
    {
      id: 'balance',
      header: t('finance.bank.balance'),
      className: 'text-right whitespace-nowrap',
      cell: (a) => (a.balance ? <Money cents={a.balance.amount_cents} /> : '—'),
    },
    {
      id: 'sync',
      header: t('finance.bank.lastSyncCol'),
      hideBelow: 'lg',
      cell: (a) => (a.last_sync_at ? formatDateTime(a.last_sync_at, i18n.language) : '—'),
    },
  ];
  return (
    <DataTable
      label={t('finance.bank.accounts')}
      columns={columns}
      rows={query.data?.items}
      getRowId={(a) => a.id}
      isLoading={query.isPending}
      error={query.error}
      onRetry={() => query.refetch()}
      empty={<EmptyState compact title={t('finance.bank.noAccount')} />}
    />
  );
}

/** Booked transactions, newest first, filtered by account, dates and direction. */
export function BankTransactions({ site }: { site: string }) {
  const { t, i18n } = useTranslation();
  const accounts = useAccounts(site);
  const [filters, setFilters] = useState<TransactionFilters>({});
  const set = (patch: TransactionFilters) => setFilters({ ...filters, ...patch });
  const { query, pagination } = usePagedList(
    bankKeys.list('transactions'),
    { ...filters, site: site || undefined },
    listTransactions,
  );
  const columns: Column<BankTransaction>[] = [
    {
      id: 'date',
      header: t('finance.fields.date'),
      isRowHeader: true,
      cell: (tx) => formatDate(tx.booking_date, i18n.language),
    },
    {
      id: 'counterparty',
      header: t('finance.bank.counterparty'),
      cell: (tx) => tx.counterparty || '—',
    },
    {
      id: 'remittance',
      header: t('finance.bank.remittance'),
      hideBelow: 'md',
      cell: (tx) => <span className="block max-w-72 truncate">{tx.remittance || '—'}</span>,
    },
    {
      id: 'amount',
      header: t('finance.fields.amount'),
      className: 'text-right whitespace-nowrap',
      cell: (tx) => (
        <span className={tx.amount_cents < 0 ? 'text-error-primary' : 'text-success-primary'}>
          <Money cents={tx.amount_cents} />
        </span>
      ),
    },
  ];
  const range = filters.from && filters.to ? { start: filters.from, end: filters.to } : null;
  return (
    <>
      <FilterBar onReset={Object.values(filters).some(Boolean) ? () => setFilters({}) : undefined}>
        <SelectField
          label={t('finance.bank.account')}
          value={filters.account ?? ALL}
          onChange={(a) => set({ account: a === ALL ? undefined : a })}
          options={[
            { id: ALL, label: t('finance.all') },
            ...(accounts.data?.items ?? []).map((a) => ({
              id: a.id,
              label: `${a.name} ${a.iban_masked ?? ''}`.trim(),
            })),
          ]}
        />
        <DateRangeField
          label={t('finance.bank.period')}
          value={range}
          onChange={(r) => set({ from: r?.start, to: r?.end })}
        />
        <SelectField
          label={t('finance.payments.direction')}
          value={filters.direction ?? ALL}
          onChange={(d) =>
            set({ direction: d === ALL ? undefined : (d as TransactionFilters['direction']) })
          }
          options={[
            { id: ALL, label: t('finance.all') },
            { id: 'credit', label: t('finance.bank.credit') },
            { id: 'debit', label: t('finance.bank.debit') },
          ]}
        />
      </FilterBar>
      <DataTable
        label={t('finance.bank.transactions')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(tx) => tx.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.payments.noTransactions')} />}
        pagination={pagination}
      />
    </>
  );
}
