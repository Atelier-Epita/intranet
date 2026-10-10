import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { cx } from '@ui/utils/cx';
import type { FC, ReactNode } from 'react';

export interface StatCardProps {
  label: string;
  value: ReactNode;
  /** Secondary line (trend, unit, period). */
  detail?: ReactNode;
  icon?: FC<{ className?: string }>;
  tone?: 'brand' | 'gray' | 'success' | 'warning' | 'error';
  className?: string;
}

/** Key figure tile (count, amount) with an optional icon. */
export function StatCard({ label, value, detail, icon, tone = 'gray', className }: StatCardProps) {
  return (
    <div
      className={cx(
        'atelier-stat flex min-w-0 items-start gap-4 rounded-xl p-4 shadow-xs ring-1 ring-secondary sm:p-5',
        className,
      )}
      data-ui
      data-tone={tone}
    >
      {icon && <FeaturedIcon icon={icon} color={tone} theme="light" size="md" />}
      <dl className="min-w-0">
        <dt className="truncate font-medium text-sm text-tertiary">{label}</dt>
        <dd className="mt-1 font-semibold text-display-xs text-primary tabular-nums">{value}</dd>
        {detail && <dd className="mt-1 text-sm text-tertiary">{detail}</dd>}
      </dl>
    </div>
  );
}
