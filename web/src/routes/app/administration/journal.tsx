import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AuditPage } from '../../../features/admin/AuditPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/journal')({
  beforeLoad: guard(Permissions.auditRead),
  component: AuditPage,
});
