import { useTranslation } from 'react-i18next';
import type { Payment } from '../../api/financeOpsTypes';
import { formatDate } from '../../lib/dates';
import { Money } from './common';
import styles from './Finance.module.css';

/** Recorded payments. */
export function PaymentTable({ payments }: { payments: readonly Payment[] }) {
  const { t, i18n } = useTranslation();
  if (payments.length === 0) return <p className="muted">{t('finance.payments.empty')}</p>;
  return (
    <div className="table-wrap">
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.fields.date')}</th>
            <th scope="col">{t('finance.payments.direction')}</th>
            <th scope="col">{t('finance.payments.method')}</th>
            <th scope="col">{t('finance.payments.reference')}</th>
            <th scope="col">{t('finance.payments.amount')}</th>
            <th scope="col">{t('finance.payments.fees')}</th>
            <th scope="col">{t('finance.payments.allocations')}</th>
          </tr>
        </thead>
        <tbody>
          {payments.map((p) => (
            <tr key={p.id}>
              <td>{formatDate(p.date, i18n.language)}</td>
              <td>{t(p.incoming ? 'finance.payments.in' : 'finance.payments.out')}</td>
              <td>{t(`finance.payments.methods.${p.method}`)}</td>
              <td>{p.reference || '—'}</td>
              <td className={styles.amount}>
                <Money cents={p.amount_cents} />
              </td>
              <td className={styles.amount}>
                {p.fees_cents ? <Money cents={p.fees_cents} /> : '—'}
              </td>
              <td>
                {p.allocations.map((a) => (
                  <span key={`${a.kind}-${a.id}`} className="badge">
                    {t(`finance.payments.kinds.${a.kind}`)} <Money cents={a.amount_cents} />
                  </span>
                ))}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
