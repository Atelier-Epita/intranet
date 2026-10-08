import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy edition page: redirects to the edition modal of the planning. */
export const Route = createFileRoute('/app/events/$eventId_/edit')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/events',
      search: { modal: 'event-edit', id: params.eventId },
      replace: true,
    });
  },
});
