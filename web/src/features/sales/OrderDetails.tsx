import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { listOrderRevisions } from '../../api/sales';
import type { Order, OrderDocument, OrderLine } from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { PanelSection } from '../../components/PanelSection';
import { formatDateTime } from '../../lib/dates';
import { formatMoney, formatRate } from '../../lib/money';
import { FinanceStatus } from '../finance/ui';
import { salesKeys } from './access';

/** Read-only lines of an order (bundle components indented), with receipt and billing state. */
export function OrderLinesTable({
  order,
  onReceive,
}: {
  order: Order;
  onReceive?: (lineId: string) => void;
}) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const num = 'text-right tabular-nums whitespace-nowrap';
  const columns: Column<OrderLine>[] = [
    {
      id: 'description',
      header: t('sales.orders.fields.description'),
      isRowHeader: true,
      cell: (l) => (
        <span
          className={`flex max-w-[max(16rem,40cqi)] flex-col whitespace-normal ${l.parent_line_id ? 'pl-4' : ''}`}
        >
          <span>{l.description}</span>
          {l.details && <span className="text-tertiary text-xs">{l.details}</span>}
          {l.sourcing !== 'resold' && (
            <span className="text-tertiary text-xs">
              {t(`sales.orders.sourcings.${l.sourcing}`)}
            </span>
          )}
        </span>
      ),
    },
    {
      id: 'quantity',
      header: t('sales.orders.fields.quantity'),
      className: num,
      cell: (l) => `${l.quantity}${l.unit ? ` ${l.unit}` : ''}`,
    },
    {
      id: 'price',
      header: t('sales.orders.fields.price'),
      className: num,
      hideBelow: 'sm',
      cell: (l) => formatMoney(l.unit_price_cents, lang),
    },
    {
      id: 'vat',
      header: t('sales.orders.fields.vat'),
      className: num,
      hideBelow: 'md',
      cell: (l) => formatRate(l.vat_rate_bp, lang),
    },
    {
      id: 'net',
      header: t('sales.orders.fields.net'),
      className: num,
      cell: (l) => formatMoney(l.net_cents, lang),
    },
    {
      id: 'state',
      header: t('sales.orders.fields.progress'),
      hideBelow: 'md',
      cell: (l) => (
        <span className="flex flex-col text-xs">
          {l.sourcing === 'customer_supplied' && (
            <span>
              {t('sales.orders.received', { received: l.received_quantity, total: l.quantity })}
            </span>
          )}
          {l.invoiced_quantity > 0 && (
            <span>
              {t('sales.orders.invoiced', { invoiced: l.invoiced_quantity, total: l.quantity })}
            </span>
          )}
        </span>
      ),
    },
    ...(onReceive
      ? [
          {
            id: 'receive',
            header: t('sales.orders.receive'),
            cell: (l: OrderLine) =>
              l.sourcing === 'customer_supplied' && !l.parent_line_id ? (
                <Button
                  size="sm"
                  color="link-color"
                  aria-label={t('sales.orders.receiveLine', { name: l.description })}
                  onPress={() => onReceive(l.id)}
                >
                  {t('sales.orders.receive')}
                </Button>
              ) : null,
          } satisfies Column<OrderLine>,
        ]
      : []),
  ];
  return (
    <DataTable<OrderLine>
      label={t('sales.orders.lines')}
      columns={columns}
      rows={order.lines}
      getRowId={(l) => l.id}
    />
  );
}

/** Promotions applied to the order, with their discount. */
export function OrderPromotionsList({ order }: { order: Order }) {
  const { t, i18n } = useTranslation();
  if (order.promotions.length === 0) return null;
  return (
    <PanelSection title={t('sales.orders.promotions')}>
      <ul className="flex flex-col gap-1.5 text-sm">
        {order.promotions.map((p) => (
          <li key={p.promotion_id} className="flex items-baseline justify-between gap-4">
            <span>
              {p.name}
              {p.code && <code className="ml-2 text-tertiary text-xs">{p.code}</code>}
            </span>
            <span className="tabular-nums">−{formatMoney(p.cents, i18n.language)}</span>
          </li>
        ))}
      </ul>
    </PanelSection>
  );
}

/** Quotes, invoices and credit notes generated from the order, mirrored from finance. */
export function OrderDocuments({
  order,
  onOpen,
}: {
  order: Order;
  onOpen: (doc: OrderDocument & { id: string }) => void;
}) {
  const { t, i18n } = useTranslation();
  const docs = order.documents.filter((d) => !d.deleted);
  return (
    <PanelSection title={t('sales.orders.documents')}>
      {docs.length === 0 ? (
        <p className="text-sm text-tertiary">{t('sales.orders.noDocuments')}</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {docs.map((d) => (
            <li
              key={d.key}
              className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-primary px-3 py-2 ring-1 ring-secondary"
            >
              <span className="flex flex-col text-sm">
                <span className="font-medium">
                  {t(`sales.orders.docKinds.${d.kind}`)}
                  {d.mode &&
                    d.kind === 'invoice' &&
                    ` · ${t(`sales.orders.invoiceModes.${d.mode}`)}`}
                  {d.number && ` · ${d.number}`}
                </span>
                <span className="text-tertiary text-xs tabular-nums">
                  {formatMoney(d.gross_cents, i18n.language)}
                  {d.paid_cents > 0 &&
                    ` · ${t('sales.orders.paid', { amount: formatMoney(d.paid_cents, i18n.language) })}`}
                </span>
              </span>
              <span className="flex items-center gap-2">
                {d.status === 'pending' ? (
                  <span className="text-sm text-tertiary">{t('sales.orders.pending')}</span>
                ) : (
                  <FinanceStatus
                    kind={d.kind === 'quote' ? 'quote' : 'invoice'}
                    status={d.status}
                  />
                )}
                {d.id && (
                  <Button
                    size="sm"
                    color="link-color"
                    onPress={() => onOpen({ ...d, id: d.id as string })}
                  >
                    {t('sales.orders.openInFinance')}
                  </Button>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
    </PanelSection>
  );
}

/** Snapshots stored by the amendments of a confirmed order. */
export function OrderRevisions({ orderId }: { orderId: string }) {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: salesKeys.revisions(orderId),
    queryFn: ({ signal }) => listOrderRevisions(orderId, signal),
  });
  return (
    <QueryState query={query} lines={3}>
      {(items) => (
        <ol className="flex flex-col gap-2 text-sm">
          {items.map((r) => (
            <li key={r.id} className="rounded-lg bg-primary px-3 py-2 ring-1 ring-secondary">
              <p className="font-medium">
                {t('sales.orders.revisionN', { n: r.revision })}
                <span className="ml-2 font-normal text-tertiary text-xs">
                  {formatDateTime(r.created_at, i18n.language)}
                </span>
              </p>
              <p className="text-tertiary">{r.reason}</p>
              <p className="text-tertiary text-xs tabular-nums">
                {t('sales.orders.revisionTotal', {
                  amount: formatMoney(r.order.totals.gross_cents, i18n.language),
                })}
              </p>
            </li>
          ))}
        </ol>
      )}
    </QueryState>
  );
}
