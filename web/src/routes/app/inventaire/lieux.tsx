import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { LocationsPage } from '../../../features/inventory/LocationsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/inventaire/lieux')({
  beforeLoad: guard(Permissions.locationRead),
  component: LocationsPage,
});
