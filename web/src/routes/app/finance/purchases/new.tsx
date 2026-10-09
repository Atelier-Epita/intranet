import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the creation modal of the list. */
export const Route = createFileRoute('/app/finance/purchases/new')({
  beforeLoad: () => {
    throw redirect({
      to: '/app/finance/purchases',
      search: { modal: 'purchase-edit', doc: 'new' },
      replace: true,
    });
  },
});
