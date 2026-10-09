import { createFileRoute } from '@tanstack/react-router';
import { DevicesPage } from '../../../features/devices/DevicesPage';
import { parseDevicesSearch } from '../../../features/devices/overlays';

export const Route = createFileRoute('/app/devices/')({
  validateSearch: parseDevicesSearch,
  component: DevicesPage,
});
