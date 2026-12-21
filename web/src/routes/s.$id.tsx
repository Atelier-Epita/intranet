import { createFileRoute, redirect } from '@tanstack/react-router';

/** Public short link URL; the intranet route handles login and resolution. */
export const Route = createFileRoute('/s/$id')({
  beforeLoad: ({ params }) => {
    throw redirect({ to: '/app/s/$id', params: { id: params.id }, replace: true });
  },
});
