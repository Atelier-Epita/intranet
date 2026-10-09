import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createCreditNote } from '../../api/finance';
import type { Invoice } from '../../api/financeTypes';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { LineEditor } from './LineEditor';
import { emptyRow, type LineRow, rowsToLines } from './lineRows';
import { financeKeys } from './queries';

const RADIO =
  'flex cursor-pointer items-start gap-3 rounded-xl p-3 text-sm ring-1 ring-secondary has-checked:bg-brand-primary has-checked:ring-2 has-checked:ring-brand';

/** Drafts a credit note (whole invoice or given lines), then opens it. */
export function CreditNoteModal({ invoice, onClose }: { invoice: Invoice; onClose: () => void }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [partial, setPartial] = useState(false);
  const [reason, setReason] = useState('');
  const [rows, setRows] = useState<LineRow[]>(() => [emptyRow(i18n.language)]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const create = useMutation({
    mutationFn: (input: Parameters<typeof createCreditNote>[1]) =>
      createCreditNote(invoice.id, input),
    onSuccess: async (cn) => {
      await client.invalidateQueries({ queryKey: financeKeys.list('invoices') });
      toast.success(t('finance.invoices.creditCreated'));
      await navigate({
        to: '/app/finance/invoices',
        search: { panel: 'invoice', id: cn.id },
        replace: true,
      });
    },
  });
  const all = mergeFieldErrors(errors, create.error);

  function submit() {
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
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.invoices.credit')}
      size={partial ? 'xl' : 'md'}
      onSubmit={submit}
      isSubmitting={create.isPending}
      error={create.error}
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
      {partial && <LineEditor rows={rows} onChange={setRows} errors={all} />}
      <TextAreaField
        label={t('finance.invoices.creditReason')}
        rows={2}
        maxLength={1000}
        value={reason}
        onChange={setReason}
        error={all.reason}
      />
    </FormModal>
  );
}
