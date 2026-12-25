import { useQuery } from '@tanstack/react-query';
import { CurrencyEuro } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getFinanceSummary } from '../../api/financeOps';
import { formatMoney } from '../../lib/money';
import { financeKeys } from '../finance/queries';
import { Widget } from './Widget';

/** Finance key figures (GET /v1/finance/summary); sections the user may not see are absent. */
export function FinanceWidget() {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: [...financeKeys.all, 'summary', 'dashboard'],
    queryFn: ({ signal }) => getFinanceSummary({}, signal),
  });
  return (
    <Widget
      title={t('dashboard.finance.title')}
      icon={CurrencyEuro}
      more={{ to: '/app/finance' }}
      query={query}
      empty={t('dashboard.finance.empty')}
      isEmpty={(s) => !s.unpaid && !s.approvals}
    >
      {(s) => (
        <dl className="grid gap-4 @md:grid-cols-2">
          {s.unpaid && (
            <div>
              <dt className="text-tertiary text-sm">{t('dashboard.finance.unpaid')}</dt>
              <dd className="text-display-xs text-primary mt-1 font-semibold tabular-nums">
                {formatMoney(s.unpaid.total_cents, i18n.language)}
              </dd>
              <dd className="text-tertiary text-sm">
                {t('dashboard.finance.unpaidDetail', {
                  count: s.unpaid.count,
                  overdue: s.unpaid.overdue_count,
                })}
              </dd>
            </div>
          )}
          {s.approvals && (
            <div>
              <dt className="text-tertiary text-sm">{t('dashboard.finance.approvals')}</dt>
              <dd className="text-display-xs text-primary mt-1 font-semibold tabular-nums">
                {(s.approvals.purchases ?? 0) + (s.approvals.expenses ?? 0)}
              </dd>
            </div>
          )}
        </dl>
      )}
    </Widget>
  );
}
