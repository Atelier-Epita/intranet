import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createOrderInvoice, receiveOrderLine } from '../../api/sales';
import { INVOICE_MODES, type Order } from '../../api/salesTypes';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { Callout } from '../finance/ui';
import { type InvoiceValues, invoiceRequest } from './orderForm';

interface DialogProps {
  order: Order;
  onClose: () => void;
  onDone: (order: Order) => void;
}

/** Quantity of each top-level line that is not billed yet. */
export function billable(order: Order): Record<string, number> {
  return Object.fromEntries(
    order.lines
      .filter((l) => !l.parent_line_id)
      .map((l) => [l.id, l.quantity - l.invoiced_quantity]),
  );
}

/** Generation of a draft invoice in finance: full, deposit or delivery. */
export function InvoiceDialog({ order, onClose, onDone }: DialogProps) {
  const { t } = useTranslation();
  const left = billable(order);
  const [v, setV] = useState<InvoiceValues>({
    mode: 'full',
    deposit: '30',
    quantities: {},
    service_date: '',
    notes: '',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const create = useMutation({
    mutationFn: (input: NonNullable<ReturnType<typeof invoiceRequest>['input']>) =>
      createOrderInvoice(order.id, input),
    onSuccess: (o) => {
      onDone(o);
      toast.success(t('sales.orders.invoiceCreated'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, create.error);
  const set = (patch: Partial<InvoiceValues>) => setV((cur) => ({ ...cur, ...patch }));
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('sales.orders.generateInvoice')}
      description={t('sales.orders.invoiceHint')}
      submitLabel={t('sales.orders.createInvoice')}
      onSubmit={() => {
        const { input, errors: found } = invoiceRequest(v, left);
        setErrors(found);
        if (input) create.mutate(input);
      }}
      isSubmitting={create.isPending}
      error={create.error}
    >
      {!order.customer_id && <Callout>{t('sales.orders.customerRequired')}</Callout>}
      <SelectField
        label={t('sales.orders.invoiceMode')}
        value={v.mode}
        hint={t(`sales.orders.invoiceModeHints.${v.mode}`)}
        onChange={(mode) => set({ mode: mode as InvoiceValues['mode'] })}
        options={INVOICE_MODES.map((m) => ({ id: m, label: t(`sales.orders.invoiceModes.${m}`) }))}
      />
      {v.mode === 'deposit' && (
        <TextInput
          label={t('sales.orders.depositPercent')}
          isRequired
          inputMode="decimal"
          value={v.deposit}
          error={all.deposit ?? all.deposit_bp}
          onChange={(deposit) => set({ deposit })}
        />
      )}
      {v.mode === 'delivery' && (
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 font-medium text-secondary text-sm">
            {t('sales.orders.deliveredQuantities')}
          </legend>
          {all.quantities && (
            <p className="text-error-primary text-sm">{t('sales.orders.pickQuantities')}</p>
          )}
          {order.lines
            .filter((l) => !l.parent_line_id && (left[l.id] ?? 0) > 0)
            .map((l) => (
              <TextInput
                key={l.id}
                label={t('sales.orders.billLine', { name: l.description, left: left[l.id] })}
                inputMode="numeric"
                value={v.quantities[l.id] ?? ''}
                error={all[`quantities.${l.id}`]}
                onChange={(q) => set({ quantities: { ...v.quantities, [l.id]: q } })}
              />
            ))}
        </fieldset>
      )}
      <DateField
        label={t('sales.orders.serviceDate')}
        value={v.service_date}
        error={all.service_date}
        onChange={(service_date) => set({ service_date })}
      />
      <TextAreaField
        label={t('sales.orders.fields.notes')}
        rows={2}
        maxLength={2000}
        value={v.notes}
        onChange={(notes) => set({ notes })}
      />
    </FormModal>
  );
}

/** Receipt of customer-supplied goods: quantity actually received and notes. */
export function ReceiptDialog({
  order,
  lineId,
  onClose,
  onDone,
}: DialogProps & { lineId: string }) {
  const { t } = useTranslation();
  const line = order.lines.find((l) => l.id === lineId);
  const [quantity, setQuantity] = useState(String(line?.received_quantity ?? 0));
  const [notes, setNotes] = useState(line?.receipt_notes ?? '');
  const [error, setError] = useState<string>();
  const save = useMutation({
    mutationFn: (received: number) =>
      receiveOrderLine(order.id, lineId, {
        received_quantity: received,
        notes: notes.trim(),
        file_ids: [],
      }),
    onSuccess: (o) => {
      onDone(o);
      toast.success(t('common.saved'));
      onClose();
    },
  });
  const all = mergeFieldErrors(error ? { received_quantity: error } : {}, save.error);
  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={t('sales.orders.receiveLine', { name: line?.description ?? '' })}
      size="sm"
      onSubmit={() => {
        const n = Number(quantity.trim());
        if (!Number.isInteger(n) || n < 0 || n > 1_000_000) setError('quantity_range');
        else {
          setError(undefined);
          save.mutate(n);
        }
      }}
      isSubmitting={save.isPending}
      error={save.error}
    >
      <TextInput
        label={t('sales.orders.receivedQuantity', { total: line?.quantity ?? 0 })}
        isRequired
        inputMode="numeric"
        value={quantity}
        error={all.received_quantity}
        onChange={setQuantity}
      />
      <TextAreaField
        label={t('sales.orders.receiptNotes')}
        rows={3}
        maxLength={2000}
        value={notes}
        onChange={setNotes}
      />
    </FormModal>
  );
}
