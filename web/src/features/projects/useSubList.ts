import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { QueryValue } from '../../api/client';
import type { Page, PageParams } from '../../api/types';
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

/** Invalidates a sub-collection and the cost summary that aggregates it. */
function useRefresh(projectId: string, kind: string) {
  const client = useQueryClient();
  return () => {
    void client.invalidateQueries({ queryKey: projectKeys.sub(projectId, kind) });
    void client.invalidateQueries({ queryKey: projectKeys.sub(projectId, 'costs') });
  };
}

/** Paginated sub-collection of a project with its delete mutation. */
export function useSubList<T extends { id: string }, I>(
  projectId: string,
  kind: string,
  api: SubApi<T, I>,
  filters: Record<string, QueryValue> = {},
) {
  const pager = useCursorPagination(JSON.stringify(filters));
  const refresh = useRefresh(projectId, kind);
  const query = useQuery({
    queryKey: [...projectKeys.sub(projectId, kind), filters, pager.cursor],
    queryFn: ({ signal }) => api.list(projectId, { ...filters, cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const remove = useMutation({
    mutationFn: (id: string) => api.remove(projectId, id),
    onSuccess: refresh,
  });
  return { query, pager, remove };
}

/** Create (no `id`) or update mutation of a sub-collection item. */
export function useSubSave<T, I>(projectId: string, kind: string, api: SubApi<T, I>) {
  const refresh = useRefresh(projectId, kind);
  return useMutation({
    mutationFn: ({ id, input }: { id?: string; input: I }) =>
      id ? api.update(projectId, id, input) : api.create(projectId, input),
    onSuccess: refresh,
  });
}
