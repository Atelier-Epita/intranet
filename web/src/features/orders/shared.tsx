import { cx } from '@ui/utils/cx';
import type { TFunction } from 'i18next';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import type { Counts, ItemStatus } from '../../api/orderTypes';
import type { StatusTone } from '../../components/StatusBadge';

/** Query keys of the textile orders module. */
export const orderKeys = {
  all: ['orders'] as const,
  garments: () => ['orders', 'garments'] as const,
  garment: (id: string, item: string) => ['orders', 'detail', id, 'garment', item] as const,
  reservation: () => ['orders', 'reservation'] as const,
  techniques: () => ['orders', 'techniques'] as const,
  list: () => ['orders', 'list'] as const,
  detail: (id: string) => ['orders', 'detail', id] as const,
  sub: (id: string, kind: string) => ['orders', 'detail', id, kind] as const,
};

export const ITEM_TONES: Record<ItemStatus, StatusTone> = {
  not_started: 'gray',
  started: 'blue',
  partial: 'warning',
  finished: 'success',
  failed: 'error',
  given: 'brand',
};

/** "1 h 20", "45 min" for a duration in minutes. */
export function duration(minutes: number, t: TFunction): string {
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (!hours) return t('orders.minutes', { count: rest });
  return rest
    ? t('orders.hoursMinutes', { hours, minutes: String(rest).padStart(2, '0') })
    : t('orders.hours', { hours });
}

export const total = (c: Counts) => c.todo + c.claimed + c.done + c.failed;

/** Done, taken and failed shares of the tasks, with the figures in text. */
export function Progress({ counts }: { counts: Counts }) {
  const { t } = useTranslation();
  const all = total(counts);
  const share = (n: number) => `${all ? (n / all) * 100 : 0}%`;
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex h-2.5 overflow-hidden rounded-full bg-quaternary" aria-hidden="true">
        <span className="bg-success-solid" style={{ width: share(counts.done) }} />
        <span className="bg-brand-solid" style={{ width: share(counts.claimed) }} />
        <span className="bg-error-solid" style={{ width: share(counts.failed) }} />
      </div>
      <p className={cx('text-sm text-tertiary', 'tabular-nums')}>
        {t('orders.progress', { done: counts.done, total: all })}
        {counts.remaining_minutes > 0 &&
          `, ${t('orders.remaining', { time: duration(counts.remaining_minutes, t) })}`}
      </p>
    </div>
  );
}

/** Field errors of a validation problem, keyed as the API reports them. */
export function fieldErrors(error: unknown): Record<string, string> {
  return error instanceof ApiError ? (error.problem.fields ?? {}) : {};
}
