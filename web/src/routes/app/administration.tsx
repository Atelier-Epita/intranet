import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../app/guard';
import { ModulePage } from '../../app/ModulePage';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/administration')({
  beforeLoad: guard(Permissions.rolesRead),
  component: () => <ModulePage module="admin" />,
});
