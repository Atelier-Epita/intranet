import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { PartiesPage } from '../../../../features/finance/PartiesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/suppliers/')({
  beforeLoad: guard(Permissions.supplierRead),
  validateSearch: parseFinanceSearch,
  component: () => <PartiesPage party="suppliers" />,
});
