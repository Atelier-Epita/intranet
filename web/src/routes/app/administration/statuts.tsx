import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { StatusesPage } from '../../../features/admin/StatusesPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/statuts')({
  beforeLoad: guard(Permissions.statusesManage),
  component: StatusesPage,
});
