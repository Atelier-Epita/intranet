import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { parseSalesSearch } from '../../../features/sales/access';
import { CategoriesPage } from '../../../features/sales/CategoriesPage';
import { memberHead } from '../../../lib/head';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/sales/categories')({
  head: memberHead('sales.sections.categories'),
  beforeLoad: guard(Permissions.salesProductRead),
  validateSearch: parseSalesSearch,
  component: CategoriesPage,
});
