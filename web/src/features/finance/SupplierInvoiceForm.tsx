import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { attachPurchaseInvoice } from '../../api/financeOps';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { SensitiveHint } from './common';
import { financeKeys, today } from './queries';

/** Records the supplier invoice of a received purchase, with its file (sensitive). */
export function SupplierInvoiceForm({ purchaseId, owner }: { purchaseId: string; owner: string }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const fileId = useId();
  const [reference, setReference] = useState('');
  const [date, setDate] = useState(today());
  const [file, setFile] = useState<File | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: async () => {
      const stored = file ? await uploadFile(file, { owner, purpose: 'supplier_invoice' }) : null;
      return attachPurchaseInvoice(purchaseId, {
        file_id: stored?.id,
        reference: reference.trim(),
        date,
      });
    },
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const found: Record<string, string> = {};
    if (!reference.trim()) found.reference = 'required';
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) found.date = 'datetime';
    setErrors(found);
    if (Object.keys(found).length === 0) save.mutate();
  }

  return (
    <form noValidate onSubmit={submit} className="section" aria-labelledby={`${fileId}-title`}>
      <h3 id={`${fileId}-title`}>{t('finance.purchases.attachInvoice')}</h3>
      <SensitiveHint />
      <div className="form-grid">
        <Field
          name="reference"
          label={t('finance.purchases.invoiceRef')}
          error={errors.reference}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={100}
              value={reference}
              onChange={(e) => setReference(e.target.value)}
            />
          )}
        </Field>
        <Field name="date" label={t('finance.purchases.invoiceDate')} error={errors.date} required>
          {(a11y) => (
            <input
              {...a11y}
              type="date"
              className="input"
              value={date}
              onChange={(e) => setDate(e.target.value)}
            />
          )}
        </Field>
        <div className="field">
          <label htmlFor={fileId}>{t('finance.purchases.invoiceFile')}</label>
          <input
            id={fileId}
            type="file"
            className="input"
            accept="application/pdf,image/*"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
          />
        </div>
      </div>
      {save.isError && <ProblemAlert error={save.error} />}
      <button type="submit" className="button button-primary" disabled={save.isPending}>
        {t('finance.purchases.attachInvoice')}
      </button>
    </form>
  );
}
