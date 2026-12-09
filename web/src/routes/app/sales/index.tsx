import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { ProductsPage } from '../../../features/sales/ProductsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/')({
  beforeLoad: guard(Permissions.salesProductRead),
  validateSearch: parseSalesSearch,
  component: ProductsPage,
});
