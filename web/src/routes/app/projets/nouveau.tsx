import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { ProjectCreatePage } from '../../../features/projects/ProjectFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projets/nouveau')({
  beforeLoad: guard(Permissions.projectsCreate),
  component: ProjectCreatePage,
});
