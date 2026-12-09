import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createOrder, getOrder, updateOrder } from '../../api/sales';
import type { Order, OrderInput } from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { AppModal } from '../../components/overlay/AppModal';
import { toast } from '../../components/toast';
import { Permissions as P } from '../../lib/permissions';
import { PartyPicker } from '../finance/pickers';
import { SiteField, useSiteName } from '../finance/ui';
import { salesKeys } from './access';
import { OrderLines } from './OrderLines';
import { OrderPromotions } from './OrderPromotions';
import { type OrderValues, orderFieldErrors, orderInput, orderValues } from './orderForm';

interface OrderFormModalProps {
  /** Order to edit; undefined to create one. */
  id?: string;
  /** Called on close; `created` is the ID of a newly created order. */
  onClose: (created?: string) => void;
}

/** Creation, edition or amendment of an order. */
export function OrderFormModal({ id, onClose }: OrderFormModalProps) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.order(id ?? ''),
    queryFn: ({ signal }) => getOrder(id ?? '', signal),
    enabled: Boolean(id),
  });
  if (!id) return <OrderForm onClose={onClose} />;
  if (query.data) return <OrderForm order={query.data} onClose={onClose} />;
  return (
    <AppModal isOpen onOpenChange={(o) => !o && onClose()} title={t('sales.open')} size="xl">
      <QueryState query={query} lines={6}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

function OrderForm({ order, onClose }: { order?: Order; onClose: (created?: string) => void }) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const siteName = useSiteName();
  const amend = Boolean(order) && order?.status !== 'draft';
  const [v, setV] = useState<OrderValues>(() => orderValues(order, i18n.language));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<OrderValues>) => setV((cur) => ({ ...cur, ...patch }));
  const save = useMutation({
    mutationFn: (input: OrderInput) => (order ? updateOrder(order.id, input) : createOrder(input)),
    onSuccess: async (saved) => {
      client.setQueryData(salesKeys.order(saved.id), saved);
      await client.invalidateQueries({ queryKey: salesKeys.orders() });
      toast.success(t('common.saved'));
      onClose(order ? undefined : saved.id);
    },
  });
  const all = orderFieldErrors(mergeFieldErrors(errors, save.error));

  return (
    <FormModal
      isOpen
      variant="slideout"
      onOpenChange={(o) => !o && onClose()}
      title={order ? order.number : t('sales.orders.new')}
      description={amend ? t('sales.orders.amendHint') : undefined}
      size="xl"
      onSubmit={() => {
        const { input, errors: found } = orderInput(v, { amend });
        setErrors(found);
        if (input) save.mutate(input);
      }}
      isSubmitting={save.isPending}
      error={save.error}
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
            value={v.site_id}
            error={all.site_id}
            onChange={(site_id) => set({ site_id })}
            label={t('sales.orders.fields.site')}
          />
        )}
        {can(P.customerRead) ? (
          <PartyPicker
            party="customers"
            label={t('sales.orders.fields.customer')}
            value={v.customer_id}
            error={all.customer_id}
            hint={t('sales.orders.customerHint')}
            onChange={(customer_id) => set({ customer_id })}
          />
        ) : (
          <p className="self-end text-sm text-tertiary">{t('sales.orders.noCustomerRight')}</p>
        )}
        <TextInput
          label={t('sales.orders.fields.subject')}
          maxLength={300}
          value={v.subject}
          error={all.subject}
          onChange={(subject) => set({ subject })}
        />
        <DateField
          label={t('sales.orders.fields.delivery_date')}
          value={v.delivery_date}
          error={all.delivery_date}
          onChange={(delivery_date) => set({ delivery_date })}
        />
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
        value={v.notes}
        error={all.notes}
        onChange={(notes) => set({ notes })}
      />
      {amend && (
        <TextAreaField
          label={t('sales.orders.fields.reason')}
          isRequired
          rows={2}
          maxLength={2000}
          hint={t('sales.orders.reasonHint')}
          value={v.reason}
          error={all.reason}
          onChange={(reason) => set({ reason })}
        />
      )}
    </FormModal>
  );
}
