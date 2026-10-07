import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { ExpenseFormPage } from '../../../../features/finance/ExpenseFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/notes-de-frais/nouvelle')({
  beforeLoad: guard(Permissions.expenseSubmit),
  component: () => <ExpenseFormPage />,
});
