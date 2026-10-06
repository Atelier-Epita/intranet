import { request } from './client';
import type { Page, SearchResult } from './types';

export function search(q: string, signal?: AbortSignal): Promise<Page<SearchResult>> {
  return request('/v1/search', { query: { q }, signal });
}
