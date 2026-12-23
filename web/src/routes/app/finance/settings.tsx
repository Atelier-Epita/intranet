import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../app/guard';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { SettingsPage } from '../../../features/finance/SettingsPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/finance/settings')({
  head: memberHead('finance.sections.settings'),
  beforeLoad: guardAny([Permissions.organizationUpdate, Permissions.templateManage]),
  validateSearch: parseFinanceSearch,
  component: () => <SettingsPage />,
});
