import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { InvoiceEditorPage } from '../../../../features/finance/InvoiceEditorPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/invoices/new')({
  beforeLoad: guard(Permissions.invoiceCreate),
  component: () => <InvoiceEditorPage />,
});
