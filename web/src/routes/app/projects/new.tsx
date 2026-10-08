import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy creation page: redirects to the creation modal of the projects list. */
export const Route = createFileRoute('/app/projects/new')({
  beforeLoad: () => {
    throw redirect({ to: '/app/projects', search: { modal: 'project-new' }, replace: true });
  },
});
