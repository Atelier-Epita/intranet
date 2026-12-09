import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { CategoriesPage } from '../../../features/sales/CategoriesPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/categories')({
  beforeLoad: guard(Permissions.salesProductRead),
  validateSearch: parseSalesSearch,
  component: CategoriesPage,
});
