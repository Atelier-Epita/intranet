import type { TFunction } from 'i18next';
import type { Expense, Purchase } from '../../api/financeOpsTypes';
import type { Invoice, Quote } from '../../api/financeTypes';
import type { Column } from '../../components/data-table/DataTable';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDate } from '../../lib/dates';
import { amountDue, isOverdue } from './queries';
import { FinanceStatus, InvoiceStatus, Money } from './ui';

const AMOUNT = 'text-right whitespace-nowrap';
const name = (text: string) => (
  <span className="block max-w-[max(9rem,30cqi)] truncate">{text}</span>
);

/** Columns of a quote table (list page and project treasury). */
export function quoteColumns(t: TFunction, lang: string): Column<Quote>[] {
  return [
    {
      id: 'number',
      sortable: true,
      header: t('finance.fields.number'),
      isRowHeader: true,
      cell: (q) => name(q.number || t('finance.quotes.draftNumber')),
    },
    {
      id: 'subject',
      sortable: true,
      header: t('finance.fields.subject'),
      hideBelow: 'md',
      cell: (q) => q.subject || '—',
    },
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      hideBelow: 'md',
      cell: (q) => formatDate(q.created_at, lang),
    },
    {
      id: 'valid',
      sortable: true,
      header: t('finance.quotes.validUntil'),
      hideBelow: 'lg',
      cell: (q) => formatDate(q.valid_until, lang),
    },
    {
      id: 'status',
      sortable: true,
      header: t('finance.fields.status'),
      cell: (q) => <FinanceStatus kind="quote" status={q.status} />,
    },
    {
      id: 'total',
      sortable: true,
      header: t('finance.fields.total'),
      className: AMOUNT,
      hideBelow: 'sm',
      cell: (q) => <Money cents={q.totals?.gross_cents} />,
    },
  ];
}

/** Columns of an invoice table (list page and project treasury). */
export function invoiceColumns(t: TFunction, lang: string): Column<Invoice>[] {
  return [
    {
      id: 'number',
      sortable: true,
      header: t('finance.fields.number'),
      isRowHeader: true,
      cell: (inv) => (
        <span className="flex flex-wrap items-center gap-1.5">
          {name(inv.number || t('finance.invoices.draftNumber'))}
          {inv.kind === 'credit_note' && (
            <StatusBadge dot={false}>{t('finance.invoices.kinds.credit_note')}</StatusBadge>
          )}
        </span>
      ),
    },
    {
      id: 'subject',
      sortable: true,
      header: t('finance.fields.subject'),
      hideBelow: 'lg',
      cell: (i) => i.subject || '—',
    },
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      hideBelow: 'sm',
      cell: (i) => (i.issue_date ? formatDate(i.issue_date, lang) : '—'),
    },
    {
      id: 'due_date',
      sortable: true,
      header: t('finance.invoices.dueDate'),
      hideBelow: 'md',
      cell: (inv) => (
        <span className="flex flex-wrap items-center gap-1.5">
          {inv.due_date ? formatDate(inv.due_date, lang) : '—'}
          {isOverdue(inv) && (
            <StatusBadge tone="error">{t('finance.invoices.overdueBadge')}</StatusBadge>
          )}
        </span>
      ),
    },
    {
      id: 'status',
      sortable: true,
      header: t('finance.fields.status'),
      cell: (inv) => <InvoiceStatus invoice={inv} />,
    },
    {
      id: 'total',
      sortable: true,
      header: t('finance.fields.total'),
      className: AMOUNT,
      hideBelow: 'sm',
      cell: (inv) => <Money cents={inv.totals?.gross_cents} />,
    },
    {
      id: 'due',
      header: t('finance.invoices.due'),
      className: AMOUNT,
      hideBelow: 'lg',
      cell: (inv) => (inv.status === 'draft' ? '—' : <Money cents={amountDue(inv)} />),
    },
  ];
}

/** Columns of a purchase table (list page and project treasury). */
export function purchaseColumns(t: TFunction, lang: string): Column<Purchase>[] {
  return [
    {
      id: 'title',
      sortable: true,
      header: t('finance.fields.title'),
      isRowHeader: true,
      cell: (p) => name(p.title),
    },
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      hideBelow: 'md',
      cell: (p) => formatDate(p.created_at, lang),
    },
    {
      id: 'status',
      sortable: true,
      header: t('finance.fields.status'),
      cell: (p) => <FinanceStatus kind="purchase" status={p.status} />,
    },
    {
      id: 'total',
      sortable: true,
      header: t('finance.fields.total'),
      className: AMOUNT,
      hideBelow: 'sm',
      cell: (p) => <Money cents={p.totals?.gross_cents} />,
    },
  ];
}

/** Columns of the expense claims table. */
export function expenseColumns(t: TFunction, lang: string, me: string): Column<Expense>[] {
  return [
    {
      id: 'title',
      sortable: true,
      header: t('finance.fields.title'),
      isRowHeader: true,
      cell: (e) => (
        <span className="flex flex-wrap items-center gap-1.5">
          {name(e.title)}
          {e.requester_id === me && (
            <span className="text-tertiary text-xs">{t('finance.expenses.yours')}</span>
          )}
        </span>
      ),
    },
    {
      id: 'date',
      sortable: true,
      header: t('finance.fields.date'),
      hideBelow: 'md',
      cell: (e) => formatDate(e.date, lang),
    },
    {
      id: 'category',
      sortable: true,
      header: t('finance.expenses.category'),
      hideBelow: 'lg',
      cell: (e) => t(`finance.expenses.categories.${e.category}`),
    },
    {
      id: 'status',
      sortable: true,
      header: t('finance.fields.status'),
      cell: (e) => <FinanceStatus kind="expense" status={e.status} />,
    },
    {
      id: 'amount',
      sortable: true,
      header: t('finance.fields.amount'),
      className: AMOUNT,
      hideBelow: 'sm',
      cell: (e) => <Money cents={e.amount_cents} />,
    },
  ];
}
