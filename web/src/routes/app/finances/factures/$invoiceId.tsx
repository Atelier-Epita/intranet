import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { InvoiceDetailPage } from '../../../../features/finance/InvoiceDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/factures/$invoiceId')({
  beforeLoad: guard(Permissions.invoiceRead),
  component: RouteComponent,
});

function RouteComponent() {
  const { invoiceId } = Route.useParams();
  return <InvoiceDetailPage key={invoiceId} id={invoiceId} />;
}
