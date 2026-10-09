import { createFileRoute } from '@tanstack/react-router';
import { DashboardPage } from '../../../features/finance/DashboardPage';
import { parseFinanceSearch } from '../../../features/finance/overlays';

export const Route = createFileRoute('/app/finance/')({
  validateSearch: parseFinanceSearch,
  component: () => <DashboardPage />,
});
