import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getOrder } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import type { FieldErrors } from '../../components/form/errors';
import { DocModal } from '../../components/overlay/DocModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PanelSection } from '../../components/PanelSection';
import { formatDate } from '../../lib/dates';
import { Permissions as P } from '../../lib/permissions';
import { useSiteName } from '../common/SiteField';
import { TotalsView } from '../finance/TotalsView';
import { salesKeys } from './access';
import { OrderActions } from './OrderActions';
import { OrderDocuments, OrderPromotionsList, OrderRevisions } from './OrderDetails';
import { InvoiceDialog, ReceiptDialog } from './OrderDialogs';
import { OrderLinesView } from './OrderLinesView';
import { OrderMissing, useOrderMissing } from './OrderMissing';
import { OrderProduction, ProjectDialog } from './OrderProject';
import { OrderStock } from './OrderStock';
import { CustomerName, OrderStatusBadge } from './orderUi';
import { PurchasesDialog } from './PurchasesPanel';

/** Order details (`?panel=order&id=…`): details, workflow actions, documents and revisions. */
export function OrderPanel() {
  const { t } = useTranslation();
  const panel = useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
  return (
    <DocModal<Order>
      panel={panel}
      queryKey={salesKeys.order}
      load={getOrder}
      title={(o) =>
        o ? t('sales.orders.title', { number: o.number }) : t('sales.sections.orders')
      }
      status={(o) => <OrderStatusBadge status={o.status} />}
    >
      {(order) => <OrderDetails order={order} onDeleted={panel.close} />}
    </DocModal>
  );
}

function OrderDetails({ order, onDeleted }: { order: Order; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const session = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const editor = useRouteOverlay('order-edit', { idKey: 'doc', keys: ['line'] });
  const purchases = useRouteOverlay('purchases', { param: 'dialog', idKey: 'dialog' });
  const siteName = useSiteName();
  const [asking, setAsking] = useState<'invoice' | 'project'>();
  const [receiving, setReceiving] = useState<string | null>(null);
  // An answer of the server is only about the version it refused.
  const [refused, setRefused] = useState<{ version: number; fields: FieldErrors }>();
  const missing = useOrderMissing(
    order,
    refused?.version === order.version ? refused.fields : undefined,
  );
  const can = order.capabilities;
  const canFollow = session.can(P.salesDashboardRead);
  const refresh = (o: Order) => {
    client.setQueryData(salesKeys.order(o.id), o);
    void client.invalidateQueries({ queryKey: salesKeys.orders() });
    void client.invalidateQueries({ queryKey: salesKeys.stock(o.id) });
  };

  return (
    <div className="flex flex-col gap-6">
      <OrderActions
        order={order}
        isIncomplete={missing.length > 0}
        onEdit={() => editor.open({ doc: order.id })}
        onInvoice={() => setAsking('invoice')}
        onProject={() => setAsking('project')}
        onPurchases={canFollow ? () => purchases.open() : undefined}
        onChanged={refresh}
        onRefused={(fields) => setRefused({ version: order.version, fields })}
        onDeleted={onDeleted}
      />
      <OrderMissing
        items={missing}
        onOpen={can.edit ? (line) => editor.open({ doc: order.id, line }) : undefined}
      />
      <DetailList
        rows={[
          [
            t('sales.orders.fields.customer'),
            <CustomerName key="customer" id={order.customer_id} />,
          ],
          [t('sales.orders.fields.site'), siteName(order.site_id)],
          [t('sales.orders.fields.subject'), order.subject],
          [
            t('sales.orders.fields.delivery_date'),
            order.delivery_date && formatDate(order.delivery_date, i18n.language),
          ],
          [t('sales.orders.fields.revision'), order.revision > 0 && String(order.revision)],
        ]}
      />
      <OrderProduction order={order} />
      <OrderLinesView order={order} onReceive={can.receive ? setReceiving : undefined} />
      <OrderPromotionsList order={order} />
      <OrderStock order={order} />
      <TotalsView totals={order.totals} title={t('finance.totals.saved')} />
      {order.notes && <p className="text-tertiary text-sm whitespace-pre-line">{order.notes}</p>}
      <OrderDocuments
        order={order}
        onOpen={(doc) =>
          navigate(
            doc.kind === 'quote'
              ? { to: '/app/finance/quotes', search: { panel: 'quote', id: doc.id } }
              : { to: '/app/finance/invoices', search: { panel: 'invoice', id: doc.id } },
          )
        }
      />
      {order.revision > 0 && (
        <PanelSection title={t('sales.orders.revisions')}>
          <OrderRevisions orderId={order.id} />
        </PanelSection>
      )}
      {asking === 'invoice' && (
        <InvoiceDialog order={order} onClose={() => setAsking(undefined)} onDone={refresh} />
      )}
      {asking === 'project' && (
        <ProjectDialog
          order={order}
          onClose={() => setAsking(undefined)}
          onDone={(o) => {
            refresh(o);
            void client.invalidateQueries({ queryKey: ['projects'] });
          }}
        />
      )}
      {receiving && (
        <ReceiptDialog
          order={order}
          lineId={receiving}
          onClose={() => setReceiving(null)}
          onDone={refresh}
        />
      )}
      {canFollow && (
        <PurchasesDialog order={order.id} isOpen={purchases.isOpen} onClose={purchases.close} />
      )}
    </div>
  );
}
