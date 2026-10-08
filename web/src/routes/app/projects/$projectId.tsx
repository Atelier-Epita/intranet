import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy project page: redirects to the project slide-out of the list. */
export const Route = createFileRoute('/app/projects/$projectId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/projects',
      search: { panel: 'project', id: params.projectId },
      replace: true,
    });
  },
});
