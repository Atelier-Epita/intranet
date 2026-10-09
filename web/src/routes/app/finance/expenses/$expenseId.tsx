import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the slide-out of the list. */
export const Route = createFileRoute('/app/finance/expenses/$expenseId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/finance/expenses',
      search: { panel: 'expense', id: params.expenseId },
      replace: true,
    });
  },
});
