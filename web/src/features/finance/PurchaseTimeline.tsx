import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';
import type { Purchase, PurchaseStatus } from '../../api/financeOpsTypes';
import { formatDate, formatDateTime } from '../../lib/dates';

const STEPS: PurchaseStatus[] = [
  'requested',
  'approved',
  'ordered',
  'partially_received',
  'received',
  'invoiced',
  'paid',
];

/** Steps of the purchase workflow with their dates (refused / cancelled end the flow). */
export function purchaseTimeline(p: Purchase): { status: PurchaseStatus; at?: string }[] {
  const dates: Partial<Record<PurchaseStatus, string | undefined>> = {
    requested: p.created_at,
    approved: p.approved_at,
    ordered: p.ordered_at,
    received: p.received_at,
    invoiced: p.supplier_invoice_date,
  };
  const partial = p.status === 'partially_received' || (p.receipts?.length ?? 0) > 1;
  const steps = STEPS.filter((s) => s !== 'partially_received' || partial).map((status) => ({
    status,
    at: status === 'partially_received' ? p.receipts?.[0]?.received_at : dates[status],
  }));
  if (p.status === 'rejected') {
    return [
      { status: 'requested', at: p.created_at },
      { status: 'rejected', at: p.approved_at },
    ];
  }
  if (p.status === 'cancelled') return [...steps.filter((s) => s.at), { status: 'cancelled' }];
  return steps;
}

/** Vertical timeline of a purchase; the current step is highlighted. */
export function PurchaseTimeline({ purchase }: { purchase: Purchase }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const steps = purchaseTimeline(purchase);
  const current = steps.findIndex((s) => s.status === purchase.status);
  return (
    <ol className="border-secondary flex flex-col gap-0 border-l-2 pl-4" data-ui>
      {steps.map((s, i) => {
        const done = i <= current;
        return (
          <li
            key={s.status}
            aria-current={s.status === purchase.status ? 'step' : undefined}
            className="relative py-1.5 text-sm"
          >
            <span
              aria-hidden="true"
              className={cx(
                'ring-bg-primary absolute top-3 -left-[1.3rem] size-2.5 rounded-full ring-2',
                done ? 'bg-brand-solid' : 'bg-quaternary',
              )}
            />
            <span
              className={cx(
                s.status === purchase.status ? 'text-primary font-semibold' : 'text-secondary',
              )}
            >
              {t(`finance.statuses.purchase.${s.status}`)}
            </span>
            {s.at && (
              <span className="text-tertiary">
                {' '}
                — {s.at.length > 10 ? formatDateTime(s.at, lang) : formatDate(s.at, lang)}
              </span>
            )}
          </li>
        );
      })}
    </ol>
  );
}
