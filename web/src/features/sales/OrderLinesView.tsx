import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import type { Order, OrderLine } from '../../api/salesTypes';
import { ProgressBar } from '../../components/ProgressBar';
import { formatMoney } from '../../lib/money';
import { LinesView } from '../lines/LinesView';

export interface OrderLinesViewProps {
  order: Order;
  /** Records the receipt of a customer-supplied line. */
  onReceive?: (lineId: string) => void;
}

/** Saved lines of an order: options, personalisation, receipt, billing and production. */
export function OrderLinesView({ order, onReceive }: OrderLinesViewProps) {
  const { t, i18n } = useTranslation();
  const money = (cents: number) => formatMoney(cents, i18n.language);

  function extra(l: OrderLine) {
    const progress = order.production?.lines[l.id];
    const receivable = onReceive && l.sourcing === 'customer_supplied' && !l.parent_line_id;
    if (!receivable && !progress?.items) return undefined;
    return (
      <span className="flex flex-wrap items-center gap-x-4 gap-y-1">
        {progress !== undefined && progress.items > 0 && (
          <span className="flex items-center gap-2 text-tertiary text-xs tabular-nums">
            <ProgressBar
              className="w-20"
              percent={Math.floor((100 * progress.done) / progress.items)}
              label={t('sales.project.lineProgress', { name: l.description })}
            />
            {t('sales.project.done', progress)}
          </span>
        )}
        {receivable && (
          <Button
            size="sm"
            color="link-color"
            aria-label={t('sales.orders.receiveLine', { name: l.description })}
            onPress={() => onReceive(l.id)}
          >
            {t('sales.orders.receive')}
          </Button>
        )}
      </span>
    );
  }

  return (
    <LinesView
      label={t('sales.orders.lines')}
      lines={order.lines.map((l) => ({
        key: l.id,
        parent: l.parent_line_id || undefined,
        description: l.description,
        details: l.details,
        notes: [
          l.sourcing !== 'resold' && t(`sales.orders.sourcings.${l.sourcing}`),
          l.sourcing === 'customer_supplied' &&
            t('sales.orders.received', { received: l.received_quantity, total: l.quantity }),
          l.invoiced_quantity > 0 &&
            t('sales.orders.invoiced', { invoiced: l.invoiced_quantity, total: l.quantity }),
        ],
        quantity: `${l.quantity}${l.unit ? ` ${l.unit}` : ''}`,
        price: money(l.unit_price_cents),
        net: money(l.net_cents),
        personalization: l.personalization,
        extra: extra(l),
      }))}
    />
  );
}
