import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { ProjectEditPage } from '../../../features/projects/ProjectFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projets/$projectId_/modifier')({
  beforeLoad: guardAny([Permissions.projectsRead, Permissions.projectsCreate]),
  component: ProjectEditRoute,
});

function ProjectEditRoute() {
  const { projectId } = Route.useParams();
  return <ProjectEditPage projectId={projectId} />;
}
