import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { ItemEditPage } from '../../../features/inventory/ItemFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/inventory/$itemId_/edit')({
  beforeLoad: guard(Permissions.inventoryUpdate),
  component: ItemEditRoute,
});

function ItemEditRoute() {
  const { itemId } = Route.useParams();
  return <ItemEditPage itemId={itemId} />;
}
