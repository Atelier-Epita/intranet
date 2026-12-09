import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../app/guard';
import { SalesLayout } from '../../features/sales/SalesLayout';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/sales')({
  beforeLoad: guardAny([
    Permissions.salesProductRead,
    Permissions.salesOrderRead,
    Permissions.salesPromotionRead,
    Permissions.salesItemRead,
  ]),
  component: SalesLayout,
});
