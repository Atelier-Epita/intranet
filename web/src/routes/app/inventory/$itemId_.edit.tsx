import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';

/** Retired edit page: the form now opens in a modal over the inventory list. */
export const Route = createFileRoute('/app/inventory/$itemId_/edit')({
  beforeLoad: (ctx) => {
    guard(Permissions.inventoryUpdate)(ctx);
    throw redirect({
      to: '/app/inventory',
      search: { modal: 'item-edit', id: ctx.params.itemId },
      replace: true,
    });
  },
});
