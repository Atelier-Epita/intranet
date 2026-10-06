import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AllApiKeysPage } from '../../../features/admin/AllApiKeysPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/cles-api')({
  beforeLoad: guard(Permissions.apiKeysRead),
  component: AllApiKeysPage,
});
