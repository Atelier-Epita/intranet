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
        'grid gap-x-6 gap-y-4 max-sm:gap-y-5 @xs:grid-cols-2 @2xl:grid-cols-3',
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
          <dt className="text-tertiary text-sm font-medium">{item.label}</dt>
          <dd className="text-primary max-sm:text-md mt-0.5 text-sm break-words">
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
        'max-sm:text-md grid grid-cols-1 gap-x-6 gap-y-1 text-sm @xs:grid-cols-[minmax(8rem,max-content)_minmax(0,1fr)] @xs:gap-y-3 max-sm:@xs:gap-y-4 @2xl:grid-cols-[repeat(2,minmax(8rem,max-content)_minmax(0,1fr))]',
        className,
      )}
      data-ui
    >
      {shown.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-tertiary @max-xs:mt-2">{label}</dt>
          <dd className="text-primary min-w-0 font-medium break-words">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
