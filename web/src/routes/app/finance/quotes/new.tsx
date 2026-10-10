import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the creation modal of the list. */
export const Route = createFileRoute('/app/finance/quotes/new')({
  beforeLoad: () => {
    throw redirect({
      to: '/app/finance/quotes',
      search: { modal: 'quote-edit', doc: 'new' },
      replace: true,
    });
  },
});
