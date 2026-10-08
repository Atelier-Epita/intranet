import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { OrganizationPage } from '../../../features/admin/OrganizationPage';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/organization')({
  beforeLoad: guardAny([Permissions.organizationUpdate, Permissions.sitesManage]),
  validateSearch: parseAdminSearch,
  component: OrganizationPage,
});
