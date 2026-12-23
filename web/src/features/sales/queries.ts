import { queryOptions, useQuery } from '@tanstack/react-query';
import {
  getEffectiveCategory,
  getOrder,
  getProduct,
  getProductConfiguration,
  listCategories,
} from '../../api/sales';
import type { Category } from '../../api/salesTypes';
import { salesKeys } from './access';

const STALE = 5 * 60_000;

/** Reads every page of the categories. */
async function allCategories(signal: AbortSignal): Promise<Category[]> {
  const out: Category[] = [];
  let cursor: string | undefined;
  do {
    const page = await listCategories({ limit: 200, cursor }, signal);
    out.push(...page.items);
    cursor = page.next_cursor || undefined;
  } while (cursor);
  return out;
}

const NONE: Category[] = [];

/** Every category, with the state of the request. */
export function useCategoriesQuery({
  enabled = true,
  staleTime,
}: {
  enabled?: boolean;
  staleTime?: number;
} = {}) {
  return useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => allCategories(signal),
    enabled,
    // An explicit undefined would replace the default of the client.
    ...(staleTime !== undefined && { staleTime }),
  });
}

/** Every category, for selects and to resolve a category id. */
export function useAllCategories(options?: { enabled?: boolean; staleTime?: number }): Category[] {
  return useCategoriesQuery(options).data ?? NONE;
}

export const effectiveQuery = (id: string) =>
  queryOptions({
    queryKey: salesKeys.effective(id),
    queryFn: ({ signal }) => getEffectiveCategory(id, signal),
    enabled: id !== '',
  });

/** Settings of a category with the inherited ones; nothing is requested without an id. */
export const useEffectiveCategory = (id: string) => useQuery(effectiveQuery(id));

export const configurationQuery = (id: string) =>
  queryOptions({
    queryKey: salesKeys.configuration(id),
    queryFn: ({ signal }) => getProductConfiguration(id, signal),
    enabled: id !== '',
  });

/** Fields and option groups to offer when selling a product, inherited ones included. */
export const useProductConfiguration = (id: string) => useQuery(configurationQuery(id));

export const productQuery = (id: string) =>
  queryOptions({
    queryKey: salesKeys.product(id),
    queryFn: ({ signal }) => getProduct(id, signal),
    enabled: id !== '',
    staleTime: STALE,
  });

/** Product named by a line or a component; nothing is requested without an id. */
export function useProduct(id: string, { retry }: { retry?: false } = {}) {
  return useQuery({ ...productQuery(id), ...(retry === false && { retry }) }).data;
}

export function useOrder(id: string) {
  const query = useQuery({
    queryKey: salesKeys.order(id),
    queryFn: ({ signal }) => getOrder(id, signal),
    enabled: id !== '',
  });
  return query.data;
}
