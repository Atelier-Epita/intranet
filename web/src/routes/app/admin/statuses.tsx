import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { StatusesPage } from '../../../features/admin/StatusesPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/statuses')({
  head: memberHead('admin.sections.statuses'),
  beforeLoad: guard(Permissions.statusesManage),
  validateSearch: parseAdminSearch,
  component: StatusesPage,
});
