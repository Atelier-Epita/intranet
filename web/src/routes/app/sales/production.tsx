import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { ProductionPage } from '../../../features/sales/ProductionPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/production')({
  head: memberHead('sales.sections.production'),
  beforeLoad: guard(Permissions.salesItemRead),
  validateSearch: parseSalesSearch,
  component: ProductionPage,
});
