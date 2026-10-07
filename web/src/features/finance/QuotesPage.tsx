import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listQuotes } from '../../api/finance';
import { type DocumentFilters, QUOTE_STATUSES, type Quote } from '../../api/financeTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money, StatusBadge } from './common';
import { DocFilters } from './DocFilters';
import styles from './Finance.module.css';
import { financeKeys, PAGE_SIZE } from './queries';

/** Quotes visible to the caller, filtered by status, site, customer and project. */
export function QuotesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [filters, setFilters] = useState<DocumentFilters>({});
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list('quotes'), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listQuotes({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="quotes-title">
      <div className="page-header">
        <h2 id="quotes-title">{t('finance.sections.quotes')}</h2>
        {can(Permissions.quoteCreate) && (
          <Link to="/app/finances/devis/nouveau" className="button button-primary">
            {t('finance.quotes.new')}
          </Link>
        )}
      </div>
      <DocFilters kind="quote" statuses={QUOTE_STATUSES} value={filters} onChange={setFilters} />
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <QuoteTable quotes={page.items} />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

/** Table of quotes (also used by the project treasury tab). */
export function QuoteTable({ quotes }: { quotes: readonly Quote[] }) {
  const { t, i18n } = useTranslation();
  if (quotes.length === 0) return <p className="muted">{t('finance.quotes.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.fields.number')}</th>
            <th scope="col">{t('finance.fields.subject')}</th>
            <th scope="col">{t('finance.quotes.validUntil')}</th>
            <th scope="col">{t('finance.fields.status')}</th>
            <th scope="col">{t('finance.fields.total')}</th>
          </tr>
        </thead>
        <tbody>
          {quotes.map((q) => (
            <tr key={q.id}>
              <td>
                <Link to="/app/finances/devis/$quoteId" params={{ quoteId: q.id }}>
                  {q.number || t('finance.quotes.draftNumber')}
                </Link>
              </td>
              <td>{q.subject || '—'}</td>
              <td>{formatDate(q.valid_until, i18n.language)}</td>
              <td>
                <StatusBadge kind="quote" status={q.status} />
              </td>
              <td className={styles.amount}>
                <Money cents={q.totals?.gross_cents} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
