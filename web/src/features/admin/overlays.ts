import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { searchText } from '../../lib/searchText';

export const ROLE_TABS = ['overview', 'grants', 'assignments'] as const;
export type RoleTab = (typeof ROLE_TABS)[number];

/** Search parameters shared by the administration pages (overlays only). */
export interface AdminSearch {
  /** Details modal (`role`) with its `id` and active `tab`. */
  panel?: string;
  id?: string;
  tab?: string;
  /** Modal name; `item` is the edited item (`new` to create one). */
  modal?: string;
  item?: string;
}

/** Parses the overlay search parameters of an administration route. */
export function parseAdminSearch(search: Record<string, unknown>): AdminSearch {
  return {
    panel: searchText(search.panel),
    id: searchText(search.id),
    tab: searchText(search.tab),
    modal: searchText(search.modal),
    item: searchText(search.item),
  };
}

/** Role details: `?panel=role&id=<role>&tab=<tab>`. */
export function useRolePanel() {
  return useRouteOverlay('role', { param: 'panel', keys: ['tab'] });
}

/**
 * Form modal of an administration item: `?modal=<name>&item=<id|new>`; `item` keeps the `id`
 * of the details underneath when closed.
 */
export function useItemModal(name: string) {
  return useRouteOverlay(name, { idKey: 'item' });
}
