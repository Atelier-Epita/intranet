import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { ProjectsPage } from '../../../features/projects/ProjectsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projects/')({
  beforeLoad: guardAny([Permissions.projectsRead, Permissions.projectsCreate]),
  component: ProjectsPage,
});
