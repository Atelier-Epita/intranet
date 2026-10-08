import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';

export interface DetailItem {
  label: ReactNode;
  /** Empty values render as an em dash. */
  value: ReactNode;
  /** Spans the whole width (long values). */
  wide?: boolean;
}

/** Label / value pairs of a detail view: one column on phones, two from `sm`. */
export function DetailList({ items, className }: { items: DetailItem[]; className?: string }) {
  return (
    <dl className={cx('grid gap-x-6 gap-y-4 sm:grid-cols-2', className)} data-ui>
      {items.map((item, i) => (
        <div
          // biome-ignore lint/suspicious/noArrayIndexKey: static list built by the caller.
          key={i}
          className={cx('min-w-0', item.wide && 'sm:col-span-2')}
        >
          <dt className="font-medium text-sm text-tertiary">{item.label}</dt>
          <dd className="mt-0.5 break-words text-primary text-sm">
            {item.value === undefined || item.value === null || item.value === ''
              ? '—'
              : item.value}
          </dd>
        </div>
      ))}
    </dl>
  );
}
