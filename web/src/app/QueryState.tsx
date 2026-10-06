import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { Skeleton } from '../components/Skeleton';
import { ProblemAlert } from './ProblemAlert';

export interface QueryStateProps<T> {
  query: UseQueryResult<T>;
  children: (data: T) => ReactNode;
  /** Number of skeleton lines shown while loading. */
  lines?: number;
}

/** Renders a skeleton while loading, an error with retry on failure, then `children(data)`. */
export function QueryState<T>({ query, children, lines = 3 }: QueryStateProps<T>) {
  if (query.isPending) return <Skeleton lines={lines} />;
  if (query.isError) return <ProblemAlert error={query.error} onRetry={() => query.refetch()} />;
  return <>{children(query.data)}</>;
}
