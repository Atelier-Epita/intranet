import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PartyFormPage } from '../../../../features/finance/PartyFormPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/customers/$partyId')({
  beforeLoad: guard(Permissions.customerRead),
  component: RouteComponent,
});

function RouteComponent() {
  const { partyId } = Route.useParams();
  return <PartyFormPage key={partyId} party="customers" id={partyId} />;
}
