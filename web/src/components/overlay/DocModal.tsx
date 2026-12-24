import { type QueryKey, useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import type { Signal } from '../../api/client';
import { QueryState } from '../../app/QueryState';
import { AppModal, type ModalSize } from './AppModal';
import { useLast } from './useLast';
import type { RouteOverlay } from './useRouteOverlay';

export interface DocModalProps<T> {
  panel: RouteOverlay;
  queryKey: (id: string) => QueryKey;
  load: (id: string, signal: Signal) => Promise<T>;
  /** Title, generic until the document is loaded. */
  title: (doc?: T) => ReactNode;
  status?: (doc: T) => ReactNode;
  size?: ModalSize;
  lines?: number;
  /** Delay between two refreshes, in milliseconds. */
  refetchInterval?: number;
  children: (doc: T) => ReactNode;
}

/** Details of the document named by the URL (`?panel=…&id=…`), loaded when it opens. */
export function DocModal<T>({
  panel,
  queryKey,
  load,
  title,
  status,
  size = 'xl',
  lines = 8,
  refetchInterval,
  children,
}: DocModalProps<T>) {
  const isOpen = panel.isOpen && Boolean(panel.id);
  const id = useLast(panel.id) ?? '';
  const query = useQuery({
    queryKey: queryKey(id),
    queryFn: ({ signal }) => load(id, signal),
    enabled: isOpen,
    refetchInterval,
  });
  return (
    <AppModal
      isOpen={isOpen}
      onClose={panel.close}
      size={size}
      shareable
      title={title(query.data)}
      description={query.data && status?.(query.data)}
    >
      <QueryState query={query} lines={lines}>
        {children}
      </QueryState>
    </AppModal>
  );
}
