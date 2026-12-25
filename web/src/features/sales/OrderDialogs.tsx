import { useTranslation } from 'react-i18next';
import { createOrderInvoice, receiveOrderLine } from '../../api/sales';
import { INVOICE_MODES, type Order } from '../../api/salesTypes';
import { DateField } from '../../components/form/DateField';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { Callout } from '../finance/ui';
import { type InvoiceValues, invoiceRequest } from './invoiceForm';

interface DialogProps {
  order: Order;
  onClose: () => void;
  onDone: (order: Order) => void;
}

/** Quantity of each top-level line that is not billed yet. */
function billable(order: Order): Record<string, number> {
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
  const [v, set] = useFormValues<InvoiceValues>({
    mode: 'full',
    deposit: '30',
    quantities: {},
    service_date: '',
    notes: '',
  });
  const form = useFormSave({
    validate: () => invoiceRequest(v, left),
    save: (input) => createOrderInvoice(order.id, input),
    success: t('sales.orders.invoiceCreated'),
    onSaved: (saved) => {
      onDone(saved);
      onClose();
    },
  });
  const field = bindFields(v, set, form.errors);
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.orders.generateInvoice')}
      description={t('sales.orders.invoiceHint')}
      submitLabel={t('sales.orders.createInvoice')}
      {...form.modal}
    >
      {!order.customer_id && <Callout>{t('sales.orders.customerRequired')}</Callout>}
      <SelectField
        label={t('sales.orders.invoiceMode')}
        hint={t(`sales.orders.invoiceModeHints.${v.mode}`)}
        {...field('mode')}
        options={INVOICE_MODES.map((m) => ({ id: m, label: t(`sales.orders.invoiceModes.${m}`) }))}
      />
      {v.mode === 'deposit' && (
        <TextInput
          label={t('sales.orders.depositPercent')}
          isRequired
          inputMode="decimal"
          {...field('deposit', form.errors.deposit ? 'deposit' : 'deposit_bp')}
        />
      )}
      {v.mode === 'delivery' && (
        <fieldset className="flex flex-col gap-3">
          <legend className="text-secondary mb-1 text-sm font-medium">
            {t('sales.orders.deliveredQuantities')}
          </legend>
          {form.errors.quantities && (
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
                error={form.errors[`quantities.${l.id}`]}
                onChange={(q) => set({ quantities: { ...v.quantities, [l.id]: q } })}
              />
            ))}
        </fieldset>
      )}
      <DateField label={t('sales.orders.serviceDate')} {...field('service_date')} />
      <TextAreaField
        label={t('sales.orders.fields.notes')}
        rows={2}
        maxLength={2000}
        {...field('notes')}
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
  const [v, set] = useFormValues({
    received_quantity: String(line?.received_quantity ?? 0),
    notes: line?.receipt_notes ?? '',
  });
  const form = useFormSave({
    validate: () => {
      const n = Number(v.received_quantity.trim());
      return Number.isInteger(n) && n >= 0 && n <= 1_000_000
        ? { input: { received_quantity: n, notes: v.notes.trim(), file_ids: [] } }
        : { errors: { received_quantity: 'quantity_range' } };
    },
    save: (input) => receiveOrderLine(order.id, lineId, input),
    onSaved: (saved) => {
      onDone(saved);
      onClose();
    },
  });
  const field = bindFields(v, set, form.errors);
  return (
    <FormModal
      onClose={onClose}
      title={t('sales.orders.receiveLine', { name: line?.description ?? '' })}
      size="sm"
      {...form.modal}
    >
      <TextInput
        label={t('sales.orders.receivedQuantity', { total: line?.quantity ?? 0 })}
        isRequired
        inputMode="numeric"
        {...field('received_quantity')}
      />
      <TextAreaField
        label={t('sales.orders.receiptNotes')}
        rows={3}
        maxLength={2000}
        {...field('notes')}
      />
    </FormModal>
  );
}
