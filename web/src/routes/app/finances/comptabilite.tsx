import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AccountingPage } from '../../../features/finance/AccountingPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finances/comptabilite')({
  beforeLoad: guard(Permissions.exportRun),
  component: () => <AccountingPage />,
});
