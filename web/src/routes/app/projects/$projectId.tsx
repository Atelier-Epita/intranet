import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { ProjectDetailPage } from '../../../features/projects/ProjectDetailPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/projects/$projectId')({
  beforeLoad: guardAny([Permissions.projectsRead, Permissions.projectsCreate]),
  component: ProjectRoute,
});

function ProjectRoute() {
  const { projectId } = Route.useParams();
  return <ProjectDetailPage key={projectId} projectId={projectId} />;
}
