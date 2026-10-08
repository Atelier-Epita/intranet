import { isSearchType, type SearchType } from '../../api/search';
import type { SearchResult } from '../../api/types';

/** Decorative icon of each result type (labels come from i18n `search.types.*`). */
export const TYPE_ICONS: Record<SearchType, string> = {
  member: '👤',
  project: '🛠️',
  item: '🔧',
  location: '📍',
  event: '📅',
  sheet: '📋',
  customer: '🤝',
  supplier: '🏭',
  quote: '📝',
  invoice: '🧾',
  purchase: '🛒',
};

/** Icon of a result type (a neutral dot for unknown types). */
export function typeIcon(type: string): string {
  return isSearchType(type) ? TYPE_ICONS[type] : '•';
}

/** i18n key of a type label (plural, e.g. "Membres"). */
export function typeLabelKey(type: string): `search.types.${SearchType | 'other'}` {
  return isSearchType(type) ? `search.types.${type}` : 'search.types.other';
}

/** A result with its position in the flat (keyboard) order. */
export interface IndexedResult {
  item: SearchResult;
  index: number;
}

export interface ResultGroup {
  type: string;
  results: IndexedResult[];
}

/**
 * Groups results by type. Groups are ordered by their best-ranked result and keep the ranking
 * inside; `index` is the position in the flattened grouped list (keyboard navigation).
 */
export function groupResults(items: readonly SearchResult[]): ResultGroup[] {
  const byType = new Map<string, SearchResult[]>();
  for (const item of items) {
    byType.set(item.type, [...(byType.get(item.type) ?? []), item]);
  }
  let index = 0;
  return [...byType.keys()].map((type) => ({
    type,
    results: (byType.get(type) ?? []).map((item) => ({ item, index: index++ })),
  }));
}

/** Parses the `types` search parameter (comma list), keeping known types only. */
export function parseTypes(value: string | undefined): SearchType[] {
  return (value ?? '')
    .split(',')
    .map((t) => t.trim())
    .filter(isSearchType);
}

/** Link of the full results page. */
export function resultsHref(q: string, types: readonly string[] = []): string {
  const params = new URLSearchParams({ q: q.trim() });
  if (types.length) params.set('types', types.join(','));
  return `/app/search?${params.toString()}`;
}
