import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { Permissions } from '../../../../lib/permissions';

/** Retired person page: the person now opens in a slide-out of the people list. */
export const Route = createFileRoute('/app/borrowing/people/$personId')({
  beforeLoad: (ctx) => {
    guard(Permissions.personManage)(ctx);
    throw redirect({
      to: '/app/borrowing/people',
      search: { panel: 'person', id: ctx.params.personId },
      replace: true,
    });
  },
});
