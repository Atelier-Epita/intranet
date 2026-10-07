import { createFileRoute, redirect } from '@tanstack/react-router';

/** Public URL printed on labels; the intranet route handles login and resolution. */
export const Route = createFileRoute('/q/$code')({
  beforeLoad: ({ params }) => {
    throw redirect({ to: '/app/q/$code', params: { code: params.code }, replace: true });
  },
});
