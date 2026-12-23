import { createFileRoute, redirect } from '@tanstack/react-router';
import { parseSalesSearch, SALES_SECTIONS } from '../../../features/sales/access';
import { CatalogueHome } from '../../../features/sales/CatalogueHome';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/')({
  head: memberHead('sales.sections.products'),
  // The menu links here: users who cannot read products land on their first section.
  beforeLoad: ({ context: { can } }) => {
    if (can(Permissions.salesProductRead)) return;
    throw redirect({ to: SALES_SECTIONS.find((s) => can(s.permission))?.to ?? '/app' });
  },
  validateSearch: parseSalesSearch,
  component: CatalogueHome,
});
