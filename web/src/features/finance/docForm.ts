import type { InvoiceInput, OperationCategory, QuoteInput } from '../../api/financeTypes';
import { addDays } from '../../lib/dates';
import { emptyRow, type LineRow, rowsFromLines, rowsToLines } from './lineRows';
import { today } from './queries';

export type DocKind = 'quote' | 'invoice';

export interface DocValues {
  site_id: string;
  customer_id: string;
  project_id: string;
  subject: string;
  notes: string;
  rows: LineRow[];
  valid_until: string;
  service_date: string;
  operation_category: OperationCategory;
  vat_exemption_reason: string;
  payment_terms_days: string;
}

/** Form values of a quote or invoice (new document when `doc` is undefined). */
export function docValues(
  doc: (Partial<QuoteInput> & Partial<InvoiceInput>) | undefined,
  lang = 'fr',
  defaults: { site_id?: string; project_id?: string } = {},
): DocValues {
  return {
    site_id: doc?.site_id ?? defaults.site_id ?? '',
    customer_id: doc?.customer_id ?? '',
    project_id: doc?.project_id ?? defaults.project_id ?? '',
    subject: doc?.subject ?? '',
    notes: doc?.notes ?? '',
    rows: doc?.lines?.length ? rowsFromLines(doc.lines, lang) : [emptyRow(lang)],
    valid_until: doc?.valid_until ?? addDays(today(), 30),
    service_date: doc?.service_date ?? '',
    operation_category: doc?.operation_category ?? 'services',
    vat_exemption_reason: doc?.vat_exemption_reason ?? '',
    payment_terms_days: doc?.payment_terms_days === undefined ? '' : String(doc.payment_terms_days),
  };
}

const opt = (s: string) => s.trim() || undefined;
const DATE = /^\d{4}-\d{2}-\d{2}$/;

/** Validates the values and builds the quote or invoice input. */
export function docInput(
  kind: DocKind,
  v: DocValues,
): { input?: QuoteInput | InvoiceInput; errors: Record<string, string> } {
  const { lines, errors } = rowsToLines(v.rows);
  if (!v.site_id) errors.site_id = 'required';
  if (v.subject.length > 300) errors.subject = 'max';
  const common = {
    site_id: v.site_id,
    customer_id: opt(v.customer_id),
    project_id: opt(v.project_id),
    subject: opt(v.subject),
    notes: opt(v.notes),
    lines,
  };
  if (kind === 'quote') {
    if (!DATE.test(v.valid_until)) errors.valid_until = 'datetime';
    if (Object.keys(errors).length > 0) return { errors };
    return { errors, input: { ...common, valid_until: v.valid_until } };
  }
  const terms = v.payment_terms_days.trim();
  if (terms && (!/^\d+$/.test(terms) || Number(terms) > 60)) errors.payment_terms_days = 'terms';
  if (v.service_date && !DATE.test(v.service_date)) errors.service_date = 'datetime';
  if (lines.some((l) => l.vat_rate_bp === 0) && !v.vat_exemption_reason.trim()) {
    errors.vat_exemption_reason = 'required';
  }
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: {
      ...common,
      service_date: opt(v.service_date),
      operation_category: v.operation_category,
      vat_exemption_reason: opt(v.vat_exemption_reason),
      payment_terms_days: terms ? Number(terms) : undefined,
    },
  };
}
