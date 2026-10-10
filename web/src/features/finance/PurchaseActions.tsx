import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { CheckCircle, Edit01, PackageCheck, ShoppingCart01, XCircle } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { movePurchase, type PurchaseAction } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { capable, paymentAccess } from './access';
import { useActionModal, useEditorModal } from './overlays';
import { financeKeys } from './queries';
import { ActionRow } from './ui';
import { useActionDialog } from './useActionDialog';

/** Workflow actions of a purchase allowed to the caller (server capabilities first). */
export function usePurchaseRights(purchase: Purchase) {
  const { me, can } = useSession();
  const approver = can(Permissions.purchaseApprove);
  const actor = purchase.requested_by === me.id || approver;
  const s = purchase.status;
  const may = (action: string, fallback: boolean) => capable(purchase, action, fallback);
  const due = (purchase.totals?.gross_cents ?? 0) - (purchase.paid_cents ?? 0);
  return {
    edit: may('edit', s === 'requested' && actor),
    decide: may('approve', s === 'requested' && approver),
    order: may('order', s === 'approved' && actor),
    receive: may(
      'receive',
      (s === 'approved' || s === 'ordered' || s === 'partially_received') && actor,
    ),
    cancel: may('cancel', (s === 'requested' || s === 'approved' || s === 'ordered') && actor),
    attachInvoice: may('attach_invoice', s === 'received' && approver),
    pay: may('record_payment', s === 'invoiced' && paymentAccess(can).record && due > 0),
    due,
  };
}

export interface PurchaseActionsProps {
  purchase: Purchase;
  rights: ReturnType<typeof usePurchaseRights>;
}

/** Buttons of the purchase slide-out; forms open in modals, simple moves are confirmed. */
export function PurchaseActions({ purchase, rights }: PurchaseActionsProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const dialog = useActionDialog();
  const editor = useEditorModal('purchase-edit');
  const decision = useActionModal('purchase-decision');
  const receive = useActionModal('purchase-receive');
  const invoice = useActionModal('purchase-invoice');
  const pay = useActionModal('purchase-payment');

  function move(action: PurchaseAction, title: string, label: string, success: string) {
    const destructive = action === 'cancel';
    dialog.ask({
      title,
      confirmLabel: label,
      destructive,
      sensitive: true,
      success,
      run: async () => {
        const p = await movePurchase(purchase.id, action);
        client.setQueryData(financeKeys.detail('purchases', p.id), p);
        await client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
      },
    });
  }

  return (
    <>
      <ActionRow>
        {rights.decide && (
          <Button size="sm" iconLeading={CheckCircle} onPress={() => decision.open()}>
            {t('finance.purchases.decision')}
          </Button>
        )}
        {rights.order && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={ShoppingCart01}
            onPress={() =>
              move(
                'order',
                t('finance.purchases.orderConfirm'),
                t('finance.purchases.order'),
                t('finance.purchases.orderedToast'),
              )
            }
          >
            {t('finance.purchases.order')}
          </Button>
        )}
        {rights.receive && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={PackageCheck}
            onPress={() => receive.open()}
          >
            {t('finance.purchases.receive')}
          </Button>
        )}
        {rights.attachInvoice && (
          <Button color="secondary" size="sm" onPress={() => invoice.open()}>
            {t('finance.purchases.attachInvoice')}
          </Button>
        )}
        {rights.pay && (
          <Button color="secondary" size="sm" onPress={() => pay.open()}>
            {t('finance.purchases.pay')}
          </Button>
        )}
        {rights.edit && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => editor.open({ doc: purchase.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        {rights.cancel && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={XCircle}
            onPress={() =>
              move(
                'cancel',
                t('finance.purchases.cancelConfirm'),
                t('finance.purchases.cancel'),
                t('finance.purchases.cancelledToast'),
              )
            }
          >
            {t('finance.purchases.cancel')}
          </Button>
        )}
      </ActionRow>
      {dialog.element}
    </>
  );
}
