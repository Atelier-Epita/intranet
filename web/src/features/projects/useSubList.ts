import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import type { QueryValue } from '../../api/client';
import type { Page, PageParams } from '../../api/types';
import { serverFieldErrors } from '../../lib/forms';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { projectKeys } from './queries';

/** CRUD functions of a project sub-collection. */
export interface SubApi<T, I> {
  list: (
    id: string,
    filters: Record<string, QueryValue> & PageParams,
    signal?: AbortSignal,
  ) => Promise<Page<T>>;
  create: (id: string, input: I) => Promise<T>;
  update: (id: string, sub: string, input: I) => Promise<T>;
  remove: (id: string, sub: string) => Promise<void>;
}

/**
 * Paginated sub-collection of a project with create / update / delete mutations. `editing` is
 * the ID being edited ('new' for the creation form).
 */
export function useSubList<T extends { id: string }, I>(
  projectId: string,
  kind: string,
  api: SubApi<T, I>,
  filters: Record<string, QueryValue> = {},
) {
  const client = useQueryClient();
  const pager = useCursorPagination(JSON.stringify(filters));
  const [editing, setEditing] = useState<string | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const key = projectKeys.sub(projectId, kind);
  const query = useQuery({
    queryKey: [...key, filters, pager.cursor],
    queryFn: ({ signal }) => api.list(projectId, { ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const done = () => {
    setEditing(null);
    setErrors({});
    void client.invalidateQueries({ queryKey: key });
    void client.invalidateQueries({ queryKey: projectKeys.sub(projectId, 'costs') });
  };
  const save = useMutation({
    mutationFn: ({ id, input }: { id?: string; input: I }) =>
      id ? api.update(projectId, id, input) : api.create(projectId, input),
    onSuccess: done,
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.remove(projectId, id),
    onSuccess: done,
  });
  return {
    query,
    pager,
    editing,
    errors,
    setErrors,
    edit: (id: string | null) => {
      setEditing(id);
      setErrors({});
      save.reset();
    },
    save,
    remove,
  };
}
