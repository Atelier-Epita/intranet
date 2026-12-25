import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { financeArn } from '../../api/finance';
import { attachPurchaseInvoice } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { DateField } from '../../components/form/DateField';
import { FileUpload } from '../../components/form/FileUpload';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { isIsoDay } from '../../lib/dates';
import { today } from './queries';
import { useStoreDoc } from './useStoreDoc';

/** Records the supplier invoice of a received purchase, with its file. */
export function SupplierInvoiceModal({
  purchase,
  onClose,
}: {
  purchase: Purchase;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const store = useStoreDoc('purchases');
  const [reference, setReference] = useState('');
  const [date, setDate] = useState(today());
  const [file, setFile] = useState<File | null>(null);
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { reference: reference.trim(), date },
      errors: {
        reference: reference.trim() ? undefined : 'required',
        date: isIsoDay(date) ? undefined : 'datetime',
      },
    }),
    save: async (input) => {
      const owner = financeArn(purchase.site_id, 'purchase', purchase.id);
      const stored = file ? await uploadFile(file, { owner, purpose: 'supplier_invoice' }) : null;
      return attachPurchaseInvoice(purchase.id, { file_id: stored?.id, ...input });
    },
    success: t('finance.purchases.invoiceAttached'),
    onSaved: (saved) => {
      void store(saved);
      onClose();
    },
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.purchases.attachInvoice')}
      submitLabel={t('finance.purchases.attachInvoice')}
    >
      <div className="grid gap-4 @md:grid-cols-2">
        <TextInput
          label={t('finance.purchases.invoiceRef')}
          isRequired
          maxLength={100}
          value={reference}
          onChange={setReference}
          error={errors.reference}
        />
        <DateField
          label={t('finance.purchases.invoiceDate')}
          isRequired
          value={date}
          onChange={setDate}
          error={errors.date}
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
