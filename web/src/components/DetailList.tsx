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
 * empty values; `rows` renders label and value side by side and skips empty values. Both add
 * columns with the width of their container.
 */
export function DetailList(props: Props) {
  return (
    <div className="@container">
      {props.rows ? (
        <RowList rows={props.rows} className={props.className} />
      ) : (
        <ItemGrid {...props} />
      )}
    </div>
  );
}

function ItemGrid({ items, className }: { items: DetailItem[]; className?: string }) {
  return (
    <dl
      className={cx(
        'grid @2xl:grid-cols-3 @xs:grid-cols-2 gap-x-6 gap-y-4 max-sm:gap-y-5',
        className,
      )}
      data-ui
    >
      {items.map((item, i) => (
        <div
          // biome-ignore lint/suspicious/noArrayIndexKey: static list built by the caller.
          key={i}
          className={cx('min-w-0', item.wide && '@xs:col-span-2')}
        >
          <dt className="font-medium text-sm text-tertiary">{item.label}</dt>
          <dd className="mt-0.5 break-words text-primary text-sm max-sm:text-md">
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
        'grid @2xl:grid-cols-[repeat(2,minmax(8rem,max-content)_minmax(0,1fr))] @xs:grid-cols-[minmax(8rem,max-content)_minmax(0,1fr)] grid-cols-1 gap-x-6 @xs:gap-y-3 gap-y-1 text-sm max-sm:@xs:gap-y-4 max-sm:text-md',
        className,
      )}
      data-ui
    >
      {shown.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="@max-xs:mt-2 text-tertiary">{label}</dt>
          <dd className="min-w-0 break-words font-medium text-primary">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
