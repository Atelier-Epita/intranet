import { useTranslation } from 'react-i18next';
import type { Budget } from '../../api/financeOpsTypes';
import { formatMoney } from '../../lib/money';
import styles from './Finance.module.css';

/** Share (0–100+) of a budget consumed by its commitments and payments. */
export function consumedPercent(budget: Budget): number {
  const total = budget.amount_cents ?? 0;
  const used = budget.consumption?.committed_cents ?? 0;
  if (total <= 0) return used > 0 ? 100 : 0;
  return Math.round((used / total) * 100);
}

/** Consumption bar of a budget; the bar is decorative, the sentence carries the figures. */
export function BudgetBar({ budget }: { budget: Budget }) {
  const { t, i18n } = useTranslation();
  const money = (c: number | undefined) => formatMoney(c ?? 0, i18n.language);
  const percent = consumedPercent(budget);
  const over = percent > 100;
  return (
    <div>
      <div className={styles.bar} aria-hidden="true">
        <span
          className={`${styles.fill} ${over ? styles.over : ''}`}
          style={{ width: `${Math.min(percent, 100)}%` }}
        />
      </div>
      <p className="hint">
        {t('finance.budgets.consumption', {
          used: money(budget.consumption?.committed_cents),
          total: money(budget.amount_cents),
          percent,
        })}{' '}
        <span className="muted">
          {t('finance.budgets.detail', {
            paid: money(budget.consumption?.paid_cents),
            revenue: money(budget.consumption?.revenue_cents),
            remaining: money(budget.consumption?.remaining_cents),
          })}
        </span>
        {over && <strong className="field-error"> {t('finance.budgets.over')}</strong>}
      </p>
    </div>
  );
}
