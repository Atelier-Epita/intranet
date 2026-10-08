import { request } from './client';
import type { Page, SearchResult } from './types';

/** Indexed resource types, in the display order of grouped results. */
export const SEARCH_TYPES = [
  'member',
  'project',
  'item',
  'location',
  'event',
  'sheet',
  'customer',
  'supplier',
  'quote',
  'invoice',
  'purchase',
] as const;

export type SearchType = (typeof SEARCH_TYPES)[number];

/** Minimum query length accepted by the search service. */
export const SEARCH_MIN_CHARS = 2;

/** Maximum page size of the search service. */
export const SEARCH_MAX_LIMIT = 20;

export interface SearchOptions {
  types?: readonly string[];
  limit?: number;
  cursor?: string;
}

/** True for a known search type. */
export function isSearchType(value: string): value is SearchType {
  return (SEARCH_TYPES as readonly string[]).includes(value);
}

/** Fuzzy search across the resources readable by the user (best matches first). */
export function search(
  q: string,
  signal?: AbortSignal,
  { types, limit, cursor }: SearchOptions = {},
): Promise<Page<SearchResult>> {
  return request('/v1/search', {
    query: { q, types: types?.length ? types.join(',') : undefined, limit, cursor },
    signal,
  });
}
