import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { PromotionsPage } from '../../../features/sales/PromotionsPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/promotions')({
  beforeLoad: guard(Permissions.salesPromotionRead),
  validateSearch: parseSalesSearch,
  component: PromotionsPage,
});
