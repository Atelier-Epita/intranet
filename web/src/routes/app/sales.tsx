import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../app/guard';
import { SALES_PERMISSIONS } from '../../features/sales/access';
import { SalesLayout } from '../../features/sales/SalesLayout';

export const Route = createFileRoute('/app/sales')({
  beforeLoad: guardAny(SALES_PERMISSIONS),
  component: SalesLayout,
});
