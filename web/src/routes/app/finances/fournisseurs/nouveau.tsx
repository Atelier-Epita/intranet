import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartyFormPage } from '../../../../features/finance/PartyFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/fournisseurs/nouveau')({
  beforeLoad: guard(Permissions.supplierCreate),
  component: () => <PartyFormPage party="suppliers" />,
});
