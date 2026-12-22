import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { OrdersPage } from '../../../features/sales/OrdersPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/orders')({
  head: memberHead('sales.sections.orders'),
  beforeLoad: guard(Permissions.salesOrderRead),
  validateSearch: parseSalesSearch,
  component: OrdersPage,
});
