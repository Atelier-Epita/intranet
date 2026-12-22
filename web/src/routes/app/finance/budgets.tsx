import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { BudgetsPage } from '../../../features/finance/BudgetsPage';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finance/budgets')({
  head: memberHead('finance.sections.budgets'),
  beforeLoad: guardAny([Permissions.budgetManage, Permissions.purchaseRead]),
  validateSearch: parseFinanceSearch,
  component: () => <BudgetsPage />,
});
