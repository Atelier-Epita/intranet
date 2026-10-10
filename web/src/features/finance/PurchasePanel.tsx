import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getPurchase, movePurchase } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { QueryState } from '../../app/QueryState';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { MemberName } from '../projects/MemberName';
import { DecisionModal } from './DecisionModal';
import { DocHeader } from './DocHeader';
import { LinesTable } from './LinesTable';
import { useActionModal, useFinancePanel } from './overlays';
import { PaymentFormModal } from './PaymentFormModal';
import { PurchaseActions, usePurchaseRights } from './PurchaseActions';
import { PurchaseReceiveModal } from './PurchaseReceiveModal';
import { PurchaseTimeline } from './PurchaseTimeline';
import { financeKeys } from './queries';
import { SupplierInvoiceModal } from './SupplierInvoiceModal';
import { TotalsView } from './TotalsView';
import { FileButton, FinanceStatus, PanelSection } from './ui';

/** Purchase slide-out (`?panel=purchase&id=…`): timeline, lines, totals and workflow actions. */
export function PurchasePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('purchase');
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: financeKeys.detail('purchases', id),
    queryFn: ({ signal }) => getPurchase(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const p = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={p?.title ?? t('finance.sections.purchases')}
      description={p && <FinanceStatus kind="purchase" status={p.status} />}
    >
      <QueryState query={query} lines={8}>
        {(purchase) => <PurchaseDetails purchase={purchase} />}
      </QueryState>
    </AppSlideout>
  );
}

function PurchaseDetails({ purchase }: { purchase: Purchase }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const rights = usePurchaseRights(purchase);
  const decision = useActionModal('purchase-decision');
  const receive = useActionModal('purchase-receive');
  const invoice = useActionModal('purchase-invoice');
  const pay = useActionModal('purchase-payment');
  const refresh = (p: Purchase) => {
    client.setQueryData(financeKeys.detail('purchases', p.id), p);
    void client.invalidateQueries({ queryKey: financeKeys.list('purchases') });
  };
  return (
    <div className="flex flex-col gap-6">
      <PurchaseActions purchase={purchase} rights={rights} />
      <DocHeader
        doc={purchase}
        extra={[
          {
            label: t('finance.purchases.requestedBy'),
            value: <MemberName id={purchase.requested_by} />,
          },
          purchase.approved_by && {
            label: t('finance.purchases.decidedBy'),
            value: <MemberName id={purchase.approved_by} />,
          },
          purchase.decision_comment && {
            label: t('finance.comment'),
            value: purchase.decision_comment,
          },
          purchase.justification && {
            label: t('finance.purchases.justification'),
            value: purchase.justification,
          },
          purchase.supplier_invoice_ref && {
            label: t('finance.purchases.supplierInvoice'),
            value: (
              <span className="flex flex-wrap items-center gap-2">
                {purchase.supplier_invoice_ref}
                {purchase.supplier_invoice_file_id && (
                  <FileButton
                    id={purchase.supplier_invoice_file_id}
                    label={t('finance.purchases.openFile')}
                  />
                )}
              </span>
            ),
          },
        ]}
      />
      <PanelSection title={t('finance.purchases.timeline')}>
        <PurchaseTimeline purchase={purchase} />
      </PanelSection>
      <LinesTable lines={purchase.lines} />
      <TotalsView totals={purchase.totals} title={t('finance.totals.saved')} />
      {rights.decide && decision.isOpen && (
        <DecisionModal
          title={t('finance.purchases.decision')}
          decide={async (action, comment) =>
            refresh(await movePurchase(purchase.id, action, comment))
          }
          onClose={decision.close}
        />
      )}
      {rights.receive && receive.isOpen && (
        <PurchaseReceiveModal purchase={purchase} onClose={receive.close} />
      )}
      {rights.attachInvoice && invoice.isOpen && (
        <SupplierInvoiceModal purchase={purchase} onClose={invoice.close} />
      )}
      {rights.pay && pay.isOpen && (
        <PaymentFormModal
          site={purchase.site_id}
          allocation={{ kind: 'purchase', id: purchase.id, amount_cents: rights.due }}
          incoming={false}
          title={t('finance.purchases.pay')}
          onClose={pay.close}
        />
      )}
    </div>
  );
}
