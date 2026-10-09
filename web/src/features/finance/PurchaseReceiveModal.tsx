import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { receivePurchase } from '../../api/financeOps';
import type { Purchase, ReceiveLine } from '../../api/financeOpsTypes';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatQuantity, quantityToInput } from '../../lib/money';
import { receiptLines, remainingMilli } from './purchaseForm';
import { financeKeys } from './queries';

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
  const client = useQueryClient();
  const awaited = purchase.lines.filter((l) => l.id && remainingMilli(l) > 0);
  const [values, setValues] = useState<Record<string, string>>(() =>
    Object.fromEntries(awaited.map((l) => [l.id, quantityToInput(remainingMilli(l), lang)])),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const save = useMutation({
    mutationFn: (lines: ReceiveLine[]) => receivePurchase(purchase.id, lines),
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
      toast.success(t('finance.purchases.receiptRecorded'));
      onClose();
    },
  });

  function submit() {
    const r = receiptLines(purchase.lines, values);
    setErrors(r.errors);
    if (Object.keys(r.errors).length === 0) save.mutate(r.lines);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('finance.purchases.receive')}
      description={t('finance.purchases.receiveHelp')}
      size="lg"
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('finance.purchases.confirmReceipt')}
    >
      <ul className="flex flex-col gap-3">
        {awaited.map((l) => {
          const lid = l.id ?? '';
          return (
            <li
              key={lid}
              className="grid gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary sm:grid-cols-[1fr_12rem] sm:items-start"
            >
              <div className="flex min-w-0 flex-col gap-1 text-sm">
                <span className="flex flex-wrap items-center gap-2 font-medium text-primary">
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
                hint={t('finance.purchases.receiveRange', {
                  max: formatQuantity(remainingMilli(l), lang),
                })}
              />
              {errors[lid] && (
                <p role="alert" className="text-error-primary text-sm sm:col-span-2">
                  {t('finance.purchases.receiveRange', {
                    max: formatQuantity(remainingMilli(l), lang),
                  })}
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
