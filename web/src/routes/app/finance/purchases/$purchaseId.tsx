import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { PurchaseDetailPage } from '../../../../features/finance/PurchaseDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/purchases/$purchaseId')({
  beforeLoad: guardAny([
    Permissions.purchaseRead,
    Permissions.purchaseRequest,
    Permissions.purchaseApprove,
  ]),
  component: RouteComponent,
});

function RouteComponent() {
  const { purchaseId } = Route.useParams();
  return <PurchaseDetailPage key={purchaseId} id={purchaseId} />;
}
