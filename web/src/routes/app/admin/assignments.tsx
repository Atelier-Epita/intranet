import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AssignmentsPage } from '../../../features/admin/AssignmentsPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/assignments')({
  head: memberHead('admin.sections.assignments'),
  beforeLoad: guard(Permissions.rolesRead),
  validateSearch: parseAdminSearch,
  component: AssignmentsPage,
});
