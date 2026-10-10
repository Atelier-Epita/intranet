import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy creation page: redirects to the creation modal of the members list. */
export const Route = createFileRoute('/app/members/new')({
  beforeLoad: () => {
    throw redirect({ to: '/app/members', search: { modal: 'member-new' }, replace: true });
  },
});
