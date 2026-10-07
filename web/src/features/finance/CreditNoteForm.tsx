import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCreditNote } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { LineEditor } from './LineEditor';
import { emptyRow, type LineRow, rowsToLines } from './lineRows';
import { financeKeys } from './queries';

/** Drafts a credit note: whole invoice, or the given lines; opens the new draft. */
export function CreditNoteForm({ invoice }: { invoice: Invoice }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [partial, setPartial] = useState(false);
  const [reason, setReason] = useState('');
  const [rows, setRows] = useState<LineRow[]>(() => [emptyRow(i18n.language)]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const create = useMutation({
    mutationFn: (input: Parameters<typeof createCreditNote>[1]) =>
      createCreditNote(invoice.id, input),
    onSuccess: async (cn) => {
      await client.invalidateQueries({ queryKey: financeKeys.list('invoices') });
      await navigate({ to: '/app/finances/factures/$invoiceId', params: { invoiceId: cn.id } });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  if (!open) {
    return (
      <p>
        <button type="button" className="button" onClick={() => setOpen(true)}>
          {t('finance.invoices.credit')}
        </button>
      </p>
    );
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    const trimmed = reason.trim() || undefined;
    if (!partial) {
      create.mutate({ reason: trimmed });
      return;
    }
    const { lines, errors: found } = rowsToLines(rows);
    setErrors(found);
    if (Object.keys(found).length === 0) create.mutate({ lines, reason: trimmed });
  }

  return (
    <form noValidate onSubmit={submit} className="section" aria-labelledby="credit-title">
      <h3 id="credit-title">{t('finance.invoices.credit')}</h3>
      <fieldset className="checks">
        <legend className="visually-hidden">{t('finance.invoices.credit')}</legend>
        <label>
          <input type="radio" checked={!partial} onChange={() => setPartial(false)} />
          {t('finance.invoices.creditWhole')}
        </label>
        <label>
          <input type="radio" checked={partial} onChange={() => setPartial(true)} />
          {t('finance.invoices.creditPartial')}
        </label>
      </fieldset>
      {partial && <LineEditor rows={rows} onChange={setRows} errors={errors} />}
      <Field name="reason" label={t('finance.invoices.creditReason')} error={errors.reason}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={2}
            maxLength={1000}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          />
        )}
      </Field>
      {create.isError && <ProblemAlert error={create.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={create.isPending}>
          {t('finance.invoices.credit')}
        </button>
        <button type="button" className="button" onClick={() => setOpen(false)}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
