import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AuditPage } from '../../../features/admin/AuditPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/audit-log')({
  head: memberHead('admin.sections.audit'),
  beforeLoad: guard(Permissions.auditRead),
  validateSearch: parseAdminSearch,
  component: AuditPage,
});
