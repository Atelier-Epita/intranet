import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the creation modal of the list. */
export const Route = createFileRoute('/app/finance/invoices/new')({
  beforeLoad: () => {
    throw redirect({
      to: '/app/finance/invoices',
      search: { modal: 'invoice-edit', doc: 'new' },
      replace: true,
    });
  },
});
