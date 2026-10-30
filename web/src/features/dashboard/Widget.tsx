import type { UseQueryResult } from '@tanstack/react-query';
import { Link, type LinkProps } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import type { FC, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { ProblemAlert } from '../../app/ProblemAlert';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { Skeleton } from '../../components/Skeleton';

export interface WidgetProps<T> {
  title: string;
  description?: string;
  icon?: FC<{ className?: string }>;
  /** "See all" destination. */
  more?: LinkProps;
  query: UseQueryResult<T>;
  /** Message when `isEmpty(data)`. */
  empty: string;
  isEmpty: (data: T) => boolean;
  children: (data: T) => ReactNode;
  className?: string;
}

/**
 * Dashboard widget: a card loading its own data (skeleton, error with retry, empty state) so
 * one slow or failing service never blocks the others.
 */
export function Widget<T>({
  title,
  description,
  icon: Icon,
  more,
  query,
  empty,
  isEmpty,
  children,
  className,
}: WidgetProps<T>) {
  const { t } = useTranslation();
  return (
    <Card
      className={className}
      title={
        <span className="flex items-center gap-2">
          {Icon && <Icon className="size-5 text-fg-quaternary" aria-hidden="true" />}
          {title}
        </span>
      }
      description={description}
      action={
        more && (
          <Link
            {...more}
            className="font-semibold text-brand-secondary text-sm underline-offset-4 hover:underline"
          >
            {t('dashboard.seeAll')}
            <span className="sr-only"> — {title}</span>
          </Link>
        )
      }
    >
      {query.isPending ? (
        <Skeleton lines={3} />
      ) : query.isError ? (
        <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
      ) : isEmpty(query.data) ? (
        <EmptyState title={empty} compact />
      ) : (
        children(query.data)
      )}
    </Card>
  );
}

/** Row list inside a widget. */
export function WidgetList({ children }: { children: ReactNode }) {
  return <ul className="-my-2 divide-y divide-secondary">{children}</ul>;
}

export function WidgetRow({
  title,
  meta,
  aside,
  muted,
}: {
  title: ReactNode;
  meta?: ReactNode;
  aside?: ReactNode;
  muted?: boolean;
}) {
  return (
    <li className="flex flex-wrap items-start justify-between gap-x-3 gap-y-1.5 py-3">
      <div className="min-w-0">
        <p
          className={cx('break-words font-medium text-sm leading-5', muted ? 'text-quaternary' : 'text-primary')}
        >
          {title}
        </p>
        {meta && <p className="mt-0.5 text-sm text-tertiary">{meta}</p>}
      </div>
      {aside && <div className="shrink-0 self-start">{aside}</div>}
    </li>
  );
}

export const rowLink =
  'rounded-sm outline-focus-ring hover:underline focus-visible:outline-2 focus-visible:outline-offset-2';
