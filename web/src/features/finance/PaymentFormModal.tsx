import { Button } from '@ui/base/buttons/button';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { Plus, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { recordPayment } from '../../api/financeOps';
import {
  type Allocation,
  type AllocationKind,
  PAYMENT_METHODS,
  type PaymentMethod,
} from '../../api/financeOpsTypes';
import { DateField } from '../../components/form/DateField';
import { useErrorMessage } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { CheckboxField, SelectField, TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { centsToInput } from '../../lib/money';
import { DocumentChoice } from './DocumentChoice';
import {
  allocationRow,
  type PaymentValues,
  paymentInput,
  paymentValues,
  withSingleAllocation,
} from './paymentForm';
import { financeKeys } from './queries';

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

/** Manual payment entry: settles documents and posts the bank entry. */
export function PaymentFormModal(props: PaymentFormModalProps) {
  const { site, allocation, incoming, method, grouped, onClose } = props;
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const message = useErrorMessage();
  const [v, set] = useFormValues(() => paymentValues({ allocation, incoming, method }, lang));
  const setAlloc = (key: string, patch: Partial<PaymentValues['allocations'][number]>) =>
    set({ allocations: v.allocations.map((a) => (a.key === key ? { ...a, ...patch } : a)) });
  const { errors, modal } = useFormSave({
    validate: () => paymentInput(site, allocation ? withSingleAllocation(v, lang) : v),
    save: recordPayment,
    invalidate: [financeKeys.all],
    success: t('finance.payments.recorded'),
    onSaved: onClose,
  });
  const field = bindFields(v, set, errors);

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={props.title ?? t('finance.payments.record')}
      description={props.description}
      size={allocation ? 'md' : 'lg'}
      submitLabel={t('finance.payments.record')}
    >
      <div className="grid @md:grid-cols-2 gap-4">
        <DateField label={t('finance.fields.date')} isRequired {...field('date')} />
        <SelectField
          label={t('finance.payments.method')}
          {...field('method')}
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
          {...field('amount', 'amount_cents')}
        />
        {v.incoming && (
          <TextInput
            label={t('finance.payments.fees')}
            inputMode="decimal"
            {...field('fees', 'fees_cents')}
          />
        )}
        <TextInput
          label={t('finance.payments.reference')}
          maxLength={200}
          {...field('reference')}
        />
      </div>
      {!allocation && (
        <>
          <CheckboxField
            label={t('finance.payments.incoming')}
            checked={v.incoming}
            onChange={(on) => set({ incoming: on })}
          />
          <fieldset className="m-0 flex min-w-0 flex-col gap-3 border-0 p-0">
            <legend className="mb-2 font-semibold text-md text-primary">
              {t('finance.payments.allocations')}
            </legend>
            {errors.allocations && (
              <p role="alert" className="text-error-primary text-sm">
                {message(errors.allocations)}
              </p>
            )}
            {v.allocations.map((a, i) => (
              <div
                key={a.key}
                className="grid @xl:grid-cols-[10rem_1fr_9rem_auto] @md:items-end gap-3 rounded-xl bg-secondary p-3 ring-1 ring-secondary"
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
                  error={errors[`allocations[${i}].id`]}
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
                  error={errors[`allocations[${i}].amount_cents`]}
                />
                {v.allocations.length > 1 ? (
                  <ButtonUtility
                    color="tertiary"
                    size="xs"
                    icon={Trash01}
                    tooltip={t('finance.payments.removeAllocation', { n: i + 1 })}
                    aria-label={t('finance.payments.removeAllocation', { n: i + 1 })}
                    onPress={() =>
                      set({ allocations: v.allocations.filter((x) => x.key !== a.key) })
                    }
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
        </>
      )}
      {allocation && errors.allocations && (
        <p role="alert" className="text-error-primary text-sm">
          {t('validation.allocation_sum')}
        </p>
      )}
    </FormModal>
  );
}
