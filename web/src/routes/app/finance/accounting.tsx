import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { AccountingPage } from '../../../features/finance/AccountingPage';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finance/accounting')({
  head: memberHead('finance.sections.accounting'),
  beforeLoad: guard(Permissions.exportRun),
  validateSearch: parseFinanceSearch,
  component: () => <AccountingPage />,
});
