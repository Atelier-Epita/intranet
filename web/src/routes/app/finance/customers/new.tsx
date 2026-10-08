import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartyFormPage } from '../../../../features/finance/PartyFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/customers/new')({
  beforeLoad: guard(Permissions.customerCreate),
  component: () => <PartyFormPage party="customers" />,
});
