import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../app/guard';
import { AdminLayout } from '../../features/admin/AdminLayout';
import { ADMIN_PERMISSIONS } from '../../features/admin/sections';

export const Route = createFileRoute('/app/administration')({
  beforeLoad: guardAny(ADMIN_PERMISSIONS),
  component: AdminLayout,
});
