import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { RolesPage } from '../../../../features/admin/RolesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/administration/roles/')({
  beforeLoad: guard(Permissions.rolesRead),
  component: RolesPage,
});
