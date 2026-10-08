import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listPurchases } from '../../api/financeOps';
import { PURCHASE_STATUSES, type Purchase, type PurchaseStatus } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money, SiteSelect, StatusBadge } from './common';
import styles from './Finance.module.css';
import { financeKeys, PAGE_SIZE } from './queries';
import { SearchInput } from './SearchInput';

type Scope = 'mine' | 'queue' | 'all';

/** Purchases: my requests, approval queue (approvers) and every visible purchase. */
export function PurchasesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const scopes: Scope[] = [
    'mine',
    ...(can(Permissions.purchaseApprove) ? (['queue'] as const) : []),
    ...(can(Permissions.purchaseRead) || can(Permissions.purchaseApprove)
      ? (['all'] as const)
      : []),
  ];
  const [scope, setScope] = useState<Scope>(can(Permissions.purchaseApprove) ? 'queue' : 'mine');
  const [status, setStatus] = useState<PurchaseStatus | ''>('');
  const [site, setSite] = useState('');
  const [q, setQ] = useState<string | undefined>();
  const filters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'queue' ? 'requested' : status || undefined,
    site: site || undefined,
    q,
  };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list('purchases'), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listPurchases({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="purchases-title">
      <div className="page-header">
        <h2 id="purchases-title">{t('finance.sections.purchases')}</h2>
        {can(Permissions.purchaseRequest) && (
          <Link to="/app/finance/purchases/new" className="button button-primary">
            {t('finance.purchases.new')}
          </Link>
        )}
      </div>
      <fieldset className="tabs scope-toggle">
        <legend className="visually-hidden">{t('finance.purchases.scope')}</legend>
        {scopes.map((s) => (
          <button
            key={s}
            type="button"
            className="tab-link button-reset"
            aria-pressed={scope === s}
            onClick={() => setScope(s)}
          >
            {t(`finance.purchases.scopes.${s}`)}
          </button>
        ))}
      </fieldset>
      <div className="toolbar">
        <SearchInput onSearch={setQ} />
        {scope !== 'queue' && (
          <div className="field">
            <label htmlFor={`${id}-status`}>{t('finance.fields.status')}</label>
            <select
              id={`${id}-status`}
              className="input"
              value={status}
              onChange={(e) => setStatus(e.target.value as PurchaseStatus)}
            >
              <option value="">{t('finance.all')}</option>
              {PURCHASE_STATUSES.map((s) => (
                <option key={s} value={s}>
                  {t(`finance.statuses.purchase.${s}`)}
                </option>
              ))}
            </select>
          </div>
        )}
        <SiteSelect value={site} onChange={setSite} emptyLabel={t('finance.all')} />
      </div>
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <PurchaseTable purchases={page.items} />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

/** Table of purchases (also used by the project treasury tab). */
export function PurchaseTable({ purchases }: { purchases: readonly Purchase[] }) {
  const { t, i18n } = useTranslation();
  if (purchases.length === 0) return <p className="muted">{t('finance.purchases.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.fields.title')}</th>
            <th scope="col">{t('finance.fields.date')}</th>
            <th scope="col">{t('finance.fields.status')}</th>
            <th scope="col">{t('finance.fields.total')}</th>
          </tr>
        </thead>
        <tbody>
          {purchases.map((p) => (
            <tr key={p.id}>
              <td>
                <Link to="/app/finance/purchases/$purchaseId" params={{ purchaseId: p.id }}>
                  {p.title}
                </Link>
              </td>
              <td>{formatDate(p.created_at, i18n.language)}</td>
              <td>
                <StatusBadge kind="purchase" status={p.status} />
              </td>
              <td className={styles.amount}>
                <Money cents={p.totals?.gross_cents} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
