import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';

/** Retired locations page: managed from the details of the inventory list. */
export const Route = createFileRoute('/app/inventory/locations')({
  beforeLoad: (ctx) => {
    guard(Permissions.locationRead)(ctx);
    throw redirect({ to: '/app/inventory', search: { panel: 'locations' }, replace: true });
  },
});
