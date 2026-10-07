import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { OrganizationPage } from '../../../features/admin/OrganizationPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/organisation')({
  beforeLoad: guardAny([Permissions.organizationUpdate, Permissions.sitesManage]),
  component: OrganizationPage,
});
