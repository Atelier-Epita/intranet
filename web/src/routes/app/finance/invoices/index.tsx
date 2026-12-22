import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { InvoicesPage } from '../../../../features/finance/InvoicesPage';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/invoices/')({
  head: memberHead('finance.sections.invoices'),
  beforeLoad: guard(Permissions.invoiceRead),
  validateSearch: parseFinanceSearch,
  component: () => <InvoicesPage />,
});
