import { useQuery } from '@tanstack/react-query';
import { getOrder, getProduct, listCategories } from '../../api/sales';
import { salesKeys } from './access';

const STALE = 5 * 60_000;

/** Every category, for selects and to resolve a category id. */
export function useAllCategories({
  enabled = true,
  staleTime,
}: {
  enabled?: boolean;
  staleTime?: number;
} = {}) {
  const query = useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => listCategories({ limit: 200 }, signal),
    enabled,
    // An explicit undefined would replace the default of the client.
    ...(staleTime !== undefined && { staleTime }),
  });
  return query.data?.items ?? [];
}

/** Product named by a line or a component; nothing is requested without an id. */
export function useProduct(id: string, { retry }: { retry?: false } = {}) {
  const query = useQuery({
    queryKey: salesKeys.product(id),
    queryFn: ({ signal }) => getProduct(id, signal),
    enabled: id !== '',
    staleTime: STALE,
    ...(retry === false && { retry }),
  });
  return query.data;
}

export function useOrder(id: string) {
  const query = useQuery({
    queryKey: salesKeys.order(id),
    queryFn: ({ signal }) => getOrder(id, signal),
  });
  return query.data;
}
