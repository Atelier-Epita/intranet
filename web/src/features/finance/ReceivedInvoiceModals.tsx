import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  type AnswerReason,
  answerReceivedInvoice,
  attachReceivedInvoice,
  DISPUTE_REASONS,
  REFUSAL_REASONS,
  type ReceivedAnswer,
  type ReceivedInvoice,
} from '../../api/eInvoicing';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { PurchasePicker } from './pickers';
import { Callout } from './ui';
import { useStoreDoc } from './useStoreDoc';

interface ModalProps {
  received: ReceivedInvoice;
  onClose: () => void;
}

/** Dispute or refusal of a received invoice, with its reason. */
export function AnswerModal({
  received,
  status,
  onClose,
}: ModalProps & { status: 'disputed' | 'refused' }) {
  const { t } = useTranslation();
  const store = useStoreDoc('received-invoices');
  const [reason, setReason] = useState<AnswerReason | ''>('');
  const [message, setMessage] = useState('');
  const refusal = status === 'refused';
  const { errors, modal } = useFormSave<ReceivedAnswer, ReceivedInvoice>({
    validate: () => ({
      input: { status, reason: reason || undefined, message: message.trim() || undefined },
      errors: {
        reason: reason ? undefined : 'required',
        message: reason === 'AUTRE' && !message.trim() ? 'required' : undefined,
      },
    }),
    save: (input) => answerReceivedInvoice(received.id, input),
    success: t('finance.received.answered'),
    onSaved: (saved) => {
      void store(saved);
      onClose();
    },
  });
  const title = t(refusal ? 'finance.received.refuse' : 'finance.received.dispute');
  return (
    <FormModal {...modal} onClose={onClose} title={title} submitLabel={title}>
      <Callout>
        {t(refusal ? 'finance.received.refuseWarning' : 'finance.received.disputeHelp')}
      </Callout>
      <SelectField
        label={t('finance.received.reason')}
        isRequired
        value={reason}
        onChange={(v) => setReason(v as AnswerReason)}
        error={errors.reason}
        options={(refusal ? REFUSAL_REASONS : DISPUTE_REASONS).map((id) => ({
          id,
          label: t(`finance.eInvoicing.reasons.${id}`),
        }))}
      />
      <TextAreaField
        label={t('finance.received.message')}
        rows={3}
        maxLength={500}
        value={message}
        onChange={setMessage}
        error={errors.message}
      />
    </FormModal>
  );
}

/** Makes a received invoice the supplier invoice of a purchase. */
export function AttachPurchaseModal({ received, onClose }: ModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const store = useStoreDoc('received-invoices');
  const [purchase, setPurchase] = useState('');
  const { errors, modal } = useFormSave<string, ReceivedInvoice>({
    validate: () => ({
      input: purchase,
      errors: { purchase_id: purchase ? undefined : 'required' },
    }),
    save: (id) => attachReceivedInvoice(received.id, id),
    success: t('finance.purchases.invoiceAttached'),
    onSaved: (saved) => {
      void store(saved);
      void client.invalidateQueries({ queryKey: ['finance', 'purchases'] });
      onClose();
    },
  });
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.received.attach')}
      submitLabel={t('finance.received.attach')}
    >
      <Callout>{t('finance.received.attachHelp')}</Callout>
      <PurchasePicker
        label={t('finance.received.purchase')}
        isRequired
        value={purchase}
        onChange={setPurchase}
        error={errors.purchase_id}
      />
    </FormModal>
  );
}
