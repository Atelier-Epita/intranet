import { createFileRoute, redirect } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { Permissions } from '../../../lib/permissions';
import { searchText } from '../../../lib/searchText';

/** Retired sheet page: the sheet now opens in a slide-out of the borrowing list. */
export const Route = createFileRoute('/app/borrowing/$sheetId')({
  beforeLoad: (ctx) => {
    guardAny([
      Permissions.borrowingRead,
      Permissions.borrowingCreate,
      Permissions.borrowingApprove,
    ])(ctx);
    const add = (ctx.search as { add?: unknown }).add;
    throw redirect({
      to: '/app/borrowing',
      search: {
        panel: 'sheet',
        id: ctx.params.sheetId,
        add: searchText(add),
      },
      replace: true,
    });
  },
});
