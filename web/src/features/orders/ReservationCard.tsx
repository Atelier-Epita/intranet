import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { getReservation } from '../../api/orders';
import { SizeTag } from './GarmentRow';
import { orderKeys } from './shared';

/** The garment the caller holds, with what is left to do; nothing when they hold none. */
export function useReservation() {
  return useQuery({
    queryKey: orderKeys.reservation(),
    queryFn: ({ signal }) => getReservation(signal),
  });
}

/** Shortcut back to the reserved garment, on the home page and above the list. */
export function ReservationCard() {
  const { t } = useTranslation();
  const garment = useReservation().data?.garment;
  if (!garment) return null;
  const left = garment.markings.filter((m) => m.status !== 'done');
  return (
    <Link
      to="/app/orders"
      search={{ panel: 'garment', id: garment.project_id, item: garment.id }}
      className="flex items-center gap-3 rounded-xl bg-primary p-4 outline-focus-ring ring-2 ring-brand hover:bg-primary_hover focus-visible:outline-2"
    >
      <SizeTag size={garment.size} />
      <span className="min-w-0 flex-1">
        <span className="block text-sm text-tertiary">{t('orders.garments.current')}</span>
        <span className="block truncate font-bold text-lg text-primary">{garment.recipient}</span>
        <span className="block text-secondary text-sm">
          {[garment.article, garment.color].filter(Boolean).join(' ')},{' '}
          {left.map((m) => m.operation.label).join(', ')}
        </span>
      </span>
      <span className="shrink-0 font-semibold text-brand-secondary text-sm">
        {t('orders.garments.resume')}
      </span>
    </Link>
  );
}
