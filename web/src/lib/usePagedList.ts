import { keepPreviousData, type QueryKey, useQuery } from '@tanstack/react-query';
import type { Page, PageParams } from '../api/types';
import { useCursorPagination } from './useCursorPagination';

/** Rows requested by default on list pages. */
const PAGE_SIZE = 25;

export interface PagedListOptions {
  enabled?: boolean;
  /** Page size; `null` sends no limit and keeps the default of the API. */
  limit?: number | null;
}

/**
 * Cursor-paginated server list, to spread on a table: `<DataTable {...list} columns={…} />`.
 * The filters are part of the cache key; a new key or new filters go back to the first page.
 */
export function usePagedList<T, F extends object>(
  key: QueryKey,
  filters: F,
  fetch: (params: F & PageParams, signal: AbortSignal) => Promise<Page<T>>,
  { enabled = true, limit = PAGE_SIZE }: PagedListOptions = {},
) {
  const pager = useCursorPagination(JSON.stringify([key, filters]));
  const query = useQuery({
    queryKey: [...key, filters, pager.cursor],
    queryFn: ({ signal }) =>
      fetch({ ...filters, cursor: pager.cursor, limit: limit ?? undefined }, signal),
    placeholderData: keepPreviousData,
    enabled,
  });
  return { query, pagination: pager.props(query.data?.next_cursor) };
}
