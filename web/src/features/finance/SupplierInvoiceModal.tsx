import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { financeArn } from '../../api/finance';
import { attachPurchaseInvoice } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { financeKeys, today } from './queries';
import { SensitiveNotice } from './ui';

/** Records the supplier invoice of a received purchase, with its file (sensitive). */
export function SupplierInvoiceModal({
  purchase,
  onClose,
}: {
  purchase: Purchase;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [reference, setReference] = useState('');
  const [date, setDate] = useState(today());
  const [file, setFile] = useState<File | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: async () => {
      const owner = financeArn(purchase.site_id, 'purchase', purchase.id);
      const stored = file ? await uploadFile(file, { owner, purpose: 'supplier_invoice' }) : null;
      return attachPurchaseInvoice(purchase.id, {
        file_id: stored?.id,
        reference: reference.trim(),
        date,
      });
    },
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
      toast.success(t('finance.purchases.invoiceAttached'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);

  function submit() {
    const found: Record<string, string> = {};
    if (!reference.trim()) found.reference = 'required';
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) found.date = 'datetime';
    setErrors(found);
    if (Object.keys(found).length === 0) save.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.purchases.attachInvoice')}
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('finance.purchases.attachInvoice')}
    >
      <SensitiveNotice />
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('finance.purchases.invoiceRef')}
          isRequired
          maxLength={100}
          value={reference}
          onChange={setReference}
          error={all.reference}
        />
        <DateField
          label={t('finance.purchases.invoiceDate')}
          isRequired
          value={date}
          onChange={setDate}
          error={all.date}
        />
      </div>
      <FileUpload
        label={t('finance.purchases.invoiceFile')}
        value={file}
        onChange={setFile}
        accept={['application/pdf', 'image/*']}
      />
    </FormModal>
  );
}
