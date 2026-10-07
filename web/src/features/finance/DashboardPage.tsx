import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { type FinanceSummary, getFinanceSummary } from '../../api/financeOps';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { BudgetBar } from './BudgetBar';
import { Money, SiteSelect } from './common';
import styles from './Finance.module.css';
import { financeKeys } from './queries';

/** Key figures in one call: unpaid invoices, pending approvals, budget consumption. */
export function DashboardPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [site, setSite] = useState('');
  const figures = [
    Permissions.invoiceRead,
    Permissions.purchaseApprove,
    Permissions.expenseApprove,
    Permissions.budgetManage,
    Permissions.purchaseRead,
  ].some((p) => can(p));
  const query = useQuery({
    queryKey: [...financeKeys.all, 'summary', site],
    queryFn: ({ signal }) => getFinanceSummary({ site: site || undefined }, signal),
    enabled: figures,
  });
  return (
    <section aria-labelledby="finance-dashboard-title">
      <h2 id="finance-dashboard-title" className="visually-hidden">
        {t('finance.sections.dashboard')}
      </h2>
      {!figures && <p className="muted">{t('finance.dashboard.pickSection')}</p>}
      {figures && (
        <>
          <div className="toolbar">
            <SiteSelect value={site} onChange={setSite} emptyLabel={t('finance.all')} />
          </div>
          <QueryState query={query} lines={4}>
            {(s) => <Figures summary={s} />}
          </QueryState>
        </>
      )}
    </section>
  );
}

function Figures({ summary: s }: { summary: FinanceSummary }) {
  const { t } = useTranslation();
  return (
    <>
      <div className={styles.figures}>
        {s.unpaid && (
          <article className={styles.figure} aria-labelledby="fig-unpaid">
            <h3 id="fig-unpaid">{t('finance.dashboard.unpaid')}</h3>
            <p className={styles.big}>
              <Money cents={s.unpaid.total_cents} />
            </p>
            <p>
              {t('finance.dashboard.unpaidCount', { count: s.unpaid.count })} ·{' '}
              {t('finance.dashboard.overdueCount', { count: s.unpaid.overdue_count })}
            </p>
            <Link to="/app/finances/factures">{t('finance.dashboard.seeInvoices')}</Link>
          </article>
        )}
        {s.approvals && (
          <article className={styles.figure} aria-labelledby="fig-approvals">
            <h3 id="fig-approvals">{t('finance.dashboard.approvals')}</h3>
            <ul className="list-plain">
              {s.approvals.purchases !== undefined && (
                <li>
                  <Link to="/app/finances/achats">{t('finance.sections.purchases')}</Link>
                  <strong>{s.approvals.purchases}</strong>
                </li>
              )}
              {s.approvals.expenses !== undefined && (
                <li>
                  <Link to="/app/finances/notes-de-frais">{t('finance.sections.expenses')}</Link>
                  <strong>{s.approvals.expenses}</strong>
                </li>
              )}
            </ul>
          </article>
        )}
      </div>
      {s.budgets && (
        <section aria-labelledby="fig-budgets" className="section">
          <h3 id="fig-budgets">
            {t('finance.dashboard.budgets', { year: s.budgets.fiscal_year })}
          </h3>
          {s.budgets.items.length === 0 ? (
            <p className="muted">{t('finance.budgets.empty')}</p>
          ) : (
            <ul className="list-plain">
              {s.budgets.items.map((b) => (
                <li key={b.id} className={styles.stack}>
                  <strong>{b.name}</strong>
                  <BudgetBar budget={b} />
                </li>
              ))}
            </ul>
          )}
          <Link to="/app/finances/budgets">{t('finance.dashboard.seeBudgets')}</Link>
        </section>
      )}
    </>
  );
}
