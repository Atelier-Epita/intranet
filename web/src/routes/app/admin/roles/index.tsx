import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { parseAdminSearch } from '../../../../features/admin/overlays';
import { RolesPage } from '../../../../features/admin/RolesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/admin/roles/')({
  beforeLoad: guard(Permissions.rolesRead),
  validateSearch: parseAdminSearch,
  component: RolesPage,
});
