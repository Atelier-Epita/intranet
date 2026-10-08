import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import {
  ITEM_TABS,
  ItemDetailPage,
  type ItemTab,
} from '../../../features/inventory/ItemDetailPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/inventory/$itemId')({
  beforeLoad: guard(Permissions.inventoryRead),
  validateSearch: (search: Record<string, unknown>): { tab?: ItemTab } => ({
    tab: ITEM_TABS.find((tab) => tab === search.tab),
  }),
  component: ItemRoute,
});

function ItemRoute() {
  const { itemId } = Route.useParams();
  const { tab } = Route.useSearch();
  const navigate = Route.useNavigate();
  return (
    <ItemDetailPage
      itemId={itemId}
      tab={tab ?? 'overview'}
      onTab={(next) => navigate({ search: { tab: next }, replace: true })}
    />
  );
}
