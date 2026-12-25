import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { Budget } from '../../api/financeOpsTypes';
import { formatMoney } from '../../lib/money';

/** Share (0–100+) of a budget consumed by its commitments and payments. */
export function consumedPercent(budget: Budget): number {
  const total = budget.amount_cents ?? 0;
  const used = budget.consumption?.committed_cents ?? 0;
  if (total <= 0) return used > 0 ? 100 : 0;
  return Math.round((used / total) * 100);
}

/** Consumption bar of a budget; the bar is decorative, the sentence carries the figures. */
export function BudgetBar({ budget, compact }: { budget: Budget; compact?: boolean }) {
  const { t, i18n } = useTranslation();
  const money = (c: number | undefined) => formatMoney(c ?? 0, i18n.language);
  const percent = consumedPercent(budget);
  const over = percent > 100;
  return (
    <div className="flex min-w-0 flex-col gap-1.5" data-ui>
      <div className="bg-quaternary h-2 w-full overflow-hidden rounded-full" aria-hidden="true">
        <span
          className={cx('block h-full rounded-full', over ? 'bg-error-solid' : 'bg-brand-solid')}
          style={{ width: `${Math.min(percent, 100)}%` }}
        />
      </div>
      <p className="text-tertiary text-sm">
        {t('finance.budgets.consumption', {
          used: money(budget.consumption?.committed_cents),
          total: money(budget.amount_cents),
          percent,
        })}{' '}
        {!compact &&
          t('finance.budgets.detail', {
            paid: money(budget.consumption?.paid_cents),
            revenue: money(budget.consumption?.revenue_cents),
            remaining: money(budget.consumption?.remaining_cents),
          })}
        {over && <strong className="text-error-primary"> {t('finance.budgets.over')}</strong>}
      </p>
    </div>
  );
}
