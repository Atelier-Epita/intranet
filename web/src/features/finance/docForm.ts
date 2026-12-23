import {
  DEFAULT_PRINT,
  type InvoiceInput,
  type OperationCategory,
  type QuoteInput,
} from '../../api/financeTypes';
import { addDays, isIsoDay } from '../../lib/dates';
import { documentLines } from './documentRows';
import { emptyRow, opt, rowsFromLines } from './lineRows';
import { today } from './queries';

export type DocKind = 'quote' | 'invoice';

/** Form values of a quote or invoice (new document when `doc` is undefined). */
export function docValues(
  doc: (Partial<QuoteInput> & Partial<InvoiceInput>) | undefined,
  lang = 'fr',
) {
  return {
    site_id: doc?.site_id ?? '',
    customer_id: doc?.customer_id ?? '',
    project_id: doc?.project_id ?? '',
    subject: doc?.subject ?? '',
    notes: doc?.notes ?? '',
    rows: doc?.lines?.length ? rowsFromLines(doc.lines, lang) : [emptyRow(lang)],
    print: doc?.print ?? DEFAULT_PRINT,
    valid_until: doc?.valid_until ?? addDays(today(), 30),
    service_date: doc?.service_date ?? '',
    operation_category: doc?.operation_category ?? ('services' as OperationCategory),
    vat_exemption_reason: doc?.vat_exemption_reason ?? '',
    payment_terms_days: doc?.payment_terms_days === undefined ? '' : String(doc.payment_terms_days),
  };
}

export type DocValues = ReturnType<typeof docValues>;

/** Validates the values and builds the quote or invoice input. */
export function docInput(
  kind: DocKind,
  v: DocValues,
): { input?: QuoteInput | InvoiceInput; errors: Record<string, string> } {
  const { lines, errors } = documentLines(v.rows);
  if (!v.site_id) errors.site_id = 'required';
  if (v.subject.length > 300) errors.subject = 'max';
  const common = {
    site_id: v.site_id,
    customer_id: opt(v.customer_id),
    project_id: opt(v.project_id),
    subject: opt(v.subject),
    notes: opt(v.notes),
    lines,
    print: v.print,
  };
  if (kind === 'quote') {
    if (!isIsoDay(v.valid_until)) errors.valid_until = 'datetime';
    if (Object.keys(errors).length > 0) return { errors };
    return { errors, input: { ...common, valid_until: v.valid_until } };
  }
  const terms = v.payment_terms_days.trim();
  if (terms && (!/^\d+$/.test(terms) || Number(terms) > 60)) errors.payment_terms_days = 'terms';
  if (v.service_date && !isIsoDay(v.service_date)) errors.service_date = 'datetime';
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
