import type { UseQueryResult } from '@tanstack/react-query';
import { Link, type LinkProps } from '@tanstack/react-router';
import { cx } from '@ui/utils/cx';
import type { FC, ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { Page } from '../../api/types';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';

export interface WidgetProps<T> {
  title: string;
  description?: string;
  icon: FC<{ className?: string }>;
  /** "See all" destination. */
  more?: LinkProps;
  query: UseQueryResult<T>;
  /** Message when `isEmpty(data)`. */
  empty: string;
  isEmpty: (data: T) => boolean;
  /** Rows reserved while loading, so that the cards below barely move (default 3). */
  loadingRows?: number;
  children: (data: T) => ReactNode;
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
  loadingRows = 3,
  children,
}: WidgetProps<T>) {
  const { t } = useTranslation();
  return (
    <Card
      title={
        <span className="flex items-center gap-2">
          <Icon className="text-fg-quaternary size-5" aria-hidden="true" />
          {title}
        </span>
      }
      description={description}
      action={
        more && (
          <Link
            {...more}
            className="text-brand-secondary text-sm font-semibold underline-offset-4 hover:underline"
          >
            {t('dashboard.seeAll')}
            <span className="sr-only"> — {title}</span>
          </Link>
        )
      }
    >
      {query.isPending ? (
        <RowsSkeleton rows={loadingRows} />
      ) : (
        <QueryState query={query}>
          {(data) => (isEmpty(data) ? <EmptyState title={empty} compact /> : children(data))}
        </QueryState>
      )}
    </Card>
  );
}

export interface ListWidgetProps<T>
  extends Omit<WidgetProps<Pick<Page<T>, 'items'>>, 'isEmpty' | 'children'> {
  /** Row of an item, a `WidgetRow` with its key. */
  row: (item: T) => ReactNode;
}

/** Widget showing the first items of a list. */
export function ListWidget<T>({ row, ...props }: ListWidgetProps<T>) {
  return (
    <Widget {...props} isEmpty={({ items }) => items.length === 0}>
      {({ items }) => <WidgetList>{items.map(row)}</WidgetList>}
    </Widget>
  );
}

/** Loading placeholder with the size of `WidgetRow`s (title and meta lines). */
function RowsSkeleton({ rows }: { rows: number }) {
  const { t } = useTranslation();
  return (
    <div role="status" aria-busy="true" className="divide-secondary -my-2 divide-y">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: rows }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: static placeholders.
        <div key={i} aria-hidden="true" className="flex h-[3.875rem] flex-col justify-center gap-2">
          <span className="bg-tertiary h-4 w-2/3 animate-pulse rounded-md" />
          <span className="bg-tertiary h-3 w-1/2 animate-pulse rounded-md" />
        </div>
      ))}
    </div>
  );
}

/** Row list inside a widget. */
export function WidgetList({ children }: { children: ReactNode }) {
  return <ul className="divide-secondary -my-2 divide-y">{children}</ul>;
}

/** Row of a widget. With a `rowLink` as title, the whole row opens it. */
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
    <li className="has-[a]:hover:bg-primary_hover relative -mx-2 flex items-start justify-between gap-3 px-2 py-2.5">
      <div className="min-w-0">
        <p
          className={cx('truncate text-sm font-medium', muted ? 'text-quaternary' : 'text-primary')}
        >
          {title}
        </p>
        {meta && <p className="text-tertiary mt-0.5 text-sm">{meta}</p>}
      </div>
      {aside && <div className="shrink-0">{aside}</div>}
    </li>
  );
}

/** Link in the title of a `WidgetRow`, stretched over the row so that all of it can be pressed. */
export const rowLink =
  'outline-none after:absolute after:inset-0 after:outline-focus-ring focus-visible:after:outline-2 focus-visible:after:outline-offset-[-2px]';
