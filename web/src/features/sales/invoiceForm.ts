import type { InvoiceRequest } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { isIsoDay } from '../../lib/dates';
import { parsePercent } from '../../lib/money';

/** Invoice request of the generation dialog. */
export interface InvoiceValues {
  mode: 'full' | 'deposit' | 'delivery';
  /** Percentage of the net amount ("30"). */
  deposit: string;
  /** Quantity to bill per line id. */
  quantities: Record<string, string>;
  service_date: string;
  notes: string;
}

export function invoiceRequest(
  v: InvoiceValues,
  billable: Record<string, number>,
): { input?: InvoiceRequest; errors: FieldErrors } {
  const errors: FieldErrors = {};
  const input: InvoiceRequest = { mode: v.mode };
  if (v.service_date) {
    if (isIsoDay(v.service_date)) input.service_date = v.service_date;
    else errors.service_date = 'date';
  }
  if (v.notes.trim()) input.notes = v.notes.trim();
  if (v.mode === 'deposit') {
    const bp = parsePercent(v.deposit);
    if (bp === undefined || bp <= 0) errors.deposit = 'percent';
    else input.deposit_bp = bp;
  }
  if (v.mode === 'delivery') {
    const lines: { line_id: string; quantity: number }[] = [];
    for (const [id, raw] of Object.entries(v.quantities)) {
      if (!raw.trim()) continue;
      const n = Number(raw);
      if (!Number.isInteger(n) || n < 0 || n > (billable[id] ?? 0))
        errors[`quantities.${id}`] = 'quantity_range';
      else if (n > 0) lines.push({ line_id: id, quantity: n });
    }
    if (lines.length === 0 && Object.keys(errors).length === 0) errors.quantities = 'required';
    input.lines = lines;
  }
  return Object.keys(errors).length > 0 ? { errors } : { input, errors };
}
