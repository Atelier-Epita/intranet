import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { ExpensesPage } from '../../../../features/finance/ExpensesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/notes-de-frais/')({
  beforeLoad: guardAny([Permissions.expenseSubmit, Permissions.expenseApprove]),
  component: () => <ExpensesPage />,
});
