import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { SheetsPage } from '../../../features/borrowing/SheetsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/emprunts/')({
  beforeLoad: guard(Permissions.borrowingRead),
  component: SheetsPage,
});
