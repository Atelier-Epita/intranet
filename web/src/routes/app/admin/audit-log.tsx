import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AuditPage } from '../../../features/admin/AuditPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/audit-log')({
  beforeLoad: guard(Permissions.auditRead),
  validateSearch: parseAdminSearch,
  component: AuditPage,
});
