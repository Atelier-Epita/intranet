import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PersonDetailPage } from '../../../../features/borrowing/PersonDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/emprunts/personnes/$personId')({
  beforeLoad: guard(Permissions.personManage),
  component: PersonRoute,
});

function PersonRoute() {
  const { personId } = Route.useParams();
  return <PersonDetailPage key={personId} personId={personId} />;
}
