import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { SettingsPage } from '../../../features/finance/SettingsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finances/parametres')({
  beforeLoad: guard(Permissions.organizationUpdate),
  component: () => <SettingsPage />,
});
