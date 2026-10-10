import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy page: redirects to the edition modal of the list. */
export const Route = createFileRoute('/app/finance/suppliers/$partyId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/finance/suppliers',
      search: { modal: 'party', id: params.partyId },
      replace: true,
    });
  },
});
