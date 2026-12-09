import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { DashboardPage } from '../../../features/sales/DashboardPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/dashboard')({
  beforeLoad: guard(Permissions.salesDashboardRead),
  component: DashboardPage,
});
