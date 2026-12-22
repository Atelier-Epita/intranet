import { createFileRoute } from '@tanstack/react-router';
import { AdminHome } from '../../../features/admin/AdminLayout';
import { memberHead } from '../../../lib/head';

export const Route = createFileRoute('/app/admin/')({
  head: memberHead('app.modules.admin'),
  component: AdminHome,
});
