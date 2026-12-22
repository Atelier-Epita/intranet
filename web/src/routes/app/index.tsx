import { createFileRoute } from '@tanstack/react-router';
import { DashboardPage } from '../../features/dashboard/DashboardPage';
import { memberHead } from '../../lib/head';

export const Route = createFileRoute('/app/')({
  head: memberHead('app.modules.dashboard'),
  component: DashboardPage,
});
