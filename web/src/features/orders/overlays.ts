import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

/** Order slide-out (`?panel=order&id=…&tab=…`). */
export function useOrderPanel() {
  return useRouteOverlay('order', { param: 'panel', keys: ['tab'] });
}

/** Work on one operation (`?panel=todo&id=…&operation=…`). */
export function useTodoPanel() {
  return useRouteOverlay('todo', { param: 'panel', keys: ['operation'] });
}

export interface OrdersSearch {
  view?: string;
  panel?: string;
  modal?: string;
  id?: string;
  tab?: string;
  operation?: string;
}

/** Keeps the search parameters of the orders page. */
export function parseOrdersSearch(search: Record<string, unknown>): OrdersSearch {
  const out: OrdersSearch = {};
  for (const key of ['view', 'panel', 'modal', 'id', 'tab', 'operation'] as const) {
    const value = search[key];
    if (typeof value === 'string' && value) out[key] = value;
  }
  return out;
}
