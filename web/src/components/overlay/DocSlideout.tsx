import { type QueryKey, useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import type { Signal } from '../../api/client';
import { QueryState } from '../../app/QueryState';
import { AppSlideout, type SlideoutSize } from './AppSlideout';
import type { RouteOverlay } from './useRouteOverlay';

export interface DocSlideoutProps<T> {
  panel: RouteOverlay;
  queryKey: (id: string) => QueryKey;
  load: (id: string, signal: Signal) => Promise<T>;
  /** Title, generic until the document is loaded. */
  title: (doc?: T) => ReactNode;
  status?: (doc: T) => ReactNode;
  size?: SlideoutSize;
  lines?: number;
  /** Delay between two refreshes, in milliseconds. */
  refetchInterval?: number;
  children: (doc: T) => ReactNode;
}

/** Slide-out loading the document named by the URL (`?panel=…&id=…`). */
export function DocSlideout<T>({
  panel,
  queryKey,
  load,
  title,
  status,
  size = 'lg',
  lines = 8,
  refetchInterval,
  children,
}: DocSlideoutProps<T>) {
  const id = panel.id ?? '';
  const isOpen = panel.isOpen && id !== '';
  const query = useQuery({
    queryKey: queryKey(id),
    queryFn: ({ signal }) => load(id, signal),
    enabled: isOpen,
    refetchInterval,
  });
  return (
    <AppSlideout
      isOpen={isOpen}
      onClose={panel.close}
      size={size}
      title={title(query.data)}
      description={query.data && status?.(query.data)}
    >
      <QueryState query={query} lines={lines}>
        {children}
      </QueryState>
    </AppSlideout>
  );
}
