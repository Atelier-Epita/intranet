import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy edition page: redirects to the edition modal over the project slide-out. */
export const Route = createFileRoute('/app/projects/$projectId_/edit')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/projects',
      search: {
        panel: 'project',
        id: params.projectId,
        modal: 'project-edit',
        project: params.projectId,
      },
      replace: true,
    });
  },
});
