import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../app/guard';
import { SalesLayout } from '../../features/sales/SalesLayout';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/sales')({
  beforeLoad: guard(Permissions.salesProductRead),
  component: SalesLayout,
});
