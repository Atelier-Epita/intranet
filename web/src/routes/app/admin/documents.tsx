import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { DocumentsAdminPage } from '../../../features/documents/DocumentsAdminPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/documents')({
  head: memberHead('admin.sections.documents'),
  beforeLoad: guard(Permissions.documentsManage),
  validateSearch: parseAdminSearch,
  component: DocumentsAdminPage,
});
