import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Plus, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { recordPayment } from '../../api/financeOps';
import {
  type Allocation,
  type AllocationKind,
  PAYMENT_METHODS,
  type PaymentMethod,
} from '../../api/financeOpsTypes';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors, useErrorMessage } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { centsToInput } from '../../lib/money';
import { DocumentChoice } from './DocumentChoice';
import {
  allocationRow,
  type PaymentValues,
  paymentInput,
  paymentValues,
  withSingleAllocation,
} from './paymentForm';
import { SensitiveNotice } from './ui';

export interface PaymentFormModalProps {
  site: string;
  /** Document settled by the payment (single allocation, kind fixed). */
  allocation?: Allocation;
  incoming?: boolean;
  method?: PaymentMethod;
  /** Several allocations (SumUp payouts, grouped transfers). */
  grouped?: boolean;
  title?: string;
  description?: string;
  onClose: () => void;
}

const KINDS: AllocationKind[] = ['invoice', 'purchase', 'expense'];

/** Manual payment entry: settles documents and posts the bank entry (sensitive). */
export function PaymentFormModal(props: PaymentFormModalProps) {
  const { site, allocation, incoming, method, grouped, onClose } = props;
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const message = useErrorMessage();
  const client = useQueryClient();
  const [v, setV] = useState<PaymentValues>(() =>
    paymentValues({ allocation, incoming, method }, lang),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const set = (patch: Partial<PaymentValues>) => setV((cur) => ({ ...cur, ...patch }));
  const setAlloc = (key: string, patch: Partial<PaymentValues['allocations'][number]>) =>
    set({ allocations: v.allocations.map((a) => (a.key === key ? { ...a, ...patch } : a)) });
  const save = useMutation({
    mutationFn: recordPayment,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: ['finance'] });
      toast.success(t('finance.payments.recorded'));
      onClose();
    },
  });
  const all = mergeFieldErrors(errors, save.error);
  const fixed = Boolean(allocation);

  function submit() {
    const values = allocation ? withSingleAllocation(v, lang) : v;
    const { input, errors: found } = paymentInput(site, values);
    setErrors(found);
    if (input) save.mutate(input);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(o) => !o && onClose()}
      title={props.title ?? t('finance.payments.record')}
      description={props.description}
      size={fixed ? 'md' : 'lg'}
      onSubmit={submit}
      isSubmitting={save.isPending}
      error={save.error}
      submitLabel={t('finance.payments.record')}
    >
      <SensitiveNotice />
      <div className="grid gap-4 sm:grid-cols-2">
        <DateField
          label={t('finance.fields.date')}
          isRequired
          value={v.date}
          onChange={(date) => set({ date })}
          error={all.date}
        />
        <SelectField
          label={t('finance.payments.method')}
          value={v.method}
          onChange={(m) => set({ method: m as PaymentMethod })}
          options={PAYMENT_METHODS.map((m) => ({
            id: m,
            label: t(`finance.payments.methods.${m}`),
          }))}
        />
        <TextInput
          label={t('finance.payments.amount')}
          hint={t('finance.payments.amountHint')}
          inputMode="decimal"
          isRequired
          value={v.amount}
          onChange={(amount) => set({ amount })}
          error={all.amount_cents}
        />
        {v.incoming && (
          <TextInput
            label={t('finance.payments.fees')}
            inputMode="decimal"
            value={v.fees}
            onChange={(fees) => set({ fees })}
            error={all.fees_cents}
          />
        )}
        <TextInput
          label={t('finance.payments.reference')}
          maxLength={200}
          value={v.reference}
          onChange={(reference) => set({ reference })}
        />
      </div>
      {!fixed && (
        <CheckboxField
          label={t('finance.payments.incoming')}
          checked={v.incoming}
          onChange={(on) => set({ incoming: on })}
        />
      )}
      {!fixed && (
        <fieldset className="m-0 flex min-w-0 flex-col gap-3 border-0 p-0">
          <legend className="mb-2 font-semibold text-md text-primary">
            {t('finance.payments.allocations')}
          </legend>
          {all.allocations && (
            <p role="alert" className="text-error-primary text-sm">
              {message(all.allocations)}
            </p>
          )}
          {v.allocations.map((a, i) => (
            <div
              key={a.key}
              className="grid gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary sm:grid-cols-[10rem_1fr_9rem_auto] sm:items-end"
            >
              <SelectField
                label={t('finance.payments.docKind')}
                value={a.kind}
                onChange={(k) => setAlloc(a.key, { kind: k as AllocationKind, id: '' })}
                options={KINDS.map((k) => ({ id: k, label: t(`finance.payments.kinds.${k}`) }))}
              />
              <DocumentChoice
                kind={a.kind}
                site={site}
                label={t('finance.payments.document')}
                value={a.id}
                error={all[`allocations[${i}].id`]}
                onChange={(id, c) =>
                  setAlloc(a.key, {
                    id,
                    amount: a.amount || (c ? centsToInput(c.due_cents, lang) : ''),
                  })
                }
              />
              <TextInput
                label={t('finance.payments.allocated')}
                inputMode="decimal"
                value={a.amount}
                onChange={(amount) => setAlloc(a.key, { amount })}
                error={all[`allocations[${i}].amount_cents`]}
              />
              {v.allocations.length > 1 ? (
                <ButtonUtility
                  color="tertiary"
                  size="xs"
                  icon={Trash01}
                  tooltip={t('finance.payments.removeAllocation', { n: i + 1 })}
                  aria-label={t('finance.payments.removeAllocation', { n: i + 1 })}
                  onPress={() => set({ allocations: v.allocations.filter((x) => x.key !== a.key) })}
                />
              ) : (
                <span />
              )}
            </div>
          ))}
          {grouped && (
            <div>
              <Button
                color="secondary"
                size="sm"
                iconLeading={Plus}
                onPress={() =>
                  set({ allocations: [...v.allocations, allocationRow(undefined, lang)] })
                }
              >
                {t('finance.payments.addAllocation')}
              </Button>
            </div>
          )}
        </fieldset>
      )}
      {fixed && all.allocations && (
        <p role="alert" className="text-error-primary text-sm">
          {t('validation.allocation_sum')}
        </p>
      )}
    </FormModal>
  );
}
