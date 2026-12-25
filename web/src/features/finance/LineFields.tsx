import { cx } from '@ui/utils/cx';
import { type InputHTMLAttributes, type ReactNode, useId } from 'react';
import { useTranslation } from 'react-i18next';
import { useErrorMessage } from '../../components/form/errors';
import { formatMoney, formatRate, VAT_RATES } from '../../lib/money';
import { UNITS } from '../../lib/units';
import { type LineRow, rowNet } from './lineRows';

const CONTROL =
  'h-10 pointer-coarse:h-11 w-full min-w-0 rounded-lg bg-primary px-3 text-md text-primary shadow-xs outline-hidden ring-1 ring-primary ring-inset focus:ring-2 focus:ring-brand aria-invalid:ring-error_subtle sm:text-sm';

export interface CellProps {
  /** Text of the label (`finance.lines.<field>`). */
  field: 'description' | 'quantity' | 'unit' | 'unitPrice' | 'vat' | 'discount';
  /** Line number, for the accessible name. */
  line: number | string;
  error?: string;
  className?: string;
  children: (control: Record<string, unknown> & { className: string }) => ReactNode;
}

/** Labelled control of a line. */
export function Cell({ field, line, error, className, children }: CellProps) {
  const { t } = useTranslation();
  const id = useId();
  const message = useErrorMessage()(error);
  const label = t(`finance.lines.${field}`);
  return (
    <div className={cx('flex min-w-0 flex-col gap-1', className)}>
      <label htmlFor={id} className="text-secondary text-xs font-medium">
        {label}
      </label>
      {children({
        id,
        className: CONTROL,
        'aria-label': t('finance.lines.cellLabel', { field: label, n: line }),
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

export interface LineFieldsProps {
  row: LineRow;
  /** Line number shown to the user. */
  n: number | string;
  /** Prefix of its field errors. */
  at: string;
  errors: Record<string, string>;
  onChange: (patch: Partial<LineRow>) => void;
}

/** Quantity, unit, price, VAT, discount and net amount of a line. */
export function LineFields({ row, n, at, errors, onChange }: LineFieldsProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const net = rowNet(row);
  const units = useId();
  const input = (
    field: 'quantity' | 'unit' | 'unitPrice' | 'discount',
    errorKey: string,
    props: InputHTMLAttributes<HTMLInputElement>,
  ) => (
    <Cell field={field} line={n} error={errors[`${at}${errorKey}`]}>
      {(control) => (
        <input
          {...control}
          value={row[field]}
          onChange={(e) => onChange({ [field]: e.target.value })}
          {...props}
        />
      )}
    </Cell>
  );
  return (
    <div className="grid grid-cols-2 gap-3 @lg:grid-cols-3 @3xl:grid-cols-6">
      {input('quantity', 'quantity', { inputMode: 'decimal' })}
      {input('unit', 'unit', { maxLength: 16, list: units })}
      <datalist id={units}>
        {UNITS.map((u) => (
          <option key={u} value={u} />
        ))}
      </datalist>
      {input('unitPrice', 'unit_price_cents', { inputMode: 'decimal' })}
      <Cell field="vat" line={n} error={errors[`${at}vat_rate_bp`]}>
        {(control) => (
          <select
            {...control}
            value={row.vatRate}
            onChange={(e) => onChange({ vatRate: Number(e.target.value) })}
          >
            {VAT_RATES.map((r) => (
              <option key={r} value={r}>
                {formatRate(r, lang)}
              </option>
            ))}
          </select>
        )}
      </Cell>
      {input('discount', 'discount_bp', {
        inputMode: 'decimal',
        placeholder: '0',
        disabled: row.adjustment,
        ...(row.adjustment ? { value: '' } : {}),
      })}
      <div className="flex flex-col gap-1">
        <span className="text-secondary text-xs font-medium">{t('finance.lines.net')}</span>
        <span className="text-primary flex h-10 items-center justify-end text-sm font-semibold tabular-nums">
          {net === undefined ? '—' : formatMoney(net, lang)}
        </span>
      </div>
    </div>
  );
}

/** Badge of a deduction line. */
export function AdjustmentBadge() {
  const { t } = useTranslation();
  return (
    <span className="bg-utility-warning-50 text-utility-warning-700 ring-utility-warning-200 self-start rounded-md px-2 py-0.5 text-xs font-medium ring-1">
      {t('finance.lines.adjustment')}
    </span>
  );
}
