import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartyFormPage } from '../../../../features/finance/PartyFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/fournisseurs/$partyId')({
  beforeLoad: guard(Permissions.supplierRead),
  component: RouteComponent,
});

function RouteComponent() {
  const { partyId } = Route.useParams();
  return <PartyFormPage key={partyId} party="suppliers" id={partyId} />;
}
