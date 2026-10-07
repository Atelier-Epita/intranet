import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { listInvoices } from '../../api/finance';
import { listBudgets, listExpenses, listPurchases } from '../../api/financeOps';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { BudgetBar } from './BudgetBar';
import { Money } from './common';
import styles from './Finance.module.css';
import { amountDue, currentYear, financeKeys, isOverdue } from './queries';

const LIMIT = 100;

/** Key figures: unpaid invoices, pending approvals, budget consumption. */
export function DashboardPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const figures = [
    Permissions.invoiceRead,
    Permissions.purchaseApprove,
    Permissions.expenseApprove,
    Permissions.budgetManage,
    Permissions.purchaseRead,
  ].some((p) => can(p));
  return (
    <section aria-labelledby="finance-dashboard-title">
      <h2 id="finance-dashboard-title" className="visually-hidden">
        {t('finance.sections.dashboard')}
      </h2>
      {!figures && <p className="muted">{t('finance.dashboard.pickSection')}</p>}
      <div className={styles.figures}>
        {can(Permissions.invoiceRead) && <UnpaidFigure />}
        {(can(Permissions.purchaseApprove) || can(Permissions.expenseApprove)) && (
          <ApprovalsFigure />
        )}
      </div>
      {(can(Permissions.budgetManage) || can(Permissions.purchaseRead)) && <BudgetsFigure />}
    </section>
  );
}

function UnpaidFigure() {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: [...financeKeys.list('invoices'), 'unpaid'],
    queryFn: async ({ signal }) => {
      const [issued, partial] = await Promise.all([
        listInvoices({ status: 'emise', kind: 'facture', limit: LIMIT }, signal),
        listInvoices({ status: 'partiellement_payee', kind: 'facture', limit: LIMIT }, signal),
      ]);
      const items = [...issued.items, ...partial.items];
      return {
        count: items.length,
        more: Boolean(issued.next_cursor || partial.next_cursor),
        due: items.reduce((s, i) => s + amountDue(i), 0),
        overdue: items.filter((i) => isOverdue(i)).length,
      };
    },
  });
  return (
    <article className={styles.figure} aria-labelledby="fig-unpaid">
      <h3 id="fig-unpaid">{t('finance.dashboard.unpaid')}</h3>
      <QueryState query={query} lines={2}>
        {(d) => (
          <>
            <p className={styles.big}>
              <Money cents={d.due} />
            </p>
            <p>
              {t('finance.dashboard.unpaidCount', { count: d.count })}
              {d.more ? '+' : ''} · {t('finance.dashboard.overdueCount', { count: d.overdue })}
            </p>
            <Link to="/app/finances/factures">{t('finance.dashboard.seeInvoices')}</Link>
          </>
        )}
      </QueryState>
    </article>
  );
}

function ApprovalsFigure() {
  const { t } = useTranslation();
  const { can, me } = useSession();
  const purchases = useQuery({
    queryKey: [...financeKeys.list('purchases'), 'pending'],
    queryFn: ({ signal }) => listPurchases({ status: 'demande', limit: LIMIT }, signal),
    enabled: can(Permissions.purchaseApprove),
  });
  const expenses = useQuery({
    queryKey: [...financeKeys.list('expenses'), 'pending'],
    queryFn: ({ signal }) => listExpenses({ status: 'soumise', limit: LIMIT }, signal),
    enabled: can(Permissions.expenseApprove),
  });
  const ownExcluded = expenses.data?.items.filter((e) => e.requester_id !== me.id).length ?? 0;
  return (
    <article className={styles.figure} aria-labelledby="fig-approvals">
      <h3 id="fig-approvals">{t('finance.dashboard.approvals')}</h3>
      <ul className="list-plain">
        {can(Permissions.purchaseApprove) && (
          <li>
            <Link to="/app/finances/achats">{t('finance.sections.purchases')}</Link>
            <strong>{purchases.data ? purchases.data.items.length : '…'}</strong>
          </li>
        )}
        {can(Permissions.expenseApprove) && (
          <li>
            <Link to="/app/finances/notes-de-frais">{t('finance.sections.expenses')}</Link>
            <strong>{expenses.data ? ownExcluded : '…'}</strong>
          </li>
        )}
      </ul>
    </article>
  );
}

function BudgetsFigure() {
  const { t } = useTranslation();
  const year = currentYear();
  const query = useQuery({
    queryKey: [...financeKeys.list('budgets'), 'dashboard', year],
    queryFn: ({ signal }) => listBudgets({ year, limit: 10 }, signal),
  });
  return (
    <section aria-labelledby="fig-budgets" className="section">
      <h3 id="fig-budgets">{t('finance.dashboard.budgets', { year })}</h3>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('finance.budgets.empty')}</p>
          ) : (
            <ul className="list-plain">
              {page.items.map((b) => (
                <li key={b.id} className={styles.stack}>
                  <strong>{b.name}</strong>
                  <BudgetBar budget={b} />
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
      <Link to="/app/finances/budgets">{t('finance.dashboard.seeBudgets')}</Link>
    </section>
  );
}
