import { useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCreditNote } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { DocumentLines } from './DocumentLines';
import { documentLines } from './documentRows';
import { type LineRow, opt, rowsFromLines } from './lineRows';
import { financeKeys } from './queries';

const RADIO =
  'flex cursor-pointer items-start gap-3 rounded-xl p-3 text-sm ring-1 ring-secondary has-checked:bg-brand-primary has-checked:ring-2 has-checked:ring-brand';

/** Drafts a credit note (whole invoice or given lines), then opens it. */
export function CreditNoteModal({ invoice, onClose }: { invoice: Invoice; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const navigate = useNavigate();
  const [partial, setPartial] = useState(false);
  const [reason, setReason] = useState('');
  const [rows, setRows] = useState<LineRow[]>(() => rowsFromLines(invoice.lines, i18n.language));
  const { errors, modal } = useFormSave({
    validate: () => {
      const input = { reason: opt(reason) };
      if (!partial) return { input };
      const { lines, errors } = documentLines(rows);
      return { input: { lines, ...input }, errors };
    },
    save: (input: Parameters<typeof createCreditNote>[1]) => createCreditNote(invoice.id, input),
    invalidate: [financeKeys.list('invoices')],
    success: t('finance.invoices.creditCreated'),
    onSaved: (created) =>
      void navigate({
        to: '/app/finance/invoices',
        search: { panel: 'invoice', id: created.id },
        replace: true,
      }),
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.invoices.credit')}
      size={partial ? 'xl' : 'md'}
      submitLabel={t('finance.invoices.credit')}
    >
      <fieldset className="m-0 flex min-w-0 flex-col gap-2 border-0 p-0">
        <legend className="sr-only">{t('finance.invoices.credit')}</legend>
        <label className={RADIO}>
          <input type="radio" name="credit" checked={!partial} onChange={() => setPartial(false)} />
          {t('finance.invoices.creditWhole')}
        </label>
        <label className={RADIO}>
          <input type="radio" name="credit" checked={partial} onChange={() => setPartial(true)} />
          {t('finance.invoices.creditPartial')}
        </label>
      </fieldset>
      {partial && (
        <>
          <p className="text-sm text-tertiary">{t('finance.invoices.creditPartialHint')}</p>
          <DocumentLines rows={rows} onChange={setRows} errors={errors} keepOptions />
        </>
      )}
      <TextAreaField
        label={t('finance.invoices.creditReason')}
        rows={2}
        maxLength={1000}
        value={reason}
        onChange={setReason}
        error={errors.reason}
      />
    </FormModal>
  );
}
