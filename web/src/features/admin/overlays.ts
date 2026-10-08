import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

export const ROLE_TABS = ['overview', 'grants', 'assignments'] as const;
export type RoleTab = (typeof ROLE_TABS)[number];

/** Search parameters shared by the administration pages (overlays only). */
export interface AdminSearch {
  /** Slide-out (`role`) with its `id` and active `tab`. */
  panel?: string;
  id?: string;
  tab?: string;
  /** Modal name; `item` is the edited item (`new` to create one). */
  modal?: string;
  item?: string;
}

/** Parses the overlay search parameters of an administration route. */
export function parseAdminSearch(search: Record<string, unknown>): AdminSearch {
  const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);
  return {
    panel: str(search.panel),
    id: str(search.id),
    tab: str(search.tab),
    modal: str(search.modal),
    item: str(search.item),
  };
}

/** Role slide-out: `?panel=role&id=<role>&tab=<tab>`. */
export function useRolePanel() {
  return useRouteOverlay('role', { param: 'panel', keys: ['tab'] });
}

/**
 * Form modal of an administration item: `?modal=<name>&item=<id|new>`; `item` keeps the `id`
 * of a slide-out underneath when closed.
 */
export function useItemModal(name: string) {
  return useRouteOverlay(name, { idKey: 'item' });
}
