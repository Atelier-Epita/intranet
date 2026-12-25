import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { receivePurchase } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { StatusBadge } from '../../components/StatusBadge';
import { formatQuantity, quantityToInput } from '../../lib/money';
import { receiptLines, remainingMilli } from './purchaseForm';
import { useStoreDoc } from './useStoreDoc';

/** Records a (partial) delivery: one quantity per awaited line, prefilled with the remainder. */
export function PurchaseReceiveModal({
  purchase,
  onClose,
}: {
  purchase: Purchase;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const store = useStoreDoc('purchases');
  const awaited = purchase.lines.filter((l) => l.id && remainingMilli(l) > 0);
  const [values, setValues] = useState<Record<string, string>>(() =>
    Object.fromEntries(awaited.map((l) => [l.id, quantityToInput(remainingMilli(l), lang)])),
  );
  const { errors, modal } = useFormSave({
    validate: () => {
      const { lines, errors } = receiptLines(purchase.lines, values);
      return { input: lines, errors };
    },
    save: (lines) => receivePurchase(purchase.id, lines),
    success: t('finance.purchases.receiptRecorded'),
    onSaved: (saved) => {
      void store(saved);
      onClose();
    },
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.purchases.receive')}
      description={t('finance.purchases.receiveHelp')}
      size="lg"
      submitLabel={t('finance.purchases.confirmReceipt')}
    >
      <ul className="flex flex-col gap-3">
        {awaited.map((l) => {
          const lid = l.id ?? '';
          const range = t('finance.purchases.receiveRange', {
            max: formatQuantity(remainingMilli(l), lang),
          });
          return (
            <li
              key={lid}
              className="bg-secondary ring-secondary grid gap-3 rounded-xl p-3 ring-1 @md:grid-cols-[1fr_12rem] @md:items-start"
            >
              <div className="flex min-w-0 flex-col gap-1 text-sm">
                <span className="text-primary flex flex-wrap items-center gap-2 font-medium">
                  {l.description}
                  {l.item_id && (
                    <StatusBadge tone="brand">{t('finance.purchases.stocked')}</StatusBadge>
                  )}
                </span>
                <span className="text-tertiary">
                  {t('finance.purchases.ordered')} : {formatQuantity(l.quantity, lang)} {l.unit} ·{' '}
                  {t('finance.purchases.alreadyReceived')} :{' '}
                  {formatQuantity(l.received_milli ?? 0, lang)}
                </span>
              </div>
              <TextInput
                label={t('finance.purchases.receivedFor', { name: l.description })}
                inputMode="decimal"
                value={values[lid] ?? ''}
                onChange={(q) => setValues({ ...values, [lid]: q })}
                error={errors[lid] ? 'invalid' : undefined}
                hint={range}
              />
              {errors[lid] && (
                <p role="alert" className="text-error-primary text-sm @md:col-span-2">
                  {range}
                </p>
              )}
            </li>
          );
        })}
      </ul>
      {errors.lines && (
        <p className="text-error-primary text-sm" role="alert">
          {t('finance.purchases.receiveNothing')}
        </p>
      )}
    </FormModal>
  );
}
