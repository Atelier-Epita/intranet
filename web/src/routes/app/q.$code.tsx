import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../app/guard';
import { QrResolvePage } from '../../features/inventory/QrResolvePage';
import { memberHead } from '../../lib/head';
import { Permissions } from '../../lib/permissions';

export const Route = createFileRoute('/app/q/$code')({
  head: memberHead('app.modules.inventory'),
  beforeLoad: guardAny([Permissions.inventoryRead, Permissions.projectItemRead]),
  component: QrRoute,
});

function QrRoute() {
  const { code } = Route.useParams();
  return <QrResolvePage key={code} code={code} />;
}
