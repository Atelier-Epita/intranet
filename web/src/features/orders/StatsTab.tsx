import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { getStats, listLog } from '../../api/orders';
import type { OrderStats, OrderSummary } from '../../api/orderTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { Skeleton } from '../../components/Skeleton';
import { formatDay } from '../../lib/dates';
import { EventList } from './History';
import { duration, orderKeys } from './shared';

/** Manager view: time spent and left, estimate against reality, daily activity and log. */
export function StatsTab({ id, order }: { id: string; order: OrderSummary }) {
  const query = useQuery({
    queryKey: orderKeys.sub(id, 'stats'),
    queryFn: ({ signal }) => getStats(id, signal),
  });
  return (
    <div className="flex flex-col gap-6">
      <QueryState query={query} lines={8}>
        {(stats) => <Figures stats={stats} />}
      </QueryState>
      <Log id={id} order={order} />
    </div>
  );
}

/** "12" or "12,5" minutes. */
export function minutes(value: number, locale: string): string {
  return new Intl.NumberFormat(locale, { maximumFractionDigits: 1 }).format(value);
}

function Figures({ stats }: { stats: OrderStats }) {
  const { t, i18n } = useTranslation();
  const tiles = [
    { label: t('orders.stats.done'), value: stats.done },
    { label: t('orders.stats.remaining'), value: stats.remaining },
    { label: t('orders.stats.failures'), value: stats.failures },
    { label: t('orders.stats.spent'), value: duration(stats.spent_minutes, t) },
  ];
  const most = Math.max(1, ...stats.days.map((d) => d.done));
  return (
    <>
      <div className="rounded-xl bg-secondary p-4">
        <p className="text-sm text-tertiary">{t('orders.stats.forecast')}</p>
        <p className="font-bold text-display-xs text-primary tabular-nums">
          {duration(stats.forecast_minutes, t)}
        </p>
        <p className="text-sm text-tertiary">
          {t('orders.stats.forecastHint', { time: duration(stats.planned_minutes, t) })}
        </p>
      </div>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {tiles.map((tile) => (
          <div key={tile.label} className="rounded-xl p-3 ring-1 ring-secondary ring-inset">
            <dt className="text-sm text-tertiary">{tile.label}</dt>
            <dd className="font-bold text-primary text-xl tabular-nums">{tile.value}</dd>
          </div>
        ))}
      </dl>
      <section className="flex flex-col gap-2">
        <h3 className="font-semibold text-md text-primary">{t('orders.stats.byOperation')}</h3>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm tabular-nums">
            <thead className="text-tertiary">
              <tr>
                <th className="py-1 pr-3 font-medium">{t('orders.stats.operation')}</th>
                <th className="py-1 pr-3 font-medium">{t('orders.stats.plannedPer')}</th>
                <th className="py-1 pr-3 font-medium">{t('orders.stats.averagePer')}</th>
                <th className="py-1 pr-3 font-medium">{t('orders.stats.left')}</th>
                <th className="py-1 font-medium">{t('orders.stats.failures')}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-secondary text-primary">
              {stats.operations.map((o) => (
                <tr key={o.operation_id}>
                  <th className="py-2 pr-3 font-medium">
                    {o.label}
                    <span className="block text-tertiary">{o.article}</span>
                  </th>
                  <td className="py-2 pr-3">{duration(o.planned, t)}</td>
                  <td className="py-2 pr-3">
                    {o.samples ? (
                      <>
                        <span className={o.average > o.planned ? 'text-error-primary' : undefined}>
                          {t('orders.minutes', { count: minutes(o.average, i18n.language) })}
                        </span>
                        <span className="block text-tertiary">
                          {t('orders.stats.samples', { count: o.samples })}
                        </span>
                      </>
                    ) : (
                      <span className="text-tertiary">{t('orders.stats.noSample')}</span>
                    )}
                  </td>
                  <td className="py-2 pr-3">{o.remaining}</td>
                  <td className="py-2">{o.failures}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
      {stats.days.length > 0 && (
        <section className="flex flex-col gap-2">
          <h3 className="font-semibold text-md text-primary">{t('orders.stats.perDay')}</h3>
          <ul className="flex flex-col gap-1.5">
            {stats.days.map((d) => (
              <li key={d.day} className="grid grid-cols-[7rem_1fr_auto] items-center gap-3 text-sm">
                <span className="text-tertiary">{formatDay(d.day, i18n.language)}</span>
                <span className="h-2.5 rounded-full bg-quaternary" aria-hidden="true">
                  <span
                    className="block h-full rounded-full bg-brand-solid"
                    style={{ width: `${(d.done / most) * 100}%` }}
                  />
                </span>
                <span className="text-primary tabular-nums">
                  {t('orders.stats.dayDone', { count: d.done })}, {duration(d.minutes, t)}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}

function Log({ id, order }: { id: string; order: OrderSummary }) {
  const { t } = useTranslation();
  const query = useInfiniteQuery({
    queryKey: orderKeys.sub(id, 'log'),
    queryFn: ({ pageParam, signal }) => listLog(id, { cursor: pageParam, limit: 20 }, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
  });
  const events = query.data?.pages.flatMap((p) => p.items) ?? [];
  const operations = order.articles.flatMap((a) => a.operations);
  return (
    <section className="flex flex-col gap-2">
      <h3 className="font-semibold text-md text-primary">{t('orders.stats.log')}</h3>
      {query.isPending && <Skeleton lines={4} />}
      {query.isError && <ProblemAlert error={query.error} onRetry={() => query.refetch()} />}
      {query.data && !events.length && (
        <p className="text-sm text-tertiary">{t('orders.stats.empty')}</p>
      )}
      <EventList
        events={events}
        label={(e) => operations.find((o) => o.id === e.operation_id)?.label}
      />
      {query.hasNextPage && (
        <Button color="secondary" className="self-center" onPress={() => query.fetchNextPage()}>
          {t('orders.more')}
        </Button>
      )}
    </section>
  );
}
