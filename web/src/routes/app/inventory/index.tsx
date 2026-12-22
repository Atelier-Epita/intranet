import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { InventoryPage } from '../../../features/inventory/InventoryPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';
import { searchText } from '../../../lib/searchText';

/** Inventory list state in the URL: initial filters and the open overlay. */
export interface InventorySearch {
  site?: string;
  location?: string;
  /** `item-new`, `item-edit` (with `id`) or `import`. */
  modal?: string;
  /** `item` or `location` (with `id` and `tab`), or `locations`. */
  panel?: string;
  id?: string;
  tab?: string;
}

export const Route = createFileRoute('/app/inventory/')({
  head: memberHead('inventory.title'),
  beforeLoad: guard(Permissions.inventoryRead),
  validateSearch: (search: Record<string, unknown>): InventorySearch => ({
    site: searchText(search.site),
    location: searchText(search.location),
    modal: searchText(search.modal),
    panel: searchText(search.panel),
    id: searchText(search.id),
    tab: searchText(search.tab),
  }),
  component: InventoryRoute,
});

function InventoryRoute() {
  const { site, location } = Route.useSearch();
  return <InventoryPage key={`${site}-${location}`} initial={{ site, location }} />;
}
