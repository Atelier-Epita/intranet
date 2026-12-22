import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';
import { searchText } from '../../../lib/searchText';

/** Retired item page: the item now opens in a slide-out of the inventory list. */
export const Route = createFileRoute('/app/inventory/$itemId')({
  beforeLoad: (ctx) => {
    guard(Permissions.inventoryRead)(ctx);
    const tab = (ctx.search as { tab?: unknown }).tab;
    throw redirect({
      to: '/app/inventory',
      search: {
        panel: 'item',
        id: ctx.params.itemId,
        tab: searchText(tab),
      },
      replace: true,
    });
  },
});
