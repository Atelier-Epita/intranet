import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseAdminSearch } from '../../../features/admin/overlays';
import { TrainingTypesPage } from '../../../features/admin/TrainingTypesPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/admin/trainings')({
  beforeLoad: guard(Permissions.trainingsManage),
  validateSearch: parseAdminSearch,
  component: TrainingTypesPage,
});
