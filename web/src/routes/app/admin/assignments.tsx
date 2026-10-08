import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AssignmentsPage } from '../../../features/admin/AssignmentsPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/assignments')({
  beforeLoad: guard(Permissions.rolesRead),
  validateSearch: parseAdminSearch,
  component: AssignmentsPage,
});
