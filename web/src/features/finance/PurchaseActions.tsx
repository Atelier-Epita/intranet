import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { financeArn } from '../../api/finance';
import { movePurchase, type PurchaseAction } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { formatQuantity } from '../../lib/money';
import { Permissions } from '../../lib/permissions';
import { paymentAccess } from './access';
import { SensitiveHint } from './common';
import { FileLink } from './FileLink';
import { PaymentForm } from './PaymentForm';
import { financeKeys } from './queries';
import { SupplierInvoiceForm } from './SupplierInvoiceForm';

/** Workflow actions of a purchase allowed to the caller. */
export function PurchaseActions({
  purchase,
  requester,
}: {
  purchase: Purchase;
  requester: boolean;
}) {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const id = useId();
  const [comment, setComment] = useState('');
  const [paying, setPaying] = useState(false);
  const move = useMutation({
    mutationFn: (action: PurchaseAction) =>
      movePurchase(purchase.id, action, comment.trim() || undefined),
    onSuccess: (p) => {
      client.setQueryData(financeKeys.detail('purchases', p.id), p);
      void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
    },
  });
  const approver = can(Permissions.purchaseApprove);
  const actor = requester || approver;
  const s = purchase.status;
  const due = (purchase.totals?.gross_cents ?? 0) - (purchase.paid_cents ?? 0);
  return (
    <div className="section">
      {s === 'demande' && approver && (
        <fieldset>
          <legend>{t('finance.purchases.decision')}</legend>
          <SensitiveHint />
          <label htmlFor={`${id}-comment`}>{t('finance.comment')}</label>
          <textarea
            id={`${id}-comment`}
            className="input"
            rows={2}
            maxLength={1000}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
          <div className="actions">
            <button
              type="button"
              className="button button-primary"
              disabled={move.isPending}
              onClick={() => move.mutate('approve')}
            >
              {t('finance.purchases.approve')}
            </button>
            <button
              type="button"
              className="button button-danger"
              disabled={move.isPending}
              onClick={() => move.mutate('refuse')}
            >
              {t('finance.purchases.refuse')}
            </button>
          </div>
        </fieldset>
      )}
      <div className="actions">
        {s === 'approuvee' && actor && (
          <button
            type="button"
            className="button"
            disabled={move.isPending}
            onClick={() => move.mutate('order')}
          >
            {t('finance.purchases.order')}
          </button>
        )}
        {(s === 'approuvee' || s === 'commandee') && actor && (
          <ConfirmAction
            label={t('finance.purchases.receive')}
            message={
              <>
                <p>{t('finance.purchases.receiveConfirm')}</p>
                <ul>
                  {purchase.lines.map((l, i) => (
                    <li key={l.id ?? i}>
                      {formatQuantity(l.quantity, i18n.language)} {l.unit} — {l.description}
                      {l.item_id && ` (${t('finance.purchases.stocked')})`}
                    </li>
                  ))}
                </ul>
              </>
            }
            onConfirm={() => move.mutateAsync('receive')}
          />
        )}
        {(s === 'demande' || s === 'approuvee' || s === 'commandee') && actor && (
          <ConfirmAction
            danger
            label={t('finance.purchases.cancel')}
            message={t('finance.purchases.cancelConfirm')}
            onConfirm={() => move.mutateAsync('cancel')}
          />
        )}
      </div>
      {move.isError && <ProblemAlert error={move.error} />}
      {purchase.supplier_invoice_ref && (
        <p>
          {t('finance.purchases.supplierInvoice')} : {purchase.supplier_invoice_ref}{' '}
          {purchase.supplier_invoice_file_id && (
            <FileLink
              id={purchase.supplier_invoice_file_id}
              label={t('finance.purchases.openFile')}
            />
          )}
        </p>
      )}
      {s === 'recue' && approver && (
        <SupplierInvoiceForm
          purchaseId={purchase.id}
          owner={financeArn(purchase.site_id, 'purchase', purchase.id)}
        />
      )}
      {s === 'facturee' && paymentAccess(can).record && due > 0 && (
        <>
          {!paying && (
            <button type="button" className="button" onClick={() => setPaying(true)}>
              {t('finance.purchases.pay')}
            </button>
          )}
          {paying && (
            <PaymentForm
              site={purchase.site_id}
              allocation={{ kind: 'purchase', id: purchase.id, amount_cents: due }}
              incoming={false}
              onDone={() => setPaying(false)}
            />
          )}
        </>
      )}
    </div>
  );
}
