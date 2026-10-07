import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { InvoicesPage } from '../../../../features/finance/InvoicesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/factures/')({
  beforeLoad: guard(Permissions.invoiceRead),
  component: () => <InvoicesPage />,
});
