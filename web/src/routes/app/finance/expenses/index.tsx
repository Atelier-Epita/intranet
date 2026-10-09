import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { ExpensesPage } from '../../../../features/finance/ExpensesPage';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/expenses/')({
  beforeLoad: guardAny([Permissions.expenseSubmit, Permissions.expenseApprove]),
  validateSearch: parseFinanceSearch,
  component: () => <ExpensesPage />,
});
