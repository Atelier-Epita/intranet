import { cx } from '@ui/utils/cx';
import { type ReactNode, useId } from 'react';

export interface CardProps {
  /** Card title (h2 by default). */
  title?: ReactNode;
  titleAs?: 'h2' | 'h3';
  /** Element next to the title (link "Voir tout", menu…). */
  action?: ReactNode;
  description?: ReactNode;
  children?: ReactNode;
  footer?: ReactNode;
  className?: string;
  bodyClassName?: string;
  /** Accessible name when there is no visible title. */
  'aria-label'?: string;
}

/** Rounded surface grouping related content (dashboard widgets, detail sections). */
export function Card({
  title,
  titleAs: Title = 'h2',
  action,
  description,
  children,
  footer,
  className,
  bodyClassName,
  'aria-label': ariaLabel,
}: CardProps) {
  const titleId = useId();
  return (
    <section
      aria-label={ariaLabel}
      aria-labelledby={title && !ariaLabel ? titleId : undefined}
      className={cx(
        'atelier-card flex min-w-0 flex-col rounded-xl bg-primary shadow-xs ring-1 ring-secondary',
        className,
      )}
      data-ui
    >
      {(title || action) && (
        <header className="flex items-start justify-between gap-3 px-4 pt-4 sm:px-5 sm:pt-5">
          <div className="min-w-0">
            {title && (
              <Title id={titleId} className="font-semibold text-md text-primary">
                {title}
              </Title>
            )}
            {description && <p className="mt-0.5 text-sm text-tertiary">{description}</p>}
          </div>
          {action && <div className="shrink-0">{action}</div>}
        </header>
      )}
      <div className={cx('flex-1 px-4 py-4 sm:px-5', bodyClassName)}>{children}</div>
      {footer && <footer className="border-secondary border-t px-4 py-3 sm:px-5">{footer}</footer>}
    </section>
  );
}
