import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { SheetsPage } from '../../../features/borrowing/SheetsPage';
import { Permissions } from '../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

/** Open overlays of the borrowing list: `?modal=sheet-new`, `?panel=sheet&id=…`, `add` (QR). */
export interface BorrowingSearch {
  modal?: string;
  panel?: string;
  id?: string;
  add?: string;
}

export const Route = createFileRoute('/app/borrowing/')({
  beforeLoad: guardAny([
    Permissions.borrowingRead,
    Permissions.borrowingCreate,
    Permissions.borrowingApprove,
  ]),
  validateSearch: (search: Record<string, unknown>): BorrowingSearch => ({
    modal: str(search.modal),
    panel: str(search.panel),
    id: str(search.id),
    add: str(search.add),
  }),
  component: SheetsPage,
});
