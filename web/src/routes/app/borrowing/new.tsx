import { createFileRoute, redirect } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';

/** Retired creation page: the stepper now opens in a modal over the borrowing list. */
export const Route = createFileRoute('/app/borrowing/new')({
  beforeLoad: (ctx) => {
    guard(Permissions.borrowingCreate)(ctx);
    const add = (ctx.search as { add?: unknown }).add;
    throw redirect({
      to: '/app/borrowing',
      search: { modal: 'sheet-new', add: typeof add === 'string' ? add : undefined },
      replace: true,
    });
  },
});
