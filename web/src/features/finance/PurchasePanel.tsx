import { useTranslation } from 'react-i18next';
import { getPurchase, movePurchase } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import { DocModal } from '../../components/overlay/DocModal';
import { MemberName } from '../projects/MemberName';
import { DecisionModal } from './DecisionModal';
import { DocHeader } from './DocHeader';
import { LinesTable } from './LinesTable';
import { useDocModal, useFinancePanel } from './overlays';
import { PaymentFormModal } from './PaymentFormModal';
import { PurchaseActions, usePurchaseRights } from './PurchaseActions';
import { PurchaseReceiveModal } from './PurchaseReceiveModal';
import { PurchaseTimeline } from './PurchaseTimeline';
import { financeKeys } from './queries';
import { SupplierInvoiceModal } from './SupplierInvoiceModal';
import { TotalsView } from './TotalsView';
import { FileButton, FinanceStatus, PanelSection } from './ui';
import { useStoreDoc } from './useStoreDoc';

/** Purchase details (`?panel=purchase&id=…`): timeline, lines, totals and workflow actions. */
export function PurchasePanel() {
  const { t } = useTranslation();
  const panel = useFinancePanel('purchase');
  return (
    <DocModal
      panel={panel}
      queryKey={(id) => financeKeys.detail('purchases', id)}
      load={getPurchase}
      title={(p) => p?.title ?? t('finance.sections.purchases')}
      status={(p) => <FinanceStatus kind="purchase" status={p.status} />}
    >
      {(purchase) => <PurchaseDetails purchase={purchase} />}
    </DocModal>
  );
}

function PurchaseDetails({ purchase }: { purchase: Purchase }) {
  const { t } = useTranslation();
  const rights = usePurchaseRights(purchase);
  const decision = useDocModal('purchase-decision');
  const receive = useDocModal('purchase-receive');
  const invoice = useDocModal('purchase-invoice');
  const pay = useDocModal('purchase-payment');
  const store = useStoreDoc('purchases');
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
          version={purchase.version}
          decide={async (action, decision) => {
            void store(await movePurchase(purchase.id, action, decision));
          }}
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
