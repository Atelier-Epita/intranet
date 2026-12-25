import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { listOrderRevisions } from '../../api/sales';
import type { Order, OrderDocument } from '../../api/salesTypes';
import { QueryState } from '../../app/QueryState';
import { PanelSection } from '../../components/PanelSection';
import { formatDateTime } from '../../lib/dates';
import { formatMoney } from '../../lib/money';
import { FinanceStatus } from '../finance/ui';
import { salesKeys } from './access';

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
              {p.code && <code className="text-tertiary ml-2 text-xs">{p.code}</code>}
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
        <p className="text-tertiary text-sm">{t('sales.orders.noDocuments')}</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {docs.map((d) => (
            <li
              key={d.key}
              className="bg-primary ring-secondary flex flex-wrap items-center justify-between gap-2 rounded-lg px-3 py-2 ring-1"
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
                  <span className="text-tertiary text-sm">{t('sales.orders.pending')}</span>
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
            <li key={r.id} className="bg-primary ring-secondary rounded-lg px-3 py-2 ring-1">
              <p className="font-medium">
                {t('sales.orders.revisionN', { n: r.revision })}
                <span className="text-tertiary ml-2 text-xs font-normal">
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
