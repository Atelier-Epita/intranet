import { useTranslation } from 'react-i18next';
import { formatMoney, formatRate, type Totals } from '../../lib/money';
import styles from './Finance.module.css';

export interface TotalsViewProps {
  totals: Totals | undefined;
  title: string;
  /** Announces updates politely (live preview while editing). */
  live?: boolean;
}

/** Net, VAT breakdown per rate and gross total of a document. */
export function TotalsView({ totals, title, live }: TotalsViewProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const money = (c: number) => formatMoney(c, lang);
  if (!totals) return null;
  return (
    <section className={styles.totals} aria-label={title} aria-live={live ? 'polite' : undefined}>
      <h3 className="hint">{title}</h3>
      <dl className="dl">
        <div className="dl-row">
          <dt>{t('finance.totals.net')}</dt>
          <dd className={styles.amount}>{money(totals.net_cents)}</dd>
        </div>
        {totals.breakdown.map((b) => (
          <div className="dl-row" key={b.rate_bp}>
            <dt>
              {t('finance.totals.vatAt', {
                rate: formatRate(b.rate_bp, lang),
                base: money(b.base_cents),
              })}
            </dt>
            <dd className={styles.amount}>{money(b.vat_cents)}</dd>
          </div>
        ))}
        <div className="dl-row">
          <dt>{t('finance.totals.vat')}</dt>
          <dd className={styles.amount}>{money(totals.vat_cents)}</dd>
        </div>
        <div className="dl-row">
          <dt>
            <strong>{t('finance.totals.gross')}</strong>
          </dt>
          <dd className={styles.amount}>
            <strong>{money(totals.gross_cents)}</strong>
          </dd>
        </div>
      </dl>
    </section>
  );
}
