import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { NotificationsAdminPage } from '../../../features/notifications/NotificationsAdminPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/notifications')({
  head: memberHead('admin.sections.notifications'),
  beforeLoad: guardAny([Permissions.webhookManage, Permissions.broadcastSend]),
  validateSearch: parseAdminSearch,
  component: NotificationsAdminPage,
});
