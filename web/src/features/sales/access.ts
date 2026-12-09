import { Permissions as P } from '../../lib/permissions';

/** Query keys of the sales module. */
export const salesKeys = {
  all: ['sales'] as const,
  products: () => ['sales', 'products'] as const,
  product: (id: string) => ['sales', 'products', 'detail', id] as const,
  categories: () => ['sales', 'categories'] as const,
  category: (id: string) => ['sales', 'categories', 'detail', id] as const,
  assets: (productId: string) => ['sales', 'assets', productId] as const,
};

export const PAGE_SIZE = 25;

/** Sales hub sections, in navigation order. */
export const SALES_SECTIONS = [
  { key: 'products', to: '/app/sales', permission: P.salesProductRead },
  { key: 'categories', to: '/app/sales/categories', permission: P.salesProductRead },
] as const;

/** Search parameters of the sales pages: `modal` + `id` open a form (`new` to create). */
export interface SalesSearch {
  modal?: string;
  id?: string;
  tab?: string;
}

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export function parseSalesSearch(search: Record<string, unknown>): SalesSearch {
  return { modal: str(search.modal), id: str(search.id), tab: str(search.tab) };
}

/** Sentinel `id` of the creation modals. */
export const NEW = 'new';
