import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { StatusesPage } from '../../../features/admin/StatusesPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/statuses')({
  beforeLoad: guard(Permissions.statusesManage),
  validateSearch: parseAdminSearch,
  component: StatusesPage,
});
