import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listExpenses } from '../../api/financeOps';
import { EXPENSE_STATUSES, type Expense, type ExpenseStatus } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { formatDate } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { Money, SiteSelect, StatusBadge } from './common';
import styles from './Finance.module.css';
import { financeKeys, PAGE_SIZE } from './queries';

type Scope = 'mine' | 'queue' | 'all';

/** Expense claims: mine, approval queue and every claim the caller may approve. */
export function ExpensesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const id = useId();
  const approver = can(Permissions.expenseApprove);
  const scopes: Scope[] = approver ? ['mine', 'queue', 'all'] : ['mine'];
  const [scope, setScope] = useState<Scope>('mine');
  const [status, setStatus] = useState<ExpenseStatus | ''>('');
  const [site, setSite] = useState('');
  const filters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'queue' ? 'soumise' : status || undefined,
    site: site || undefined,
  };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...financeKeys.list('expenses'), filters, pager.cursor],
    queryFn: ({ signal }) =>
      listExpenses({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="expenses-title">
      <div className="page-header">
        <h2 id="expenses-title">{t('finance.sections.expenses')}</h2>
        {can(Permissions.expenseSubmit) && (
          <Link to="/app/finances/notes-de-frais/nouvelle" className="button button-primary">
            {t('finance.expenses.new')}
          </Link>
        )}
      </div>
      {scopes.length > 1 && (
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
              {t(`finance.expenses.scopes.${s}`)}
            </button>
          ))}
        </fieldset>
      )}
      <div className="toolbar">
        {scope !== 'queue' && (
          <div className="field">
            <label htmlFor={`${id}-status`}>{t('finance.fields.status')}</label>
            <select
              id={`${id}-status`}
              className="input"
              value={status}
              onChange={(e) => setStatus(e.target.value as ExpenseStatus)}
            >
              <option value="">{t('finance.all')}</option>
              {EXPENSE_STATUSES.map((s) => (
                <option key={s} value={s}>
                  {t(`finance.statuses.expense.${s}`)}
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
            <ExpenseTable expenses={page.items} />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function ExpenseTable({ expenses }: { expenses: readonly Expense[] }) {
  const { t, i18n } = useTranslation();
  const { me } = useSession();
  if (expenses.length === 0) return <p className="muted">{t('finance.expenses.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.fields.title')}</th>
            <th scope="col">{t('finance.fields.date')}</th>
            <th scope="col">{t('finance.expenses.category')}</th>
            <th scope="col">{t('finance.fields.status')}</th>
            <th scope="col">{t('finance.fields.amount')}</th>
          </tr>
        </thead>
        <tbody>
          {expenses.map((e) => (
            <tr key={e.id}>
              <td>
                <Link to="/app/finances/notes-de-frais/$expenseId" params={{ expenseId: e.id }}>
                  {e.title}
                </Link>
                {e.requester_id === me.id && (
                  <span className="muted hint"> {t('finance.expenses.yours')}</span>
                )}
              </td>
              <td>{formatDate(e.date, i18n.language)}</td>
              <td>{t(`finance.expenses.categories.${e.category}`)}</td>
              <td>
                <StatusBadge kind="expense" status={e.status} />
              </td>
              <td className={styles.amount}>
                <Money cents={e.amount_cents} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
