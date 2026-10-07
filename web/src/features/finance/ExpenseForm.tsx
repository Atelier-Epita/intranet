import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  EXPENSE_CATEGORIES,
  type Expense,
  type ExpenseCategory,
  type ExpenseInput,
} from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { CameraCapture } from '../../components/CameraCapture';
import { Field } from '../../components/Field';
import { centsToInput, parseMoney } from '../../lib/money';
import { ProjectPicker } from '../projects/ProjectPicker';
import { SiteSelect } from './common';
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

export function expenseValues(e?: Expense, lang = 'fr'): ExpenseValues {
  return {
    site_id: e?.site_id ?? '',
    project_id: e?.project_id ?? '',
    title: e?.title ?? '',
    date: e?.date ?? today(),
    category: e?.category ?? 'fournitures',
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

export interface ExpenseFormProps {
  initial: ExpenseValues;
  receipts?: string[];
  serverErrors?: Record<string, string>;
  pending: boolean;
  error: unknown;
  /** `submit` is true when the claim must be sent to the treasurers right away. */
  onSubmit: (input: ExpenseInput, photo: File | null, submit: boolean) => void;
  siteLocked?: boolean;
}

/** Expense claim fields with an optional receipt photo (camera or file). */
export function ExpenseForm(props: ExpenseFormProps) {
  const { initial, receipts = [], serverErrors = {}, pending, error, onSubmit, siteLocked } = props;
  const { t } = useTranslation();
  const [v, setV] = useState(initial);
  const [photo, setPhoto] = useState<File | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const all = { ...serverErrors, ...errors };
  const set = (patch: Partial<ExpenseValues>) => setV((cur) => ({ ...cur, ...patch }));

  function send(e: FormEvent, submit: boolean) {
    e.preventDefault();
    const { input, errors: found } = expenseInput(v, receipts);
    setErrors(found);
    if (input) onSubmit(input, photo, submit);
  }

  const text = (key: 'title' | 'amount' | 'vat', label: string, extra: object = {}) => {
    const errKey = { title: 'title', amount: 'amount_cents', vat: 'vat_cents' }[key];
    return (
      <Field name={key} label={label} error={all[errKey]} required={key !== 'vat'}>
        {(a11y) => (
          <input
            {...a11y}
            {...extra}
            className="input"
            value={v[key]}
            onChange={(e) => set({ [key]: e.target.value })}
          />
        )}
      </Field>
    );
  };

  return (
    <form noValidate onSubmit={(e) => send(e, true)}>
      <div className="form-grid">
        {!siteLocked && (
          <SiteSelect
            value={v.site_id}
            onChange={(s) => set({ site_id: s })}
            required
            error={all.site_id}
          />
        )}
        {text('title', t('finance.fields.title'), { maxLength: 200 })}
        <Field name="date" label={t('finance.fields.date')} error={all.date} required>
          {(a11y) => (
            <input
              {...a11y}
              type="date"
              className="input"
              max={today()}
              value={v.date}
              onChange={(e) => set({ date: e.target.value })}
            />
          )}
        </Field>
        <Field name="category" label={t('finance.expenses.category')}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={v.category}
              onChange={(e) => set({ category: e.target.value as ExpenseCategory })}
            >
              {EXPENSE_CATEGORIES.map((c) => (
                <option key={c} value={c}>
                  {t(`finance.expenses.categories.${c}`)}
                </option>
              ))}
            </select>
          )}
        </Field>
        {text('amount', t('finance.expenses.amount'), { inputMode: 'decimal' })}
        {text('vat', t('finance.expenses.vat'), { inputMode: 'decimal' })}
        <Field name="project_id" label={t('finance.fields.project')}>
          {(a11y) => (
            <ProjectPicker
              {...a11y}
              site={v.site_id || undefined}
              value={v.project_id}
              onChange={(id) => set({ project_id: id })}
            />
          )}
        </Field>
      </div>
      <CameraCapture label={t('finance.expenses.receipt')} onCapture={setPhoto} />
      {photo && (
        <p role="status" className="actions">
          {t('finance.expenses.receiptReady', { name: photo.name })}
          <button type="button" className="button button-small" onClick={() => setPhoto(null)}>
            {t('common.remove')}
          </button>
        </p>
      )}
      {error ? <ProblemAlert error={error} /> : null}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={pending}>
          {t('finance.expenses.submit')}
        </button>
        <button type="button" className="button" disabled={pending} onClick={(e) => send(e, false)}>
          {t('finance.saveDraft')}
        </button>
      </div>
    </form>
  );
}
