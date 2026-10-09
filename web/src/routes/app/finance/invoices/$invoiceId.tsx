import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the slide-out of the list. */
export const Route = createFileRoute('/app/finance/invoices/$invoiceId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/finance/invoices',
      search: { panel: 'invoice', id: params.invoiceId },
      replace: true,
    });
  },
});
