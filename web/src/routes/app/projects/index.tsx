import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseProjectsSearch } from '../../../features/projects/overlays';
import { ProjectsPage } from '../../../features/projects/ProjectsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projects/')({
  beforeLoad: guardAny([Permissions.projectsRead, Permissions.projectsCreate]),
  validateSearch: parseProjectsSearch,
  component: ProjectsPage,
});
