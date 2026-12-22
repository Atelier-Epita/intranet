import { createFileRoute } from '@tanstack/react-router';
import { DashboardPage } from '../../../features/finance/DashboardPage';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { memberHead } from '../../../lib/head';

export const Route = createFileRoute('/app/finance/')({
  head: memberHead('finance.dashboard.title'),
  validateSearch: parseFinanceSearch,
  component: () => <DashboardPage />,
});
