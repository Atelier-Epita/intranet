import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { InvoiceEditorPage } from '../../../../features/finance/InvoiceEditorPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/factures/nouvelle')({
  beforeLoad: guard(Permissions.invoiceCreate),
  component: () => <InvoiceEditorPage />,
});
