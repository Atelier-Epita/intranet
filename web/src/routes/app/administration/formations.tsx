import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { TrainingTypesPage } from '../../../features/admin/TrainingTypesPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/administration/formations')({
  beforeLoad: guard(Permissions.trainingsManage),
  component: TrainingTypesPage,
});
