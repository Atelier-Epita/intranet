import { createFileRoute } from '@tanstack/react-router';
import { DashboardPage } from '../../../features/finance/DashboardPage';

export const Route = createFileRoute('/app/finances/')({
  component: () => <DashboardPage />,
});
