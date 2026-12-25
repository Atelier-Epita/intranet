import { useTranslation } from 'react-i18next';
import { formatMoney, formatRate, type Totals } from '../../lib/money';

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
  const row = 'flex items-baseline justify-between gap-4';
  return (
    <section
      className="bg-primary ring-secondary ml-auto w-full max-w-sm rounded-xl p-4 ring-1"
      aria-label={title}
      aria-live={live ? 'polite' : undefined}
      data-ui
    >
      <h3 className="text-tertiary mb-2 text-sm font-medium">{title}</h3>
      <dl className="flex flex-col gap-1.5 text-sm">
        <div className={row}>
          <dt className="text-secondary">{t('finance.totals.net')}</dt>
          <dd className="text-primary tabular-nums">{money(totals.net_cents)}</dd>
        </div>
        {totals.breakdown.map((b) => (
          <div className={row} key={b.rate_bp}>
            <dt className="text-tertiary">
              {t('finance.totals.vatAt', {
                rate: formatRate(b.rate_bp, lang),
                base: money(b.base_cents),
              })}
            </dt>
            <dd className="text-primary tabular-nums">{money(b.vat_cents)}</dd>
          </div>
        ))}
        <div className={row}>
          <dt className="text-secondary">{t('finance.totals.vat')}</dt>
          <dd className="text-primary tabular-nums">{money(totals.vat_cents)}</dd>
        </div>
        <div className={`${row} border-secondary text-md border-t pt-2 font-semibold`}>
          <dt className="text-primary">{t('finance.totals.gross')}</dt>
          <dd className="text-primary tabular-nums">{money(totals.gross_cents)}</dd>
        </div>
      </dl>
    </section>
  );
}
