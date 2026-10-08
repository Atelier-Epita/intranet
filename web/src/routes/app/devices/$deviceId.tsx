import { createFileRoute } from '@tanstack/react-router';
import { DeviceDetailPage } from '../../../features/devices/DeviceDetailPage';

export const Route = createFileRoute('/app/devices/$deviceId')({
  component: DeviceRoute,
});

function DeviceRoute() {
  const { deviceId } = Route.useParams();
  return <DeviceDetailPage key={deviceId} deviceId={deviceId} />;
}
