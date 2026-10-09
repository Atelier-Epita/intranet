import type { Purchase, PurchaseInput, PurchaseLine, ReceiveLine } from '../../api/financeOpsTypes';
import { parseQuantity } from '../../lib/money';
import { emptyRow, type LineRow, rowsFromLines, rowsToLines } from './lineRows';

export interface PurchaseValues {
  site_id: string;
  project_id: string;
  budget_id: string;
  supplier_id: string;
  title: string;
  justification: string;
  account: string;
  rows: LineRow[];
}

/** Form values of a purchase request (empty request when undefined). */
export function purchaseValues(p?: Purchase, lang = 'fr'): PurchaseValues {
  return {
    site_id: p?.site_id ?? '',
    project_id: p?.project_id ?? '',
    budget_id: p?.budget_id ?? '',
    supplier_id: p?.supplier_id ?? '',
    title: p?.title ?? '',
    justification: p?.justification ?? '',
    account: p?.account ?? '',
    rows: p?.lines?.length ? rowsFromLines(p.lines, lang) : [emptyRow(lang)],
  };
}

/** Validates a purchase request and builds the input. */
export function purchaseInput(v: PurchaseValues): {
  input?: PurchaseInput;
  errors: Record<string, string>;
} {
  const { lines, errors } = rowsToLines(v.rows);
  if (!v.site_id) errors.site_id = 'required';
  if (!v.title.trim()) errors.title = 'required';
  else if (v.title.trim().length > 200) errors.title = 'max';
  if (lines.length === 0) errors.lines = 'count';
  if (v.account.trim() && !/^6\d{2,7}$/.test(v.account.trim())) errors.account = 'account';
  if (Object.keys(errors).length > 0) return { errors };
  const opt = (s: string) => s.trim() || undefined;
  return {
    errors,
    input: {
      site_id: v.site_id,
      project_id: opt(v.project_id),
      budget_id: opt(v.budget_id),
      supplier_id: opt(v.supplier_id),
      title: v.title.trim(),
      justification: opt(v.justification),
      account: opt(v.account),
      lines,
    },
  };
}

/** Quantity of a line still awaited (milli-units). */
export function remainingMilli(l: PurchaseLine): number {
  return Math.max(0, l.quantity - (l.received_milli ?? 0));
}

/**
 * Validates the typed quantities (keyed by line ID) against the remaining quantities; lines left
 * at zero are skipped.
 */
export function receiptLines(
  lines: readonly PurchaseLine[],
  values: Record<string, string>,
): { lines: ReceiveLine[]; errors: Record<string, string> } {
  const out: ReceiveLine[] = [];
  const errors: Record<string, string> = {};
  for (const l of lines) {
    if (!l.id || remainingMilli(l) === 0) continue;
    const raw = (values[l.id] ?? '').trim();
    const q = raw === '' ? 0 : parseQuantity(raw);
    if (q === undefined || q > remainingMilli(l)) errors[l.id] = 'range';
    else if (q > 0) out.push({ line_id: l.id, quantity_milli: q });
  }
  if (out.length === 0 && Object.keys(errors).length === 0) errors.lines = 'required';
  return { lines: out, errors };
}
