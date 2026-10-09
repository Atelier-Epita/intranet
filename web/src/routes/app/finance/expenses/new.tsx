import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the creation modal of the list. */
export const Route = createFileRoute('/app/finance/expenses/new')({
  beforeLoad: () => {
    throw redirect({
      to: '/app/finance/expenses',
      search: { modal: 'expense-edit', doc: 'new' },
      replace: true,
    });
  },
});
