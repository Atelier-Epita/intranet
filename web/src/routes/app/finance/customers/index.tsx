import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartiesPage } from '../../../../features/finance/PartiesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/customers/')({
  beforeLoad: guard(Permissions.customerRead),
  component: () => <PartiesPage party="customers" />,
});
