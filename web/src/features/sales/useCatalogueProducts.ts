import {
  type UseQueryResult,
  useMutation,
  useQueries,
  useQueryClient,
} from '@tanstack/react-query';
import { listProducts } from '../../api/sales';
import type { Product } from '../../api/salesTypes';
import type { TreeBranch } from '../../components/tree/TreeRow';
import { salesKeys } from './access';

const PAGE = 50;
const MAX_PAGE = 200;

interface Loaded {
  items: Product[];
  next_cursor?: string;
}

const keyOf = (category: string) => [...salesKeys.products(), 'tree', category] as const;

/** Pages of a category from `from` until `wanted` products are there, or the last page. */
async function load(
  category: string,
  wanted: number,
  signal?: AbortSignal,
  from?: Loaded,
): Promise<Loaded> {
  const items = [...(from?.items ?? [])];
  let cursor = from?.next_cursor;
  do {
    const limit = wanted - items.length > PAGE ? MAX_PAGE : PAGE;
    const page = await listProducts({ category_id: category, limit, cursor }, signal);
    items.push(...page.items);
    cursor = page.next_cursor || undefined;
  } while (cursor && items.length < wanted);
  return { items, next_cursor: cursor };
}

const combine = (results: UseQueryResult<Loaded>[]) =>
  results.map(({ data, status, error, refetch }) => ({ data, status, error, refetch }));

/** Products of the open categories of the tree (`none`: without a category), page by page. */
export function useCatalogueProducts(open: readonly string[]) {
  const client = useQueryClient();
  const results = useQueries({
    queries: open.map((category) => ({
      queryKey: keyOf(category),
      // A refresh reads again as many products as were shown.
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        load(category, client.getQueryData<Loaded>(keyOf(category))?.items.length ?? 0, signal),
    })),
    combine,
  });
  const more = useMutation({
    mutationFn: async (category: string) => {
      const from = client.getQueryData<Loaded>(keyOf(category));
      if (!from?.next_cursor) return;
      const next = await load(category, from.items.length + 1, undefined, from);
      client.setQueryData(keyOf(category), next);
    },
  });
  const byId = new Map(open.map((category, i) => [category, results[i]]));

  return {
    products: new Map(open.map((category, i) => [category, results[i]?.data?.items ?? []])),
    branch(category: string): TreeBranch | undefined {
      const result = byId.get(category);
      if (!result) return undefined;
      if (more.isError && more.variables === category) {
        return { status: 'error', error: more.error, onRetry: () => more.mutate(category) };
      }
      return {
        status: result.status,
        error: result.error,
        onRetry: () => void result.refetch(),
        hasMore: Boolean(result.data?.next_cursor),
        onLoadMore: () => more.mutate(category),
        isLoadingMore: more.isPending && more.variables === category,
      };
    },
    /** Reads every product of a category again. */
    loadAll: async (category: string) => (await load(category, Number.POSITIVE_INFINITY)).items,
  };
}
