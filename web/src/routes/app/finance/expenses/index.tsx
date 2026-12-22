import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { ExpensesPage } from '../../../../features/finance/ExpensesPage';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/expenses/')({
  head: memberHead('finance.sections.expenses'),
  beforeLoad: guardAny([Permissions.expenseSubmit, Permissions.expenseApprove]),
  validateSearch: parseFinanceSearch,
  component: () => <ExpensesPage />,
});
