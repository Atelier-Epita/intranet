import { cx } from '@ui/utils/cx';
import type { ReactNode } from 'react';

/** A `[label, value]` row; empty values (undefined, null, '') are skipped. */
export type DetailRow = readonly [string, ReactNode];

/** Description list of a detail view: label above the value on phones, side by side above. */
export function DetailList({ rows, className }: { rows: DetailRow[]; className?: string }) {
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
