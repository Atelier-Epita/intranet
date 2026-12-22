import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { DashboardPage } from '../../../features/sales/DashboardPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/dashboard')({
  head: memberHead('sales.sections.dashboard'),
  beforeLoad: guard(Permissions.salesDashboardRead),
  component: DashboardPage,
});
