import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../app/guard';
import { QrResolvePage } from '../../features/inventory/QrResolvePage';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/q/$code')({
  beforeLoad: guard(Permissions.inventoryRead),
  component: QrRoute,
});

function QrRoute() {
  const { code } = Route.useParams();
  return <QrResolvePage key={code} code={code} />;
}
