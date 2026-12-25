import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import {
  AlertTriangle,
  CheckDone01,
  CurrencyEuro,
  Receipt,
  ShoppingCart01,
} from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { type FinanceSummary, getFinanceSummary } from '../../api/financeOps';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { PageHeader } from '../../components/PageHeader';
import { StatCard } from '../../components/StatCard';
import { Permissions } from '../../lib/permissions';
import { useUrlFilter } from '../../lib/useUrlFilters';
import { SiteField } from '../common/SiteField';
import { paymentAccess } from './access';
import { BudgetBar } from './BudgetBar';
import { ChartsSection, chartsQuery } from './charts/ChartsSection';
import { financeKeys } from './queries';
import { Money } from './ui';

const LINK = 'font-semibold text-brand-secondary text-sm hover:underline';

/** Loaded, without any section in it. */
const isEmpty = (data: object | undefined) =>
  data !== undefined && Object.values(data).every((section) => section === undefined);

/** Finance hub: key figures in one call (unpaid invoices, approvals, budget consumption). */
export function DashboardPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [site, setSite] = useUrlFilter('site');
  const figures =
    paymentAccess(can).read ||
    [
      Permissions.invoiceRead,
      Permissions.purchaseApprove,
      Permissions.expenseApprove,
      Permissions.budgetManage,
      Permissions.purchaseRead,
    ].some((p) => can(p));
  const query = useQuery({
    queryKey: [...financeKeys.all, 'summary', site],
    queryFn: ({ signal }) => getFinanceSummary({ site }, signal),
    enabled: figures,
  });
  const charts = useQuery({ ...chartsQuery(site), enabled: figures });
  // The server leaves out what the caller may not see, which can be everything (rights on projects).
  const nothing = isEmpty(query.data) && isEmpty(charts.data);
  return (
    <section aria-labelledby="finance-dashboard-title" data-ui>
      <PageHeader titleId="finance-dashboard-title" title={t('finance.dashboard.title')} />
      {!figures ? (
        <EmptyState title={t('finance.dashboard.pickSection')} />
      ) : (
        <>
          <FilterBar>
            <SiteField value={site} onChange={setSite} allowAll={t('ui.filters.allSites')} />
          </FilterBar>
          {nothing && <EmptyState title={t('finance.dashboard.nothing')} />}
          <QueryState query={query} lines={4}>
            {(s) => <Figures summary={s} />}
          </QueryState>
          <div className="mt-6">
            <ChartsSection site={site} />
          </div>
        </>
      )}
    </section>
  );
}

function Figures({ summary: s }: { summary: FinanceSummary }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col gap-6">
      <div className="grid gap-4 @md:grid-cols-2 @4xl:grid-cols-4">
        {s.unpaid && (
          <>
            <StatCard
              label={t('finance.dashboard.unpaid')}
              value={<Money cents={s.unpaid.total_cents} />}
              detail={
                <Link to="/app/finance/invoices" className={LINK}>
                  {t('finance.dashboard.unpaidCount', { count: s.unpaid.count })}
                </Link>
              }
              icon={CurrencyEuro}
              tone="brand"
            />
            <StatCard
              label={t('finance.dashboard.overdue')}
              value={s.unpaid.overdue_count}
              detail={t('finance.dashboard.overdueCount', { count: s.unpaid.overdue_count })}
              icon={AlertTriangle}
              tone={s.unpaid.overdue_count > 0 ? 'error' : 'gray'}
            />
          </>
        )}
        {s.approvals?.purchases !== undefined && (
          <StatCard
            label={t('finance.dashboard.purchaseApprovals')}
            value={s.approvals.purchases}
            detail={
              <Link to="/app/finance/purchases" className={LINK}>
                {t('finance.sections.purchases')}
              </Link>
            }
            icon={ShoppingCart01}
            tone={s.approvals.purchases > 0 ? 'warning' : 'gray'}
          />
        )}
        {s.approvals?.expenses !== undefined && (
          <StatCard
            label={t('finance.dashboard.expenseApprovals')}
            value={s.approvals.expenses}
            detail={
              <Link to="/app/finance/expenses" className={LINK}>
                {t('finance.sections.expenses')}
              </Link>
            }
            icon={Receipt}
            tone={s.approvals.expenses > 0 ? 'warning' : 'gray'}
          />
        )}
      </div>
      {s.budgets && (
        <Card
          title={t('finance.dashboard.budgets', { year: s.budgets.fiscal_year })}
          action={
            <Link to="/app/finance/budgets" className={LINK}>
              {t('finance.dashboard.seeBudgets')}
            </Link>
          }
        >
          {s.budgets.items.length === 0 ? (
            <EmptyState compact icon={CheckDone01} title={t('finance.budgets.empty')} />
          ) : (
            <ul className="grid gap-5 @2xl:grid-cols-2">
              {s.budgets.items.map((b) => (
                <li key={b.id} className="flex min-w-0 flex-col gap-2">
                  <strong className="text-primary truncate text-sm">{b.name}</strong>
                  <BudgetBar budget={b} compact />
                </li>
              ))}
            </ul>
          )}
        </Card>
      )}
    </div>
  );
}
