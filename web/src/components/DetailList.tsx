import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';

export interface DetailItem {
  label: ReactNode;
  /** Empty values render as an em dash. */
  value: ReactNode;
  /** Spans the whole width (long values). */
  wide?: boolean;
}

/** A `[label, value]` row; empty values (undefined, null, '', false) are skipped. */
export type DetailRow = readonly [string, ReactNode];

type Props = { className?: string } & (
  | { items: DetailItem[]; rows?: never }
  | { rows: DetailRow[]; items?: never }
);

/**
 * Label / value pairs of a detail view. `items` renders a two-column grid with em dashes for
 * empty values; `rows` renders label and value side by side and skips empty values.
 */
export function DetailList(props: Props) {
  return props.rows ? (
    <RowList rows={props.rows} className={props.className} />
  ) : (
    <ItemGrid {...props} />
  );
}

function ItemGrid({ items, className }: { items: DetailItem[]; className?: string }) {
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

function RowList({ rows, className }: { rows: DetailRow[]; className?: string }) {
  const shown = rows.filter(([, v]) => v !== undefined && v !== null && v !== '' && v !== false);
  if (shown.length === 0) return null;
  return (
    <dl
      className={cx(
        'grid grid-cols-1 gap-x-6 gap-y-1 text-sm sm:grid-cols-[minmax(8rem,max-content)_minmax(0,1fr)] sm:gap-y-3',
        className,
      )}
      data-ui
    >
      {shown.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-tertiary max-sm:mt-2">{label}</dt>
          <dd className="min-w-0 break-words font-medium text-primary">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
