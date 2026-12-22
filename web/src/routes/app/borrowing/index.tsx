import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { SheetsPage } from '../../../features/borrowing/SheetsPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';
import { searchText } from '../../../lib/searchText';

/** Open overlays of the borrowing list: `?modal=sheet-new`, `?panel=sheet&id=…`, `add` (QR). */
export interface BorrowingSearch {
  modal?: string;
  panel?: string;
  id?: string;
  add?: string;
}

export const Route = createFileRoute('/app/borrowing/')({
  head: memberHead('borrowing.title'),
  beforeLoad: guardAny([
    Permissions.borrowingRead,
    Permissions.borrowingCreate,
    Permissions.borrowingApprove,
  ]),
  validateSearch: (search: Record<string, unknown>): BorrowingSearch => ({
    modal: searchText(search.modal),
    panel: searchText(search.panel),
    id: searchText(search.id),
    add: searchText(search.add),
  }),
  component: SheetsPage,
});
