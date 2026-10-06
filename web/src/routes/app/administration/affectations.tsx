import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AssignmentsPage } from '../../../features/admin/AssignmentsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/affectations')({
  beforeLoad: guard(Permissions.rolesRead),
  component: AssignmentsPage,
});
