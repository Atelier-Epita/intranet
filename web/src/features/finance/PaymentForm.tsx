import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { recordPayment } from '../../api/financeOps';
import {
  type Allocation,
  type AllocationKind,
  PAYMENT_METHODS,
  type PaymentMethod,
} from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Field } from '../../components/Field';
import { serverFieldErrors } from '../../lib/forms';
import { centsToInput } from '../../lib/money';
import { DocumentChoice } from './DocumentChoice';
import {
  allocationRow,
  type PaymentValues,
  paymentInput,
  paymentValues,
  withSingleAllocation,
} from './paymentForm';

export interface PaymentFormProps {
  site: string;
  /** Document settled by the payment (single allocation, kind fixed). */
  allocation?: Allocation;
  incoming?: boolean;
  method?: PaymentMethod;
  /** Several allocations (SumUp payouts, grouped transfers). */
  grouped?: boolean;
  onDone?: () => void;
}

const KINDS: AllocationKind[] = ['invoice', 'purchase', 'expense'];

/** Manual payment entry: settles documents and posts the bank entry (sensitive). */
export function PaymentForm({
  site,
  allocation,
  incoming,
  method,
  grouped,
  onDone,
}: PaymentFormProps) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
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
      onDone?.();
      setV(paymentValues({ incoming, method }, lang));
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const values = allocation ? withSingleAllocation(v, lang) : v;
    const { input, errors: found } = paymentInput(site, values);
    setErrors(found);
    if (input) save.mutate(input);
  }

  const fixed = Boolean(allocation);
  return (
    <form noValidate onSubmit={submit} className="section">
      <div className="form-grid">
        <Field name="date" label={t('finance.fields.date')} error={errors.date} required>
          {(a11y) => (
            <input
              {...a11y}
              type="date"
              className="input"
              value={v.date}
              onChange={(e) => set({ date: e.target.value })}
            />
          )}
        </Field>
        <Field name="method" label={t('finance.payments.method')}>
          {(a11y) => (
            <select
              {...a11y}
              className="input"
              value={v.method}
              onChange={(e) => set({ method: e.target.value as PaymentMethod })}
            >
              {PAYMENT_METHODS.map((m) => (
                <option key={m} value={m}>
                  {t(`finance.payments.methods.${m}`)}
                </option>
              ))}
            </select>
          )}
        </Field>
        <Field
          name="amount"
          label={t('finance.payments.amount')}
          hint={t('finance.payments.amountHint')}
          error={errors.amount_cents}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              inputMode="decimal"
              value={v.amount}
              onChange={(e) => set({ amount: e.target.value })}
            />
          )}
        </Field>
        {v.incoming && (
          <Field name="fees" label={t('finance.payments.fees')} error={errors.fees_cents}>
            {(a11y) => (
              <input
                {...a11y}
                className="input"
                inputMode="decimal"
                value={v.fees}
                onChange={(e) => set({ fees: e.target.value })}
              />
            )}
          </Field>
        )}
        <Field name="reference" label={t('finance.payments.reference')}>
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={200}
              value={v.reference}
              onChange={(e) => set({ reference: e.target.value })}
            />
          )}
        </Field>
        {!fixed && (
          <label className="choice">
            <input
              type="checkbox"
              checked={v.incoming}
              onChange={(e) => set({ incoming: e.target.checked })}
            />
            {t('finance.payments.incoming')}
          </label>
        )}
      </div>
      {!fixed && (
        <fieldset>
          <legend>{t('finance.payments.allocations')}</legend>
          {errors.allocations && (
            <p className="field-error">
              {t(`validation.${errors.allocations}` as 'validation.invalid', {
                defaultValue: t('validation.invalid'),
              })}
            </p>
          )}
          {v.allocations.map((a, i) => (
            <div key={a.key} className="toolbar">
              <Field name={`kind-${i}`} label={t('finance.payments.docKind')}>
                {(a11y) => (
                  <select
                    {...a11y}
                    className="input"
                    value={a.kind}
                    onChange={(e) =>
                      setAlloc(a.key, { kind: e.target.value as AllocationKind, id: '' })
                    }
                  >
                    {KINDS.map((k) => (
                      <option key={k} value={k}>
                        {t(`finance.payments.kinds.${k}`)}
                      </option>
                    ))}
                  </select>
                )}
              </Field>
              <Field
                name={`doc-${i}`}
                label={t('finance.payments.document')}
                error={errors[`allocations[${i}].id`]}
              >
                {(a11y) => (
                  <DocumentChoice
                    {...a11y}
                    kind={a.kind}
                    site={site}
                    value={a.id}
                    onChange={(id, c) =>
                      setAlloc(a.key, {
                        id,
                        amount: a.amount || (c ? centsToInput(c.due_cents, lang) : ''),
                      })
                    }
                  />
                )}
              </Field>
              <Field
                name={`amount-${i}`}
                label={t('finance.payments.allocated')}
                error={errors[`allocations[${i}].amount_cents`]}
              >
                {(a11y) => (
                  <input
                    {...a11y}
                    className="input"
                    inputMode="decimal"
                    value={a.amount}
                    onChange={(e) => setAlloc(a.key, { amount: e.target.value })}
                  />
                )}
              </Field>
              {v.allocations.length > 1 && (
                <button
                  type="button"
                  className="button button-small"
                  aria-label={t('finance.payments.removeAllocation', { n: i + 1 })}
                  onClick={() => set({ allocations: v.allocations.filter((x) => x.key !== a.key) })}
                >
                  ×
                </button>
              )}
            </div>
          ))}
          {grouped && (
            <button
              type="button"
              className="button"
              onClick={() =>
                set({ allocations: [...v.allocations, allocationRow(undefined, lang)] })
              }
            >
              {t('finance.payments.addAllocation')}
            </button>
          )}
        </fieldset>
      )}
      {fixed && errors.allocations && (
        <p className="field-error">{t('validation.allocation_sum')}</p>
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      {save.isSuccess && (
        <p role="status" className="success">
          {t('finance.payments.recorded')}
        </p>
      )}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={save.isPending}>
          {t('finance.payments.record')}
        </button>
        {onDone && (
          <button type="button" className="button" onClick={onDone}>
            {t('confirm.cancel')}
          </button>
        )}
      </div>
    </form>
  );
}
