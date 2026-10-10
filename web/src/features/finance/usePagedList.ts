import { keepPreviousData, useQuery } from '@tanstack/react-query';
import type { Page, PageParams } from '../../api/types';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { PAGE_SIZE } from './queries';

/**
 * Cursor-paginated server list: the filters are part of the cache key and reset the cursor
 * when they change. Returns the query and the DataTable pagination props.
 */
export function usePagedList<T, F extends object>(
  key: readonly unknown[],
  filters: F,
  fetch: (params: F & PageParams, signal: AbortSignal) => Promise<Page<T>>,
  options: { enabled?: boolean; limit?: number } = {},
) {
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...key, filters, pager.cursor],
    queryFn: ({ signal }) =>
      fetch({ ...filters, cursor: pager.cursor, limit: options.limit ?? PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
    enabled: options.enabled ?? true,
  });
  return { query, pagination: pager.props(query.data?.next_cursor) };
}
