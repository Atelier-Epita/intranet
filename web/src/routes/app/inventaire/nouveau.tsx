import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { ItemCreatePage } from '../../../features/inventory/ItemFormPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/inventaire/nouveau')({
  beforeLoad: guard(Permissions.inventoryCreate),
  component: ItemCreatePage,
});
