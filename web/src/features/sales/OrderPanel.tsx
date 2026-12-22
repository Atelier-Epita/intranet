import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { changeOrderStatus, createOrderQuote, deleteOrder, getOrder } from '../../api/sales';
import { createOrderProject, syncOrderProduction } from '../../api/salesProduction';
import type { Order, OrderStatus } from '../../api/salesTypes';
import { ActionBar } from '../../components/ActionBar';
import { DetailList } from '../../components/DetailList';
import { DocModal } from '../../components/overlay/DocModal';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PanelSection } from '../../components/PanelSection';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { useSiteName } from '../common/SiteField';
import { TotalsView } from '../finance/TotalsView';
import { salesKeys } from './access';
import { MutationErrors } from './MutationErrors';
import {
  OrderDocuments,
  OrderLinesTable,
  OrderPromotionsList,
  OrderRevisions,
} from './OrderDetails';
import { InvoiceDialog, ReceiptDialog } from './OrderDialogs';
import { OrderStock } from './OrderStock';
import { CustomerName, OrderStatusBadge } from './orderUi';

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

/** Action answering the updated order. */
function useOrderAction<V = void>(
  run: (input: V) => Promise<Order>,
  success: string,
  refresh: (order: Order) => void,
) {
  return useMutation({
    mutationFn: run,
    onSuccess: (order) => {
      refresh(order);
      toast.success(success);
    },
  });
}

function OrderDetails({ order, onDeleted }: { order: Order; onDeleted: () => void }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const editor = useRouteOverlay('order-edit', { idKey: 'doc' });
  const dialog = useActionDialog();
  const siteName = useSiteName();
  const [invoicing, setInvoicing] = useState(false);
  const [receiving, setReceiving] = useState<string | null>(null);
  const can = order.capabilities;
  const refresh = (o: Order) => {
    client.setQueryData(salesKeys.order(o.id), o);
    void client.invalidateQueries({ queryKey: salesKeys.orders() });
    void client.invalidateQueries({ queryKey: salesKeys.stock(o.id) });
  };
  const move = useOrderAction(
    (status: OrderStatus) => changeOrderStatus(order.id, status),
    t('sales.orders.statusChanged'),
    refresh,
  );
  const quote = useOrderAction(
    () => createOrderQuote(order.id),
    t('sales.orders.quoteCreated'),
    refresh,
  );
  const project = useOrderAction(
    () => createOrderProject(order.id),
    t('sales.production.projectCreated'),
    refresh,
  );
  const sync = useMutation({
    mutationFn: () => syncOrderProduction(order.id),
    onSuccess: (r) => {
      void client.invalidateQueries({ queryKey: salesKeys.items() });
      toast.success(
        t('sales.production.synced', { created: r.created, cancelled: r.cancelled, kept: r.kept }),
      );
    },
  });
  const confirm = (status: 'confirmed' | 'cancelled', destructive = false) =>
    dialog.ask({
      title: t(`sales.orders.confirmMove.${status}`, { number: order.number }),
      description: t(`sales.orders.confirmMoveHint.${status}`, { defaultValue: '' }) || undefined,
      confirmLabel: t(`sales.orders.moveTo.${status}`),
      destructive,
      success: t('sales.orders.statusChanged'),
      run: async () => refresh(await changeOrderStatus(order.id, status)),
    });

  return (
    <div className="flex flex-col gap-6">
      <ActionBar>
        {can.edit && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => editor.open({ doc: order.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        {can.confirm && (
          <Button size="sm" onPress={() => confirm('confirmed')}>
            {t('sales.orders.moveTo.confirmed')}
          </Button>
        )}
        {can.advance && order.next_status && (
          <Button
            size="sm"
            isLoading={move.isPending}
            showTextWhileLoading
            onPress={() => move.mutate(order.next_status as OrderStatus)}
          >
            {t(`sales.orders.moveTo.${order.next_status}`)}
          </Button>
        )}
        {can.project && (
          <Button
            size="sm"
            isLoading={project.isPending}
            showTextWhileLoading
            onPress={() => project.mutate()}
          >
            {t('sales.production.createProject')}
          </Button>
        )}
        {order.project_id && can.sync && (
          <Button
            color="secondary"
            size="sm"
            isLoading={sync.isPending}
            showTextWhileLoading
            onPress={() => sync.mutate()}
          >
            {t('sales.production.sync')}
          </Button>
        )}
        {order.project_id && (
          <Button
            color="secondary"
            size="sm"
            onPress={() => navigate({ to: '/app/sales/production', search: { order: order.id } })}
          >
            {t('sales.production.open')}
          </Button>
        )}
        {can.quote && (
          <Button
            color="secondary"
            size="sm"
            isLoading={quote.isPending}
            showTextWhileLoading
            onPress={() => quote.mutate()}
          >
            {t('sales.orders.generateQuote')}
          </Button>
        )}
        {can.invoice && (
          <Button color="secondary" size="sm" onPress={() => setInvoicing(true)}>
            {t('sales.orders.generateInvoice')}
          </Button>
        )}
        {can.cancel && (
          <Button
            color="secondary-destructive"
            size="sm"
            onPress={() => confirm('cancelled', true)}
          >
            {t('sales.orders.moveTo.cancelled')}
          </Button>
        )}
        {can.delete && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={() =>
              dialog.askDelete({
                title: t('sales.orders.deleteConfirm', { number: order.number }),
                success: t('sales.deleted'),
                run: () => deleteOrder(order.id),
                invalidate: salesKeys.orders(),
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionBar>
      <MutationErrors of={[move, quote, project, sync]} />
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
      <OrderLinesTable order={order} onReceive={can.receive ? setReceiving : undefined} />
      <OrderPromotionsList order={order} />
      <OrderStock order={order} />
      <TotalsView totals={order.totals} title={t('finance.totals.saved')} />
      {order.notes && <p className="whitespace-pre-line text-sm text-tertiary">{order.notes}</p>}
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
      {dialog.element}
      {invoicing && (
        <InvoiceDialog order={order} onClose={() => setInvoicing(false)} onDone={refresh} />
      )}
      {receiving && (
        <ReceiptDialog
          order={order}
          lineId={receiving}
          onClose={() => setReceiving(null)}
          onDone={refresh}
        />
      )}
    </div>
  );
}
