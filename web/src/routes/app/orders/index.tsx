import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { OrdersPage } from '../../../features/orders/OrdersPage';
import { parseOrdersSearch } from '../../../features/orders/overlays';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/orders/')({
  beforeLoad: guard(Permissions.ordersRead),
  validateSearch: parseOrdersSearch,
  component: OrdersPage,
});
