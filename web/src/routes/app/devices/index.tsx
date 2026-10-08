import { createFileRoute } from '@tanstack/react-router';
import { DevicesPage } from '../../../features/devices/DevicesPage';

export const Route = createFileRoute('/app/devices/')({
  component: DevicesPage,
});
