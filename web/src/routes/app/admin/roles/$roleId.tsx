import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { RoleDetailPage } from '../../../../features/admin/RoleDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/admin/roles/$roleId')({
  beforeLoad: guard(Permissions.rolesRead),
  component: RoleRoute,
});

function RoleRoute() {
  const { roleId } = Route.useParams();
  return <RoleDetailPage roleId={roleId} />;
}
