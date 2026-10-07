import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartiesPage } from '../../../../features/finance/PartiesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/fournisseurs/')({
  beforeLoad: guard(Permissions.supplierRead),
  component: () => <PartiesPage party="suppliers" />,
});
