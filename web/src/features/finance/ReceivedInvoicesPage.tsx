import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import {
  listReceivedInvoices,
  RECEIVED_STATUSES,
  type ReceivedInvoice,
} from '../../api/eInvoicing';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { PageHeader } from '../../components/PageHeader';
import { formatDate } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilter, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { StatusFilter } from './DocFilters';
import { useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { ReceivedInvoicePanel } from './ReceivedInvoicePanel';
import { FinanceStatus } from './ui';

/** Supplier invoices received through the approved e-invoicing platform. */
export function ReceivedInvoicesPage() {
  const { t, i18n } = useTranslation();
  const [status, setStatus] = useUrlFilter('status');
  const sort = useUrlSort('-date');
  const search = useUrlSearch();
  const panel = useFinancePanel('received');
  const list = usePagedList(
    financeKeys.list('received-invoices'),
    { status, q: search.q, sort: sort.order },
    listReceivedInvoices,
  );
  const title = t('finance.sections.received');
  const reset = () => {
    setStatus('');
    search.setText('');
  };
  return (
    <section aria-labelledby="received-title" data-ui>
      <PageHeader titleId="received-title" title={title} />
      <FilterBar
        search={{
          value: search.text,
          onChange: search.setText,
          label: t('finance.search'),
          placeholder: t('finance.received.searchPlaceholder'),
          count: list.query.data?.items.length,
        }}
        onReset={status || search.text ? reset : undefined}
      >
        <StatusFilter
          kind="received"
          statuses={RECEIVED_STATUSES}
          value={status}
          onChange={setStatus}
        />
      </FilterBar>
      <DataTable
        {...list}
        {...sort.table}
        label={title}
        columns={columns(t, i18n.language)}
        getRowId={(r) => r.id}
        empty={<EmptyState compact title={t('finance.received.empty')} />}
        onRowAction={(r) => panel.open({ id: r.id })}
      />
      <ReceivedInvoicePanel />
    </section>
  );
}

function columns(t: TFunction, lang: string): Column<ReceivedInvoice>[] {
  return [
    {
      id: 'number',
      sortable: true,
      header: t('finance.fields.number'),
      isRowHeader: true,
      cell: (r) => r.invoice.number,
    },
    {
      id: 'seller',
      sortable: true,
      header: t('finance.fields.supplier'),
      cell: (r) => r.invoice.seller.name || '—',
    },
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      hideBelow: 'md',
      cell: (r) => formatDate(r.invoice.issue_date || r.received_at, lang),
    },
    {
      id: 'status',
      sortable: true,
      header: t('finance.fields.status'),
      cell: (r) => <FinanceStatus kind="received" status={r.status} />,
    },
    {
      id: 'total',
      sortable: true,
      header: t('finance.fields.total'),
      className: 'text-right',
      hideBelow: 'sm',
      cell: (r) => (r.unreadable ? '—' : formatMoney(signed(r), lang, r.invoice.currency)),
    },
  ];
}

/** Total of an invoice, negative for a credit note. */
const signed = (r: ReceivedInvoice) =>
  r.credit_note ? -r.invoice.gross_cents : r.invoice.gross_cents;
