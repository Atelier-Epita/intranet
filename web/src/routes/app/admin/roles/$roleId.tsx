import { createFileRoute, redirect } from '@tanstack/react-router';

/** Legacy role page: redirects to the role slide-out of the roles list. */
export const Route = createFileRoute('/app/admin/roles/$roleId')({
  beforeLoad: ({ params }) => {
    throw redirect({
      to: '/app/admin/roles',
      search: { panel: 'role', id: params.roleId },
      replace: true,
    });
  },
});
