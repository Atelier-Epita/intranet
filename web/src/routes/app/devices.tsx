import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../app/guard';
import { DevicesLayout } from '../../features/devices/DevicesLayout';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/devices')({
  beforeLoad: guard(Permissions.devicesRead),
  component: DevicesLayout,
});
