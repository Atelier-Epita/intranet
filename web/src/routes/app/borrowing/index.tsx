import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { SheetsPage } from '../../../features/borrowing/SheetsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/borrowing/')({
  beforeLoad: guardAny([
    Permissions.borrowingRead,
    Permissions.borrowingCreate,
    Permissions.borrowingApprove,
  ]),
  component: SheetsPage,
});
