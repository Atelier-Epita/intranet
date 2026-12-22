import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { createOrder, getOrder, updateOrder } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { Permissions as P } from '../../lib/permissions';
import { SiteField, useSiteName } from '../common/SiteField';
import { PartyPicker } from '../finance/pickers';
import { salesKeys } from './access';
import { OrderLines } from './OrderLines';
import { OrderPromotions } from './OrderPromotions';
import { orderFieldErrors, orderInput, orderValues } from './orderForm';

interface OrderFormModalProps {
  /** Order to edit; undefined to create one. */
  id?: string;
  /** Called on close; `created` is the ID of a newly created order. */
  onClose: (created?: string) => void;
}

/** Creation, edition or amendment of an order. */
export function OrderFormModal({ id, onClose }: OrderFormModalProps) {
  const { t } = useTranslation();
  return (
    <LoadedForm
      id={id}
      queryKey={salesKeys.order}
      load={getOrder}
      onClose={onClose}
      title={t('sales.open')}
      size="xl"
      lines={6}
    >
      {(order) => <OrderForm order={order} onClose={onClose} />}
    </LoadedForm>
  );
}

function OrderForm({ order, onClose }: { order?: Order; onClose: (created?: string) => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const siteName = useSiteName();
  const amend = order !== undefined && order.status !== 'draft';
  const [v, set] = useFormValues(() => orderValues(order, i18n.language));
  const form = useFormSave({
    validate: () => orderInput(v, { amend }),
    save: async (input) => {
      const saved = await (order ? updateOrder(order.id, input) : createOrder(input));
      client.setQueryData(salesKeys.order(saved.id), saved);
      return saved;
    },
    invalidate: [salesKeys.orders()],
    onSaved: (saved) => onClose(order ? undefined : saved.id),
  });
  const all = orderFieldErrors(form.errors);
  const field = bindFields(v, set, all);

  return (
    <FormModal
      variant="slideout"
      onClose={onClose}
      title={order ? order.number : t('sales.orders.new')}
      description={amend ? t('sales.orders.amendHint') : undefined}
      size="xl"
      {...form.modal}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        {order ? (
          <TextInput
            label={t('sales.orders.fields.site')}
            isDisabled
            value={siteName(order.site_id)}
            onChange={() => {}}
          />
        ) : (
          <SiteField
            defaultToMember
            isRequired
            {...field('site_id')}
            label={t('sales.orders.fields.site')}
          />
        )}
        {can(P.customerRead) ? (
          <PartyPicker
            party="customers"
            label={t('sales.orders.fields.customer')}
            hint={t('sales.orders.customerHint')}
            {...field('customer_id')}
          />
        ) : (
          <p className="self-end text-sm text-tertiary">{t('sales.orders.noCustomerRight')}</p>
        )}
        <TextInput label={t('sales.orders.fields.subject')} maxLength={300} {...field('subject')} />
        <DateField label={t('sales.orders.fields.delivery_date')} {...field('delivery_date')} />
      </div>
      <OrderLines lines={v.lines} errors={all} onChange={(lines) => set({ lines })} />
      <OrderPromotions
        promotions={v.promotions}
        lines={v.lines}
        error={all.promotions}
        onChange={(promotions) => set({ promotions })}
      />
      <TextAreaField
        label={t('sales.orders.fields.notes')}
        rows={3}
        maxLength={2000}
        {...field('notes')}
      />
      {amend && (
        <TextAreaField
          label={t('sales.orders.fields.reason')}
          isRequired
          rows={2}
          maxLength={2000}
          hint={t('sales.orders.reasonHint')}
          {...field('reason')}
        />
      )}
    </FormModal>
  );
}
