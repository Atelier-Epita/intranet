import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';

/** Retired creation page: the form now opens in a modal over the inventory list. */
export const Route = createFileRoute('/app/inventory/new')({
  beforeLoad: (ctx) => {
    guard(Permissions.inventoryCreate)(ctx);
    throw redirect({ to: '/app/inventory', search: { modal: 'item-new' }, replace: true });
  },
});
