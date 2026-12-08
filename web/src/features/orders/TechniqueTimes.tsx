import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getTechniqueStats } from '../../api/orders';
import { minutes } from './StatsTab';
import { orderKeys } from './shared';

/** Measured times across orders, to budget the next ones; hidden until there is something. */
export function TechniqueTimes() {
  const { t, i18n } = useTranslation();
  const query = useQuery({
    queryKey: orderKeys.techniques(),
    queryFn: ({ signal }) => getTechniqueStats(signal),
  });
  const rows = query.data?.techniques.filter((r) => r.samples > 0) ?? [];
  if (!rows.length) return null;
  const time = (value: number) => t('orders.minutes', { count: minutes(value, i18n.language) });
  return (
    <section className="mt-8 flex flex-col gap-2">
      <h2 className="font-semibold text-lg text-primary">{t('orders.stats.techniques')}</h2>
      <p className="text-sm text-tertiary">{t('orders.stats.techniquesHint')}</p>
      <ul className="divide-y divide-secondary rounded-xl bg-primary ring-1 ring-secondary">
        {rows.map((r) => (
          <li
            key={`${r.technique}-${r.zone}`}
            className="flex flex-wrap items-baseline justify-between gap-2 p-3"
          >
            <span className="font-semibold text-md text-primary">
              {t(`orders.techniques.${r.technique}`)}, {t(`orders.zones.${r.zone}`)}
            </span>
            <span className="text-sm text-tertiary tabular-nums">
              <span className="font-semibold text-primary">{time(r.average)}</span>{' '}
              {t('orders.stats.plannedPer').toLowerCase()} {time(r.planned)},{' '}
              {t('orders.stats.samples', { count: r.samples })}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
