import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { formatMoney, formatRate, VAT_RATES } from '../../lib/money';
import styles from './Finance.module.css';
import { emptyRow, type LineRow, previewTotals, rowNet } from './lineRows';
import { TotalsView } from './TotalsView';

export interface LineEditorProps {
  rows: LineRow[];
  onChange: (rows: LineRow[]) => void;
  /** Field errors keyed like the server (`lines[0].quantity`). */
  errors?: Record<string, string>;
  /** Extra cell content of a row (e.g. inventory item picker). */
  extra?: (row: LineRow, update: (patch: Partial<LineRow>) => void) => ReactNode;
  extraLabel?: string;
}

/** Editable document lines with a live totals preview. */
export function LineEditor({ rows, onChange, errors = {}, extra, extraLabel }: LineEditorProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const update = (key: string, patch: Partial<LineRow>) =>
    onChange(rows.map((r) => (r.key === key ? { ...r, ...patch } : r)));
  const errorOf = (i: number, field: string) => errors[`lines[${i}].${field}`];
  const cell = (i: number, field: string, label: string, input: (a11y: object) => ReactNode) => {
    const err = errorOf(i, field);
    const id = `line-${i}-${field}`;
    return (
      <td>
        <label htmlFor={id} className="visually-hidden">
          {t('finance.lines.cellLabel', { field: label, n: i + 1 })}
        </label>
        {input({
          id,
          'aria-invalid': err ? true : undefined,
          'aria-describedby': err ? `${id}-err` : undefined,
        })}
        {err && (
          <span id={`${id}-err`} className="field-error">
            {t(`validation.${err}` as 'validation.invalid', {
              defaultValue: t('validation.invalid'),
            })}
          </span>
        )}
      </td>
    );
  };

  return (
    <fieldset>
      <legend>{t('finance.lines.title')}</legend>
      {errors.lines && <p className="field-error">{t('finance.lines.countError')}</p>}
      <div className="table-wrap">
        <table className={`table ${styles.lines}`}>
          <thead>
            <tr>
              <th scope="col">{t('finance.lines.description')}</th>
              {extra && <th scope="col">{extraLabel}</th>}
              <th scope="col">{t('finance.lines.quantity')}</th>
              <th scope="col">{t('finance.lines.unit')}</th>
              <th scope="col">{t('finance.lines.unitPrice')}</th>
              <th scope="col">{t('finance.lines.vat')}</th>
              <th scope="col">{t('finance.lines.discount')}</th>
              <th scope="col">{t('finance.lines.net')}</th>
              <th scope="col">
                <span className="visually-hidden">{t('common.actions')}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row, i) => {
              const net = rowNet(row);
              const set = (patch: Partial<LineRow>) => update(row.key, patch);
              return (
                <tr key={row.key}>
                  {cell(i, 'description', t('finance.lines.description'), (a) => (
                    <textarea
                      {...a}
                      className={`input ${styles.description}`}
                      rows={1}
                      maxLength={1000}
                      value={row.description}
                      onChange={(e) => set({ description: e.target.value })}
                    />
                  ))}
                  {extra && <td>{extra(row, set)}</td>}
                  {cell(i, 'quantity', t('finance.lines.quantity'), (a) => (
                    <input
                      {...a}
                      className="input"
                      inputMode="decimal"
                      value={row.quantity}
                      onChange={(e) => set({ quantity: e.target.value })}
                    />
                  ))}
                  {cell(i, 'unit', t('finance.lines.unit'), (a) => (
                    <input
                      {...a}
                      className="input"
                      maxLength={16}
                      value={row.unit}
                      onChange={(e) => set({ unit: e.target.value })}
                    />
                  ))}
                  {cell(i, 'unit_price_cents', t('finance.lines.unitPrice'), (a) => (
                    <input
                      {...a}
                      className="input"
                      inputMode="decimal"
                      value={row.unitPrice}
                      onChange={(e) => set({ unitPrice: e.target.value })}
                    />
                  ))}
                  {cell(i, 'vat_rate_bp', t('finance.lines.vat'), (a) => (
                    <select
                      {...a}
                      className="input"
                      value={row.vatRate}
                      onChange={(e) => set({ vatRate: Number(e.target.value) })}
                    >
                      {VAT_RATES.map((r) => (
                        <option key={r} value={r}>
                          {formatRate(r, lang)}
                        </option>
                      ))}
                    </select>
                  ))}
                  {cell(i, 'discount_bp', t('finance.lines.discount'), (a) => (
                    <input
                      {...a}
                      className="input"
                      inputMode="decimal"
                      placeholder="0"
                      value={row.discount}
                      onChange={(e) => set({ discount: e.target.value })}
                    />
                  ))}
                  <td className={styles.amount}>
                    {net === undefined ? '—' : formatMoney(net, lang)}
                  </td>
                  <td>
                    <button
                      type="button"
                      className="button button-small"
                      aria-label={t('finance.lines.remove', { n: i + 1 })}
                      onClick={() => onChange(rows.filter((r) => r.key !== row.key))}
                    >
                      ×
                    </button>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <button type="button" className="button" onClick={() => onChange([...rows, emptyRow(lang)])}>
        {t('finance.lines.add')}
      </button>
      <TotalsView totals={previewTotals(rows)} title={t('finance.totals.preview')} live />
    </fieldset>
  );
}
