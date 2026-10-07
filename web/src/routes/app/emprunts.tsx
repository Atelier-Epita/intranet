import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../app/guard';
import { ModulePage } from '../../app/ModulePage';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/emprunts')({
  beforeLoad: guard(Permissions.borrowingRead),
  component: () => <ModulePage module="borrowing" />,
});
