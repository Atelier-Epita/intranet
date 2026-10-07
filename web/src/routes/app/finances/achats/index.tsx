import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { PurchasesPage } from '../../../../features/finance/PurchasesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/achats/')({
  beforeLoad: guardAny([
    Permissions.purchaseRead,
    Permissions.purchaseRequest,
    Permissions.purchaseApprove,
  ]),
  component: () => <PurchasesPage />,
});
