import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseProjectsSearch } from '../../../features/projects/overlays';
import { ProjectsPage } from '../../../features/projects/ProjectsPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projects/')({
  head: memberHead('projects.title'),
  beforeLoad: guardAny([
    Permissions.projectsRead,
    Permissions.projectsCreate,
    // The label of an item opens here.
    Permissions.projectItemRead,
  ]),
  validateSearch: parseProjectsSearch,
  component: ProjectsPage,
});
