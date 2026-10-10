import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the creation modal of the list. */
export const Route = createFileRoute('/app/finance/customers/new')({
  beforeLoad: () => {
    throw redirect({
      to: '/app/finance/customers',
      search: { modal: 'party', id: 'new' },
      replace: true,
    });
  },
});
