import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { receivePurchase } from '../../api/financeOps';
import type { Purchase, PurchaseLine, ReceiveLine } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { formatQuantity, parseQuantity, quantityToInput } from '../../lib/money';
import { financeKeys } from './queries';

/** Quantity of a line still awaited (milli-units). */
export function remainingMilli(l: PurchaseLine): number {
  return Math.max(0, l.quantity - (l.received_milli ?? 0));
}

/**
 * Validates the typed quantities (keyed by line ID) against the remaining quantities; lines left
 * at zero are skipped.
 */
export function receiptLines(
  lines: readonly PurchaseLine[],
  values: Record<string, string>,
): { lines: ReceiveLine[]; errors: Record<string, string> } {
  const out: ReceiveLine[] = [];
  const errors: Record<string, string> = {};
  for (const l of lines) {
    if (!l.id || remainingMilli(l) === 0) continue;
    const raw = (values[l.id] ?? '').trim();
    const q = raw === '' ? 0 : parseQuantity(raw);
    if (q === undefined || q > remainingMilli(l)) errors[l.id] = 'range';
    else if (q > 0) out.push({ line_id: l.id, quantity_milli: q });
  }
  if (out.length === 0 && Object.keys(errors).length === 0) errors.lines = 'required';
  return { lines: out, errors };
}

/** Records a (partial) delivery: one quantity per awaited line, prefilled with the remainder. */
export function PurchaseReceiveForm({
  purchase,
  onDone,
}: {
  purchase: Purchase;
  onDone: () => void;
}) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const client = useQueryClient();
  const id = useId();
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
      onDone();
    },
  });

  function submit(e: FormEvent) {
    e.preventDefault();
    const r = receiptLines(purchase.lines, values);
    setErrors(r.errors);
    if (Object.keys(r.errors).length === 0) save.mutate(r.lines);
  }

  return (
    <form noValidate onSubmit={submit} className="section" aria-labelledby={`${id}-title`}>
      <h3 id={`${id}-title`}>{t('finance.purchases.receive')}</h3>
      <p className="muted">{t('finance.purchases.receiveHelp')}</p>
      <table className="table">
        <thead>
          <tr>
            <th scope="col">{t('finance.lines.description')}</th>
            <th scope="col">{t('finance.purchases.ordered')}</th>
            <th scope="col">{t('finance.purchases.alreadyReceived')}</th>
            <th scope="col">{t('finance.purchases.receivedNow')}</th>
          </tr>
        </thead>
        <tbody>
          {awaited.map((l) => {
            const lid = l.id ?? '';
            const err = errors[lid];
            return (
              <tr key={lid}>
                <td>
                  {l.description}
                  {l.item_id && <span className="muted"> ({t('finance.purchases.stocked')})</span>}
                </td>
                <td>
                  {formatQuantity(l.quantity, lang)} {l.unit}
                </td>
                <td>{formatQuantity(l.received_milli ?? 0, lang)}</td>
                <td>
                  <input
                    className="input"
                    inputMode="decimal"
                    aria-label={t('finance.purchases.receivedFor', { name: l.description })}
                    aria-invalid={err ? true : undefined}
                    value={values[lid] ?? ''}
                    onChange={(e) => setValues({ ...values, [lid]: e.target.value })}
                  />
                  {err && (
                    <span className="field-error" role="alert">
                      {t('finance.purchases.receiveRange', {
                        max: formatQuantity(remainingMilli(l), lang),
                      })}
                    </span>
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {errors.lines && (
        <p className="field-error" role="alert">
          {t('finance.purchases.receiveNothing')}
        </p>
      )}
      {save.isError && <ProblemAlert error={save.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={save.isPending}>
          {t('finance.purchases.confirmReceipt')}
        </button>
        <button type="button" className="button" onClick={onDone}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
