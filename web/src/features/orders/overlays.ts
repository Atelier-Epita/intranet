import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

/** Order slide-out (`?panel=order&id=…&tab=…`). */
export function useOrderPanel() {
  return useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
}

/** One garment to work on (`?panel=garment&id=…&item=…`). */
export function useGarmentPanel() {
  return useRouteOverlay('garment', { param: 'panel', keys: ['item'] });
}

export interface OrdersSearch {
  view?: string;
  panel?: string;
  modal?: string;
  id?: string;
  tab?: string;
  item?: string;
}

/** Keeps the search parameters of the orders page. */
export function parseOrdersSearch(search: Record<string, unknown>): OrdersSearch {
  const out: OrdersSearch = {};
  for (const key of ['view', 'panel', 'modal', 'id', 'tab', 'item'] as const) {
    const value = search[key];
    if (typeof value === 'string' && value) out[key] = value;
  }
  return out;
}
