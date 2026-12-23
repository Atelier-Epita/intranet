import { useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getOrder } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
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
import { Callout } from '../finance/ui';
import { salesKeys } from './access';
import { OrderLines } from './OrderLines';
import { OrderPromotions } from './OrderPromotions';
import { orderFieldErrors, orderInput, orderValues } from './orderForm';
import { FileUploadError, newDraft, saveOrder } from './orderSave';

interface OrderFormModalProps {
  /** Order to edit; undefined to create one. */
  id?: string;
  /** Line opened first (its ID). */
  line?: string;
  /** Called on close; `created` is the ID of a newly created order. */
  onClose: (created?: string) => void;
}

/** Creation, edition or amendment of an order. */
export function OrderFormModal({ id, line, onClose }: OrderFormModalProps) {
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
      {(order) => <OrderForm order={order} line={line} onClose={onClose} />}
    </LoadedForm>
  );
}

interface OrderFormProps extends Pick<OrderFormModalProps, 'line' | 'onClose'> {
  order?: Order;
}

function OrderForm({ order, line, onClose }: OrderFormProps) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const siteName = useSiteName();
  const problem = useProblemMessage();
  const amend = order !== undefined && order.status !== 'draft';
  const [v, set] = useFormValues(() => orderValues(order, i18n.language));
  // Mutable on purpose: a second attempt goes on with what the first one stored.
  const [draft] = useState(() => newDraft(order));
  const [created, setCreated] = useState<Order>();
  const [sending, setSending] = useState<{ n: number; total: number }>();
  const close = () => onClose(created?.id);
  const form = useFormSave({
    validate: () => orderInput(v, { amend }),
    save: async () => {
      try {
        const saved = await saveOrder(v, {
          amend,
          draft,
          onCreated: (o) => {
            setCreated(o);
            void client.invalidateQueries({ queryKey: salesKeys.orders() });
          },
          onProgress: (n, total) => setSending({ n, total }),
        });
        client.setQueryData(salesKeys.order(saved.id), saved);
        return saved;
      } finally {
        setSending(undefined);
      }
    },
    invalidate: [salesKeys.orders()],
    onSaved: (saved) => onClose(order ? undefined : saved.id),
  });
  const { error, ...modal } = form.modal;
  const upload = error instanceof FileUploadError ? error : undefined;
  const all = orderFieldErrors(form.errors);
  const field = bindFields(v, set, all);

  return (
    <FormModal
      onClose={close}
      title={order ? order.number : t('sales.orders.new')}
      description={amend ? t('sales.orders.amendHint') : undefined}
      size="xl"
      {...modal}
      error={upload ? undefined : error}
      submitLabel={upload ? t('common.retry') : undefined}
    >
      <div className="grid @md:grid-cols-2 gap-4">
        {order || created ? (
          <TextInput
            label={t('sales.orders.fields.site')}
            isDisabled
            value={siteName(v.site_id)}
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
      <OrderLines
        lines={v.lines}
        errors={all}
        onChange={(lines) => set({ lines })}
        canAttach={can(P.salesOrderUpdate)}
        initial={v.lines.find((l) => l.id !== undefined && l.id === line)?.key}
      />
      <OrderPromotions
        promotions={v.promotions}
        lines={v.lines}
        errors={all}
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
      {sending && (
        <p role="status" className="text-sm text-tertiary">
          {t('sales.lines.sending', sending)}
        </p>
      )}
      {upload && !modal.isSubmitting && (
        <Callout tone="error">
          <div role="alert" className="flex flex-col gap-1">
            <p>
              {t(created ? 'sales.lines.uploadFailedDraft' : 'sales.lines.uploadFailed', {
                name: upload.fileName,
                number: created?.number,
              })}
            </p>
            <p>{problem(upload.cause)}</p>
          </div>
        </Callout>
      )}
      {created && error && !upload && (
        <Callout>{t('sales.lines.draftKept', { number: created.number })}</Callout>
      )}
    </FormModal>
  );
}
