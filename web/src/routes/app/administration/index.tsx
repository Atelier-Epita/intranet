import { createFileRoute } from '@tanstack/react-router';
import { AdminHome } from '../../../features/admin/AdminLayout';

export const Route = createFileRoute('/app/administration/')({
  component: AdminHome,
});
