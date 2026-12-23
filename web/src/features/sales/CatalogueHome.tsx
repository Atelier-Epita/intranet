import { useSearchParam } from '../../lib/useSearchParam';
import { CatalogueTreePage } from './CatalogueTreePage';
import { ProductsPage } from './ProductsPage';

/** Catalogue: a tree by default, or a table for the bulk actions, the trash and the CSV files. */
export function CatalogueHome() {
  const [view] = useSearchParam('view');
  return view === 'table' ? <ProductsPage /> : <CatalogueTreePage />;
}
