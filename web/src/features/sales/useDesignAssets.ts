import { useQueries } from '@tanstack/react-query';
import { listAssets } from '../../api/sales';
import type { Order } from '../../api/salesTypes';
import type { DesignAsset } from './designForm';

/** The assets (files) of the products sold in an order, which are the designs it can use. */
export function useDesignAssets(order: Order | undefined): DesignAsset[] {
  const products = [
    ...new Set((order?.lines ?? []).map((l) => l.product_id).filter(Boolean)),
  ] as string[];
  const results = useQueries({
    queries: products.map((id) => ({
      queryKey: ['sales', 'assets', 'of', id],
      queryFn: ({ signal }: { signal: AbortSignal }) => listAssets(id, { limit: 100 }, signal),
    })),
  });
  return results.flatMap((r) => (r.data?.items ?? []).map((a) => ({ id: a.id, name: a.name })));
}
