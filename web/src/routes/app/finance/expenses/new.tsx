import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { ExpenseFormPage } from '../../../../features/finance/ExpenseFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/expenses/new')({
  beforeLoad: guard(Permissions.expenseSubmit),
  component: () => <ExpenseFormPage />,
});
