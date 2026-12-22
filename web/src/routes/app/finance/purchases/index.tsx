import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { PurchasesPage } from '../../../../features/finance/PurchasesPage';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/purchases/')({
  head: memberHead('finance.sections.purchases'),
  beforeLoad: guardAny([
    Permissions.purchaseRead,
    Permissions.purchaseRequest,
    Permissions.purchaseApprove,
  ]),
  validateSearch: parseFinanceSearch,
  component: () => <PurchasesPage />,
});
