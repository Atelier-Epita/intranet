import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { getOrderStock, syncOrderStock } from '../../api/salesFollow';
import type { StockStatus } from '../../api/salesProductionTypes';
import type { Order } from '../../api/salesTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ActionRow, PanelSection } from '../../components/PanelSection';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { salesKeys } from './access';

const TONES: Record<StockStatus, StatusTone> = {
  reserved: 'success',
  short: 'warning',
  consumed: 'gray',
  released: 'gray',
  failed: 'error',
};

/**
 * Stock held in inventory for the resold lines of an order (`GET /orders/{id}/stock`): what is
 * reserved, what is missing (a purchase need of the project) and what inventory refused.
 */
export function OrderStock({ order }: { order: Order }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const query = useQuery({
    queryKey: salesKeys.stock(order.id),
    queryFn: ({ signal }) => getOrderStock(order.id, signal),
    enabled: order.status !== 'draft',
  });
  const sync = useMutation({
    mutationFn: () => syncOrderStock(order.id),
    onSuccess: (view) => {
      client.setQueryData(salesKeys.stock(order.id), view);
      toast.success(t('sales.stock.synced'));
    },
  });
  if (order.status === 'draft' || (query.data && query.data.items.length === 0)) return null;
  const names = new Map(order.lines.map((l) => [l.id, l.description]));
  return (
    <PanelSection
      title={t('sales.stock.title')}
      actions={
        order.capabilities.receive && (
          <Button
            size="sm"
            color="secondary"
            isLoading={sync.isPending}
            onPress={() => sync.mutate()}
          >
            {t('sales.stock.sync')}
          </Button>
        )
      }
    >
      <QueryState query={query} lines={2}>
        {(view) => (
          <ul className="flex flex-col gap-2">
            {view.items.map((r) => (
              <li
                key={r.id}
                className="flex flex-col gap-1 rounded-lg border border-secondary p-3 text-sm"
              >
                <span className="flex flex-wrap items-center justify-between gap-2">
                  <span className="font-medium">{names.get(r.line_id) ?? r.line_id}</span>
                  <StatusBadge tone={TONES[r.status]}>
                    {t(`sales.stock.statuses.${r.status}`)}
                  </StatusBadge>
                </span>
                <span className="text-secondary tabular-nums">
                  {t('sales.stock.needed')} : {r.quantity} · {t('sales.stock.held')} : {r.held}
                  {r.missing > 0 && ` · ${t('sales.stock.missing')} : ${r.missing}`}
                </span>
                {r.need_id && <span className="text-tertiary">{t('sales.stock.needOpened')}</span>}
                {r.error && (
                  <span className="text-error-primary">
                    {t(`problem.${r.error}`, { defaultValue: r.error })}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </QueryState>
      {sync.isError && (
        <ActionRow>
          <ProblemAlert error={sync.error} />
        </ActionRow>
      )}
    </PanelSection>
  );
}
