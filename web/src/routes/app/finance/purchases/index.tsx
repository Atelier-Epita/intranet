import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { PurchasesPage } from '../../../../features/finance/PurchasesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/purchases/')({
  beforeLoad: guardAny([
    Permissions.purchaseRead,
    Permissions.purchaseRequest,
    Permissions.purchaseApprove,
  ]),
  validateSearch: parseFinanceSearch,
  component: () => <PurchasesPage />,
});
