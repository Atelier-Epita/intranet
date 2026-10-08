import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { DeviceRegisterPage } from '../../../features/devices/DeviceRegisterPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/devices/new')({
  beforeLoad: guard(Permissions.devicesCreate),
  component: DeviceRegisterPage,
});
