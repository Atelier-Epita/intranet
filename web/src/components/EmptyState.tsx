import { FeaturedIcon } from '@ui/foundations/featured-icon/featured-icon';
import { cx } from '@ui/utils/cx';
import { Inbox01 } from '@untitledui/icons';
import type { FC, ReactNode } from 'react';

export interface EmptyStateProps {
  title: string;
  description?: ReactNode;
  icon?: FC<{ className?: string }>;
  /** Call to action (e.g. a "Create" button). */
  action?: ReactNode;
  /** Smaller paddings (inside cards and tables). */
  compact?: boolean;
  className?: string;
}

/** Empty list / no result state with an icon, a short explanation and an optional action. */
export function EmptyState({
  title,
  description,
  icon = Inbox01,
  action,
  compact,
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cx(
        'flex flex-col items-center text-center',
        compact ? 'gap-2 px-4 py-6' : 'gap-3 px-4 py-12',
        className,
      )}
      data-ui
    >
      <FeaturedIcon icon={icon} color="gray" theme="modern" size={compact ? 'md' : 'lg'} />
      <div className="max-w-sm">
        <p className="text-md text-primary font-semibold">{title}</p>
        {description && <p className="text-tertiary mt-1 text-sm">{description}</p>}
      </div>
      {action && <div className="mt-2 flex flex-wrap justify-center gap-3">{action}</div>}
    </div>
  );
}
