import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy creation page: redirects to the creation modal of the planning. */
export const Route = createFileRoute('/app/events/new')({
  beforeLoad: () => {
    throw redirect({ to: '/app/events', search: { modal: 'event-new' }, replace: true });
  },
});
