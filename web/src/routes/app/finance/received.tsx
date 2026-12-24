import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { ReceivedInvoicesPage } from '../../../features/finance/ReceivedInvoicesPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finance/received')({
  head: memberHead('finance.sections.received'),
  beforeLoad: guardAny([Permissions.receivedInvoiceRead]),
  validateSearch: parseFinanceSearch,
  component: () => <ReceivedInvoicesPage />,
});
