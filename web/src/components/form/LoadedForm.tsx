import { type QueryKey, useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import type { Signal } from '../../api/client';
import { QueryState } from '../../app/QueryState';
import { AppModal, type ModalSize } from '../overlay/AppModal';

export interface LoadedFormProps<T> {
  /** Record to edit; undefined to create one. */
  id: string | undefined;
  queryKey: (id: string) => QueryKey;
  load: (id: string, signal: Signal) => Promise<T>;
  onClose: () => void;
  /** Title and size of the modal shown while loading. */
  title: string;
  size?: ModalSize;
  lines?: number;
  /** The form, with the record to edit. */
  children: (record?: T) => ReactNode;
}

/** Loads the record to edit, then shows its form; the creation form shows at once. */
export function LoadedForm<T>(props: LoadedFormProps<T>) {
  const { id = '', load, onClose, title, size, lines, children } = props;
  const query = useQuery({
    queryKey: props.queryKey(id),
    queryFn: ({ signal }) => load(id, signal),
    enabled: id !== '',
  });
  if (!id || query.data) return children(id ? query.data : undefined);
  return (
    <AppModal onClose={onClose} title={title} size={size}>
      <QueryState query={query} lines={lines}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}
