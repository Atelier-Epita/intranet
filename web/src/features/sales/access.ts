import { Permissions as P } from '../../lib/permissions';

/** Query keys of the sales module. */
export const salesKeys = {
  all: ['sales'] as const,
  products: () => ['sales', 'products'] as const,
  product: (id: string) => ['sales', 'products', 'detail', id] as const,
  categories: () => ['sales', 'categories'] as const,
  category: (id: string) => ['sales', 'categories', 'detail', id] as const,
  assets: (productId: string) => ['sales', 'assets', productId] as const,
  promotions: () => ['sales', 'promotions'] as const,
  promotion: (id: string) => ['sales', 'promotions', 'detail', id] as const,
  orders: () => ['sales', 'orders'] as const,
  order: (id: string) => ['sales', 'orders', 'detail', id] as const,
  revisions: (id: string) => ['sales', 'orders', 'revisions', id] as const,
  items: () => ['sales', 'items'] as const,
  dashboard: (site: string) => ['sales', 'dashboard', site] as const,
  stock: (order: string) => ['sales', 'stock', order] as const,
  designs: (order: string) => ['sales', 'designs', order] as const,
  links: (order: string) => ['sales', 'purchases', order] as const,
  trace: (order: string) => ['sales', 'trace', order] as const,
  margin: (order: string) => ['sales', 'margin', order] as const,
  item: (id: string) => ['sales', 'items', 'detail', id] as const,
  history: (id: string) => ['sales', 'items', 'history', id] as const,
  progress: (order: string) => ['sales', 'items', 'progress', order] as const,
};

export const PAGE_SIZE = 25;

/** Sales hub sections, in navigation order. */
export const SALES_SECTIONS = [
  { key: 'orders', to: '/app/sales/orders', permission: P.salesOrderRead },
  { key: 'production', to: '/app/sales/production', permission: P.salesItemRead },
  { key: 'dashboard', to: '/app/sales/dashboard', permission: P.salesDashboardRead },
  { key: 'products', to: '/app/sales', permission: P.salesProductRead },
  { key: 'categories', to: '/app/sales/categories', permission: P.salesProductRead },
  { key: 'promotions', to: '/app/sales/promotions', permission: P.salesPromotionRead },
] as const;

/** Search parameters of the sales pages: `modal` + `id` open a form (`new` to create). */
export interface SalesSearch {
  modal?: string;
  /** Slide-out of the orders page (`order`). */
  panel?: string;
  id?: string;
  /** Production page: order whose items are listed. */
  order?: string;
  /** Order of an editor or action modal (`new` to create one), so closing keeps the slide-out `id`. */
  doc?: string;
  tab?: string;
}

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export function parseSalesSearch(search: Record<string, unknown>): SalesSearch {
  return {
    modal: str(search.modal),
    panel: str(search.panel),
    id: str(search.id),
    order: str(search.order),
    doc: str(search.doc),
    tab: str(search.tab),
  };
}

/** Sentinel `id` of the creation modals. */
export const NEW = 'new';
