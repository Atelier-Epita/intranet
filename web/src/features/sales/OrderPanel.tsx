import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { changeOrderStatus, createOrderQuote, deleteOrder, getOrder } from '../../api/sales';
import { createOrderProject, syncOrderProduction } from '../../api/salesProduction';
import type { Order, OrderStatus } from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { formatDate } from '../../lib/dates';
import { TotalsView } from '../finance/TotalsView';
import { ActionRow, DetailList, PanelSection, useSiteName } from '../finance/ui';
import { useActionDialog } from '../finance/useActionDialog';
import { salesKeys } from './access';
import {
  OrderDocuments,
  OrderLinesTable,
  OrderPromotionsList,
  OrderRevisions,
} from './OrderDetails';
import { InvoiceDialog, ReceiptDialog } from './OrderDialogs';
import { OrderStock } from './OrderStock';
import { CustomerName, OrderStatusBadge } from './orderUi';

/** Order slide-out (`?panel=order&id=…`): details, workflow actions, documents and revisions. */
export function OrderPanel() {
  const { t } = useTranslation();
  const panel = useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: salesKeys.order(id),
    queryFn: ({ signal }) => getOrder(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const o = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={o ? t('sales.orders.title', { number: o.number }) : t('sales.sections.orders')}
      description={o && <OrderStatusBadge status={o.status} />}
    >
      <QueryState query={query} lines={8}>
        {(order) => <OrderDetails order={order} onDeleted={panel.close} />}
      </QueryState>
    </AppSlideout>
  );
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
  const move = useMutation({
    mutationFn: (status: OrderStatus) => changeOrderStatus(order.id, status),
    onSuccess: (o) => {
      refresh(o);
      toast.success(t('sales.orders.statusChanged'));
    },
  });
  const quote = useMutation({
    mutationFn: () => createOrderQuote(order.id),
    onSuccess: (o) => {
      refresh(o);
      toast.success(t('sales.orders.quoteCreated'));
    },
  });
  const project = useMutation({
    mutationFn: () => createOrderProject(order.id),
    onSuccess: (o) => {
      refresh(o);
      toast.success(t('sales.production.projectCreated'));
    },
  });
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
      <ActionRow>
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
              dialog.ask({
                title: t('sales.orders.deleteConfirm', { number: order.number }),
                confirmLabel: t('common.delete'),
                destructive: true,
                success: t('sales.deleted'),
                run: async () => {
                  await deleteOrder(order.id);
                  await client.invalidateQueries({ queryKey: salesKeys.orders() });
                },
                onDone: onDeleted,
              })
            }
          >
            {t('common.delete')}
          </Button>
        )}
      </ActionRow>
      {move.isError && <ProblemAlert error={move.error} />}
      {quote.isError && <ProblemAlert error={quote.error} />}
      {project.isError && <ProblemAlert error={project.error} />}
      {sync.isError && <ProblemAlert error={sync.error} />}
      <DetailList
        items={[
          {
            label: t('sales.orders.fields.customer'),
            value: <CustomerName id={order.customer_id} />,
          },
          { label: t('sales.orders.fields.site'), value: siteName(order.site_id) },
          order.subject && { label: t('sales.orders.fields.subject'), value: order.subject },
          order.delivery_date && {
            label: t('sales.orders.fields.delivery_date'),
            value: formatDate(order.delivery_date, i18n.language),
          },
          order.revision > 0 && {
            label: t('sales.orders.fields.revision'),
            value: String(order.revision),
          },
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
