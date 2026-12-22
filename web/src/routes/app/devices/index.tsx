import { createFileRoute } from '@tanstack/react-router';
import { DevicesPage } from '../../../features/devices/DevicesPage';
import { parseDevicesSearch } from '../../../features/devices/overlays';
import { memberHead } from '../../../lib/head';

export const Route = createFileRoute('/app/devices/')({
  head: memberHead('app.modules.devices'),
  validateSearch: parseDevicesSearch,
  component: DevicesPage,
});
