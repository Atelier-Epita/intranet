import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { SettingsPage } from '../../../features/finance/SettingsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finance/settings')({
  beforeLoad: guard(Permissions.organizationUpdate),
  validateSearch: parseFinanceSearch,
  component: () => <SettingsPage />,
});
