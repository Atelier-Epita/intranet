import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { type DocumentFilters, INVOICE_STATUSES, type Invoice } from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money, StatusBadge } from './common';
import { DocFilters } from './DocFilters';
import styles from './Finance.module.css';
import { amountDue, financeKeys, isOverdue, PAGE_SIZE } from './queries';

/** Invoices and credit notes with status, site, customer, project, kind and overdue filters. */
export function InvoicesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const [filters, setFilters] = useState<DocumentFilters>({});
  const [overdue, setOverdue] = useState(false);
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list('invoices'), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listInvoices({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="invoices-title">
      <div className="page-header">
        <h2 id="invoices-title">{t('finance.sections.invoices')}</h2>
        {can(Permissions.invoiceCreate) && (
          <Link to="/app/finances/factures/nouvelle" className="button button-primary">
            {t('finance.invoices.new')}
          </Link>
        )}
      </div>
      <DocFilters
        kind="invoice"
        statuses={INVOICE_STATUSES}
        value={filters}
        onChange={setFilters}
      />
      <div className="toolbar">
        <div className="field">
          <label htmlFor={`${id}-kind`}>{t('finance.invoices.kind')}</label>
          <select
            id={`${id}-kind`}
            className="input"
            value={filters.kind ?? ''}
            onChange={(e) =>
              setFilters({ ...filters, kind: (e.target.value || undefined) as Invoice['kind'] })
            }
          >
            <option value="">{t('finance.all')}</option>
            <option value="facture">{t('finance.invoices.kinds.facture')}</option>
            <option value="avoir">{t('finance.invoices.kinds.avoir')}</option>
          </select>
        </div>
        <label className="choice">
          <input type="checkbox" checked={overdue} onChange={(e) => setOverdue(e.target.checked)} />
          {t('finance.invoices.overdue')}
        </label>
      </div>
      {overdue && <p className="muted hint">{t('finance.invoices.overdueNote')}</p>}
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <InvoiceTable
              invoices={overdue ? page.items.filter((i) => isOverdue(i)) : page.items}
            />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

/** Table of invoices (also used by the project treasury tab). */
export function InvoiceTable({ invoices }: { invoices: readonly Invoice[] }) {
  const { t, i18n } = useTranslation();
  if (invoices.length === 0) return <p className="muted">{t('finance.invoices.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.fields.number')}</th>
            <th scope="col">{t('finance.fields.subject')}</th>
            <th scope="col">{t('finance.invoices.dueDate')}</th>
            <th scope="col">{t('finance.fields.status')}</th>
            <th scope="col">{t('finance.fields.total')}</th>
            <th scope="col">{t('finance.invoices.due')}</th>
          </tr>
        </thead>
        <tbody>
          {invoices.map((inv) => (
            <tr key={inv.id}>
              <td>
                <Link to="/app/finances/factures/$invoiceId" params={{ invoiceId: inv.id }}>
                  {inv.number || t('finance.invoices.draftNumber')}
                </Link>
                {inv.kind === 'avoir' && (
                  <span className="badge"> {t('finance.invoices.kinds.avoir')}</span>
                )}
              </td>
              <td>{inv.subject || '—'}</td>
              <td>
                {inv.due_date ? formatDate(inv.due_date, i18n.language) : '—'}
                {isOverdue(inv) && (
                  <span className="badge badge-danger"> {t('finance.invoices.overdueBadge')}</span>
                )}
              </td>
              <td>
                <StatusBadge kind="invoice" status={inv.status} />
              </td>
              <td className={styles.amount}>
                <Money cents={inv.totals?.gross_cents} />
              </td>
              <td className={styles.amount}>
                {inv.status === 'brouillon' ? '—' : <Money cents={amountDue(inv)} />}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
