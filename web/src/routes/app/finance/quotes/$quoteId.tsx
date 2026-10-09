import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the slide-out of the list. */
export const Route = createFileRoute('/app/finance/quotes/$quoteId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/finance/quotes',
      search: { panel: 'quote', id: params.quoteId },
      replace: true,
    });
  },
});
