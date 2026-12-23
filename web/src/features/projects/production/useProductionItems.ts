import {
  type UseQueryResult,
  useMutation,
  useQueries,
  useQueryClient,
} from '@tanstack/react-query';
import { listItems } from '../../../api/projectProduction';
import type { ItemFilters, ProductionItem } from '../../../api/projectProductionTypes';
import type { TreeBranch } from '../../../components/tree/TreeRow';
import { productionKeys } from './queries';

const PAGE = 25;
const MAX_PAGE = 200;

/** A list of items the tree reads page by page. */
export interface ItemSource {
  /** Unique by filters. */
  key: string;
  filters: ItemFilters;
  /** Lines whose items are left out (items the order no longer asks for). */
  without?: readonly string[];
}

interface Loaded {
  items: ProductionItem[];
  /** Items read, with the ones left out. */
  read: number;
  next_cursor?: string;
}

/** Pages from `from` until `wanted` items were read, kept or not, or the last page. */
async function load(
  project: string,
  { filters, without }: ItemSource,
  wanted: number,
  signal?: AbortSignal,
  from?: Loaded,
): Promise<Loaded> {
  const items = [...(from?.items ?? [])];
  let read = from?.read ?? 0;
  let cursor = from?.next_cursor;
  do {
    const limit = without ? MAX_PAGE : Math.min(MAX_PAGE, Math.max(PAGE, wanted - read));
    const page = await listItems(project, { ...filters, limit, cursor }, signal);
    items.push(
      ...(without ? page.items.filter((i) => !without.includes(i.line_id ?? '')) : page.items),
    );
    read += page.items.length;
    cursor = page.next_cursor || undefined;
  } while (cursor && read < wanted);
  return { items, read, next_cursor: cursor };
}

const combine = (results: UseQueryResult<Loaded>[]) =>
  results.map(({ data, status, error, refetch }) => ({ data, status, error, refetch }));

/** Items of the open rows of the production tree; rows sharing a source read it once. */
export function useProductionItems(project: string, open: readonly ItemSource[]) {
  const client = useQueryClient();
  const sources = [...new Map(open.map((s) => [s.key, s])).values()];
  const keyOf = (source: ItemSource) => productionKeys.items(project, source.key);
  const results = useQueries({
    queries: sources.map((source) => ({
      queryKey: keyOf(source),
      // A refresh reads again as many items as before.
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        load(
          project,
          source,
          Math.max(1, client.getQueryData<Loaded>(keyOf(source))?.read ?? 0),
          signal,
        ),
    })),
    combine,
  });
  const more = useMutation({
    mutationFn: async (source: ItemSource) => {
      const from = client.getQueryData<Loaded>(keyOf(source));
      if (!from?.next_cursor) return;
      const next = await load(project, source, from.read + 1, undefined, from);
      client.setQueryData(keyOf(source), next);
    },
  });
  const byKey = new Map(sources.map((source, i) => [source.key, results[i]]));

  return {
    items: (source: ItemSource) => byKey.get(source.key)?.data?.items ?? [],
    /** Number of items gone through without a match, while there are more to read. */
    searched(source: ItemSource): number {
      const data = byKey.get(source.key)?.data;
      return data?.next_cursor && data.items.length === 0 ? data.read : 0;
    },
    branch(source: ItemSource): TreeBranch | undefined {
      const result = byKey.get(source.key);
      if (!result) return undefined;
      const mine = more.variables?.key === source.key;
      if (more.isError && mine) {
        return { status: 'error', error: more.error, onRetry: () => more.mutate(source) };
      }
      return {
        status: result.status,
        error: result.error,
        onRetry: () => void result.refetch(),
        hasMore: Boolean(result.data?.next_cursor),
        onLoadMore: () => more.mutate(source),
        isLoadingMore: more.isPending && mine,
      };
    },
  };
}

/** Every item matching the filters, for the actions on a whole line (at most `max`). */
export async function readAllItems(
  project: string,
  filters: ItemFilters,
  max: number,
  signal?: AbortSignal,
): Promise<ProductionItem[]> {
  const { items } = await load(project, { key: '', filters }, max, signal);
  return items.slice(0, max);
}
