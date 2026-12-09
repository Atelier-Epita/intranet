import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { cx } from '@ui/utils/cx';
import { Plus, Trash01 } from '@untitledui/icons';
import { type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from '../../components/form/errors';
import { formatMoney, formatRate, VAT_RATES } from '../../lib/money';
import { emptyRow, type LineRow, previewTotals, rowNet } from './lineRows';
import { TotalsView } from './TotalsView';

export interface LineEditorProps {
  rows: LineRow[];
  onChange: (rows: LineRow[]) => void;
  /** Field errors keyed like the server (`lines[0].quantity`). */
  errors?: Record<string, string>;
  /** Extra content of a line (e.g. inventory item picker). */
  extra?: (row: LineRow, update: (patch: Partial<LineRow>) => void, index: number) => ReactNode;
}

const CONTROL =
  'h-10 w-full min-w-0 rounded-lg bg-primary px-3 text-md text-primary shadow-xs outline-hidden ring-1 ring-primary ring-inset focus:ring-2 focus:ring-brand aria-invalid:ring-error_subtle sm:text-sm';

interface CellProps {
  label: string;
  /** Accessible name including the line number. */
  name: string;
  error?: string;
  className?: string;
  children: (a11y: Record<string, unknown>) => ReactNode;
}

function Cell({ label, name, error, className, children }: CellProps) {
  const id = useId();
  const message = useErrorMessage()(error);
  return (
    <div className={cx('flex min-w-0 flex-col gap-1', className)}>
      <label htmlFor={id} className="font-medium text-secondary text-xs">
        {label}
      </label>
      {children({
        id,
        className: CONTROL,
        'aria-label': name,
        'aria-invalid': error ? true : undefined,
        'aria-describedby': error ? `${id}-err` : undefined,
      })}
      {message && (
        <span id={`${id}-err`} className="text-error-primary text-xs">
          {message}
        </span>
      )}
    </div>
  );
}

/** Editable document lines (one card per line, responsive) with a live totals preview. */
export function LineEditor({ rows, onChange, errors = {}, extra }: LineEditorProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const update = (key: string, patch: Partial<LineRow>) =>
    onChange(rows.map((r) => (r.key === key ? { ...r, ...patch } : r)));
  const label = (field: string) => t(`finance.lines.${field}` as 'finance.lines.unit');
  const name = (field: string, n: number) =>
    t('finance.lines.cellLabel', { field: label(field), n });

  return (
    <fieldset className="m-0 flex min-w-0 flex-col gap-3 border-0 p-0" data-ui>
      <legend className="mb-2 font-semibold text-md text-primary">
        {t('finance.lines.title')}
      </legend>
      {errors.lines && (
        <p className="text-error-primary text-sm" role="alert">
          {t('finance.lines.countError')}
        </p>
      )}
      <ol className="flex flex-col gap-3">
        {rows.map((row, i) => {
          const net = rowNet(row);
          const set = (patch: Partial<LineRow>) => update(row.key, patch);
          const err = (field: string) => errors[`lines[${i}].${field}`];
          return (
            <li
              key={row.key}
              className="flex flex-col gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary"
            >
              {row.adjustment && (
                <span className="self-start rounded-md bg-utility-warning-50 px-2 py-0.5 font-medium text-utility-warning-700 text-xs ring-1 ring-utility-warning-200">
                  {t('finance.lines.adjustment')}
                </span>
              )}
              <div className="flex items-start gap-2">
                <Cell
                  label={label('description')}
                  name={name('description', i + 1)}
                  error={err('description')}
                  className="flex-1"
                >
                  {(a) => (
                    <textarea
                      {...a}
                      className={cx(a.className as string, 'h-auto min-h-10 py-2')}
                      rows={2}
                      maxLength={1000}
                      value={row.description}
                      onChange={(e) => set({ description: e.target.value })}
                    />
                  )}
                </Cell>
                <ButtonUtility
                  className="mt-6"
                  color="tertiary"
                  size="xs"
                  icon={Trash01}
                  tooltip={t('finance.lines.remove', { n: i + 1 })}
                  aria-label={t('finance.lines.remove', { n: i + 1 })}
                  onPress={() => onChange(rows.filter((r) => r.key !== row.key))}
                />
              </div>
              {extra?.(row, set, i)}
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                <Cell
                  label={label('quantity')}
                  name={name('quantity', i + 1)}
                  error={err('quantity')}
                >
                  {(a) => (
                    <input
                      {...a}
                      inputMode="decimal"
                      value={row.quantity}
                      onChange={(e) => set({ quantity: e.target.value })}
                    />
                  )}
                </Cell>
                <Cell label={label('unit')} name={name('unit', i + 1)} error={err('unit')}>
                  {(a) => (
                    <input
                      {...a}
                      maxLength={16}
                      value={row.unit}
                      onChange={(e) => set({ unit: e.target.value })}
                    />
                  )}
                </Cell>
                <Cell
                  label={label('unitPrice')}
                  name={name('unitPrice', i + 1)}
                  error={err('unit_price_cents')}
                >
                  {(a) => (
                    <input
                      {...a}
                      inputMode="decimal"
                      value={row.unitPrice}
                      onChange={(e) => set({ unitPrice: e.target.value })}
                    />
                  )}
                </Cell>
                <Cell label={label('vat')} name={name('vat', i + 1)} error={err('vat_rate_bp')}>
                  {(a) => (
                    <select
                      {...a}
                      value={row.vatRate}
                      onChange={(e) => set({ vatRate: Number(e.target.value) })}
                    >
                      {VAT_RATES.map((r) => (
                        <option key={r} value={r}>
                          {formatRate(r, lang)}
                        </option>
                      ))}
                    </select>
                  )}
                </Cell>
                <Cell
                  label={label('discount')}
                  name={name('discount', i + 1)}
                  error={err('discount_bp')}
                >
                  {(a) => (
                    <input
                      {...a}
                      inputMode="decimal"
                      placeholder="0"
                      disabled={row.adjustment}
                      value={row.adjustment ? '' : row.discount}
                      onChange={(e) => set({ discount: e.target.value })}
                    />
                  )}
                </Cell>
                <div className="flex flex-col gap-1">
                  <span className="font-medium text-secondary text-xs">{label('net')}</span>
                  <span className="flex h-10 items-center justify-end font-semibold text-primary text-sm tabular-nums">
                    {net === undefined ? '—' : formatMoney(net, lang)}
                  </span>
                </div>
              </div>
            </li>
          );
        })}
      </ol>
      <div>
        <Button
          color="secondary"
          size="sm"
          iconLeading={Plus}
          onPress={() => onChange([...rows, emptyRow(lang)])}
        >
          {t('finance.lines.add')}
        </Button>
      </div>
      <TotalsView totals={previewTotals(rows)} title={t('finance.totals.preview')} live />
    </fieldset>
  );
}
