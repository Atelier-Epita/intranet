import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AllApiKeysPage } from '../../../features/admin/AllApiKeysPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/api-keys')({
  head: memberHead('admin.sections.apiKeys'),
  beforeLoad: guard(Permissions.apiKeysRead),
  validateSearch: parseAdminSearch,
  component: AllApiKeysPage,
});
