import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { BudgetsPage } from '../../../features/finance/BudgetsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finances/budgets')({
  beforeLoad: guardAny([Permissions.budgetManage, Permissions.purchaseRead]),
  component: () => <BudgetsPage />,
});
