import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the slide-out of the list. */
export const Route = createFileRoute('/app/finance/purchases/$purchaseId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/finance/purchases',
      search: { panel: 'purchase', id: params.purchaseId },
      replace: true,
    });
  },
});
