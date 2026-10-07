import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { ExpenseDetailPage } from '../../../../features/finance/ExpenseDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/notes-de-frais/$expenseId')({
  beforeLoad: guardAny([Permissions.expenseSubmit, Permissions.expenseApprove]),
  component: RouteComponent,
});

function RouteComponent() {
  const { expenseId } = Route.useParams();
  return <ExpenseDetailPage key={expenseId} id={expenseId} />;
}
