import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PurchaseFormPage } from '../../../../features/finance/PurchaseFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/achats/nouveau')({
  beforeLoad: guard(Permissions.purchaseRequest),
  component: () => <PurchaseFormPage />,
});
