import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { InventoryPage } from '../../../features/inventory/InventoryPage';
import { Permissions } from '../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export const Route = createFileRoute('/app/inventaire/')({
  beforeLoad: guard(Permissions.inventoryRead),
  validateSearch: (search: Record<string, unknown>): { site?: string; location?: string } => ({
    site: str(search.site),
    location: str(search.location),
  }),
  component: InventoryRoute,
});

function InventoryRoute() {
  const { site, location } = Route.useSearch();
  return <InventoryPage key={`${site}-${location}`} initial={{ site, location }} />;
}
