import { uploadFile } from '../../api/files';
import { financeArn } from '../../api/finance';
import { createExpense, moveExpense, updateExpense } from '../../api/financeOps';
import type { Expense, ExpenseCategory, ExpenseInput } from '../../api/financeOpsTypes';
import { centsToInput, parseMoney } from '../../lib/money';
import { today } from './queries';

export interface ExpenseValues {
  site_id: string;
  project_id: string;
  title: string;
  date: string;
  category: ExpenseCategory;
  amount: string;
  vat: string;
}

/** Form values of a claim (new claim when undefined). */
export function expenseValues(e?: Expense, lang = 'fr'): ExpenseValues {
  return {
    site_id: e?.site_id ?? '',
    project_id: e?.project_id ?? '',
    title: e?.title ?? '',
    date: e?.date ?? today(),
    category: e?.category ?? 'supplies',
    amount: centsToInput(e?.amount_cents, lang),
    vat: e?.vat_cents ? centsToInput(e.vat_cents, lang) : '',
  };
}

/** Validates an expense claim (amount including VAT, VAT not above it). */
export function expenseInput(
  v: ExpenseValues,
  receipts: string[] = [],
): { input?: ExpenseInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  const amount = parseMoney(v.amount);
  const vat = v.vat.trim() ? parseMoney(v.vat) : 0;
  if (!v.site_id) errors.site_id = 'required';
  if (!v.title.trim()) errors.title = 'required';
  else if (v.title.trim().length > 200) errors.title = 'max';
  if (!/^\d{4}-\d{2}-\d{2}$/.test(v.date)) errors.date = 'datetime';
  else if (v.date > today()) errors.date = 'past';
  if (!amount) errors.amount_cents = 'amount';
  if (vat === undefined || (amount && vat > amount)) errors.vat_cents = 'amount';
  if (Object.keys(errors).length > 0 || !amount) return { errors };
  return {
    errors,
    input: {
      site_id: v.site_id,
      project_id: v.project_id || undefined,
      title: v.title.trim(),
      date: v.date,
      category: v.category,
      amount_cents: amount,
      vat_cents: vat,
      receipt_file_ids: receipts,
    },
  };
}

/**
 * Saves a claim: creates or updates it, uploads the receipt photo (owner = the claim, so the
 * claim must exist first), attaches it, then submits it when asked.
 */
export async function saveExpense(
  existing: Expense | undefined,
  input: ExpenseInput,
  photo: File | null,
  submit: boolean,
): Promise<Expense> {
  let claim = existing ? await updateExpense(existing.id, input) : await createExpense(input);
  if (photo) {
    const stored = await uploadFile(photo, {
      owner: financeArn(claim.site_id, 'expense', claim.id),
      purpose: 'receipt',
    });
    claim = await updateExpense(claim.id, {
      ...input,
      receipt_file_ids: [...(claim.receipt_file_ids ?? []), stored.id],
    });
  }
  return submit ? moveExpense(claim.id, 'submit') : claim;
}
