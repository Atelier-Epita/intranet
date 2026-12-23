import { queryOptions, useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { type FinanceCharts, getFinanceCharts } from '../../../api/financeOps';
import { QueryState } from '../../../app/QueryState';
import { Card } from '../../../components/Card';
import { EmptyState } from '../../../components/EmptyState';
import { financeKeys } from '../queries';
import { CashflowChart } from './CashflowChart';
import { HorizontalBars } from './HorizontalBars';
import { NetChart } from './NetChart';

const LATE = 'var(--color-orange-500)';
const AGING_COLOR = {
  not_due: 'var(--color-blue-600)',
  late_30: LATE,
  late_60: LATE,
  late_60_plus: LATE,
} as const;

/** Chart series of the dashboard for a site (every site when empty). */
export const chartsQuery = (site: string) =>
  queryOptions({
    queryKey: [...financeKeys.all, 'charts', site],
    queryFn: ({ signal }) => getFinanceCharts({ site }, signal),
  });

/** Dashboard charts: cashflow, cumulative net, receivables aging, spending by category. */
export function ChartsSection({ site }: { site: string }) {
  const query = useQuery(chartsQuery(site));
  return (
    <QueryState query={query} lines={6}>
      {(c) => <Charts charts={c} />}
    </QueryState>
  );
}

function Charts({ charts: c }: { charts: FinanceCharts }) {
  const { t } = useTranslation();
  const hasFlow = c.cashflow?.some((m) => m.in_cents > 0 || m.out_cents > 0);
  const aging = c.aging?.filter((b) => b.total_cents > 0) ?? [];
  return (
    <div className="grid @2xl:grid-cols-2 gap-6">
      {c.cashflow && (
        <Card
          className="@2xl:col-span-2"
          title={t('finance.dashboard.charts.cashflow')}
          description={t('finance.dashboard.charts.cashflowHelp')}
        >
          {hasFlow ? (
            <CashflowChart points={c.cashflow} />
          ) : (
            <EmptyState compact title={t('finance.dashboard.charts.empty')} />
          )}
        </Card>
      )}
      {c.cashflow && hasFlow && (
        <Card
          title={t('finance.dashboard.charts.net')}
          description={t('finance.dashboard.charts.netHelp')}
        >
          <NetChart points={c.cashflow} />
        </Card>
      )}
      {c.aging && (
        <Card
          title={t('finance.dashboard.charts.aging')}
          description={t('finance.dashboard.charts.agingHelp')}
        >
          {aging.length === 0 ? (
            <EmptyState compact title={t('finance.dashboard.charts.agingEmpty')} />
          ) : (
            <HorizontalBars
              rows={c.aging.map((b) => ({
                key: b.key,
                label: t(`finance.dashboard.charts.agingBuckets.${b.key}`),
                detail: t('finance.dashboard.unpaidCount', { count: b.count }),
                cents: b.total_cents,
                color: AGING_COLOR[b.key],
              }))}
            />
          )}
        </Card>
      )}
      {c.spending && (
        <Card
          title={t('finance.dashboard.charts.spending')}
          description={t('finance.dashboard.charts.spendingHelp')}
        >
          {c.spending.length === 0 ? (
            <EmptyState compact title={t('finance.dashboard.charts.empty')} />
          ) : (
            <HorizontalBars
              rows={c.spending.map((s) => ({
                key: s.category,
                label: t(
                  `finance.expenses.categories.${s.category}` as 'finance.expenses.categories.travel',
                  { defaultValue: s.category },
                ),
                cents: s.total_cents,
              }))}
            />
          )}
        </Card>
      )}
    </div>
  );
}
