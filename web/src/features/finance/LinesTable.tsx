import { useTranslation } from 'react-i18next';
import type { Line } from '../../api/financeTypes';
import { formatMoney, formatQuantity, formatRate } from '../../lib/money';
import styles from './Finance.module.css';

/** Read-only lines of a document (amounts computed by the server). */
export function LinesTable({ lines }: { lines: readonly Line[] | undefined }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  if (!lines || lines.length === 0) return <p className="muted">{t('finance.lines.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <caption className="visually-hidden">{t('finance.lines.title')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('finance.lines.description')}</th>
            <th scope="col">{t('finance.lines.quantity')}</th>
            <th scope="col">{t('finance.lines.unitPrice')}</th>
            <th scope="col">{t('finance.lines.vat')}</th>
            <th scope="col">{t('finance.lines.discount')}</th>
            <th scope="col">{t('finance.lines.net')}</th>
          </tr>
        </thead>
        <tbody>
          {lines.map((l, i) => (
            // biome-ignore lint/suspicious/noArrayIndexKey: lines have no identifier
            <tr key={i}>
              <td>{l.description}</td>
              <td className={styles.amount}>
                {formatQuantity(l.quantity, lang)} {l.unit}
              </td>
              <td className={styles.amount}>{formatMoney(l.unit_price_cents, lang)}</td>
              <td className={styles.amount}>{formatRate(l.vat_rate_bp, lang)}</td>
              <td className={styles.amount}>
                {l.discount_bp ? formatRate(l.discount_bp, lang) : '—'}
              </td>
              <td className={styles.amount}>{formatMoney(l.net_cents ?? 0, lang)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
