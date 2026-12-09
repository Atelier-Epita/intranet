import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getParty } from '../../api/finance';
import type { OrderStatus } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { Permissions as P } from '../../lib/permissions';
import { financeKeys } from '../finance/queries';

const TONES: Record<OrderStatus, StatusTone> = {
  draft: 'gray',
  confirmed: 'brand',
  in_production: 'blue',
  ready: 'warning',
  delivered: 'success',
  closed: 'gray',
  cancelled: 'error',
};

/** Coloured, translated status of an order. */
export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  const { t } = useTranslation();
  return <StatusBadge tone={TONES[status]}>{t(`sales.orders.statuses.${status}`)}</StatusBadge>;
}

/** Name of a finance customer (needs the customer read right; the id is shown otherwise). */
export function CustomerName({ id }: { id?: string }) {
  const { can } = useSession();
  const allowed = can(P.customerRead);
  const customer = useQuery({
    queryKey: financeKeys.detail('customers', id ?? ''),
    queryFn: ({ signal }) => getParty('customers', id ?? '', signal),
    enabled: Boolean(id) && allowed,
    retry: false,
    staleTime: 5 * 60_000,
  });
  if (!id) return <>—</>;
  return <>{customer.data?.name ?? (allowed ? '…' : '—')}</>;
}
