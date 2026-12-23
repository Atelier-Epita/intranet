import { download, enc, http, importCsv, listPage, type Signal } from './client';
import type {
  ArrangeInput,
  ArrangeResult,
  Asset,
  AssetInput,
  BulkInput,
  BulkResult,
  Category,
  CategoryInput,
  EffectiveCategory,
  InvoiceRequest,
  Order,
  OrderFilters,
  OrderInput,
  OrderPlan,
  OrderRevision,
  OrderStatus,
  Product,
  ProductConfiguration,
  ProductFilters,
  ProductInput,
  Promotion,
  PromotionFilters,
  PromotionInput,
  ReceiptInput,
  SalesImportReport,
} from './salesTypes';
import type { PageParams } from './types';

const BASE = '/v1/sales';

// Categories.

export const listCategories = (filters: { deleted?: boolean } & PageParams, signal?: Signal) =>
  listPage<Category>(`${BASE}/categories`, filters, signal);

export const getCategory = (id: string, signal?: Signal) =>
  http.get<Category>(`${BASE}/categories/${enc(id)}`, signal);

export const createCategory = (input: CategoryInput) =>
  http.post<Category>(`${BASE}/categories`, input);

export const updateCategory = (id: string, input: CategoryInput) =>
  http.put<Category>(`${BASE}/categories/${enc(id)}`, input);

export const deleteCategory = (id: string) => http.delete(`${BASE}/categories/${enc(id)}`);

export const restoreCategory = (id: string) =>
  http.post<Category>(`${BASE}/categories/${enc(id)}/restore`);

/** Attributes, option groups, fields and defaults of a category, inherited ones included. */
export const getEffectiveCategory = (id: string, signal?: Signal) =>
  http.get<EffectiveCategory>(`${BASE}/categories/${enc(id)}/effective`, signal);

/** Moves and reorders categories and products at once (all or nothing). */
export const arrangeCatalogue = (input: ArrangeInput) =>
  http.post<ArrangeResult>(`${BASE}/catalogue/arrange`, input);

// Products.

export const listProducts = (filters: ProductFilters & PageParams, signal?: Signal) =>
  listPage<Product>(`${BASE}/products`, filters, signal);

export const getProduct = (id: string, signal?: Signal) =>
  http.get<Product>(`${BASE}/products/${enc(id)}`, signal);

/** Fields and option groups to offer when selling the product. */
export const getProductConfiguration = (id: string, signal?: Signal) =>
  http.get<ProductConfiguration>(`${BASE}/products/${enc(id)}/configuration`, signal);

export const createProduct = (input: ProductInput) => http.post<Product>(`${BASE}/products`, input);

export const updateProduct = (id: string, input: ProductInput) =>
  http.put<Product>(`${BASE}/products/${enc(id)}`, input);

export const deleteProduct = (id: string) => http.delete(`${BASE}/products/${enc(id)}`);

export const restoreProduct = (id: string) =>
  http.post<Product>(`${BASE}/products/${enc(id)}/restore`);

export const bulkProducts = (input: BulkInput) =>
  http.post<{ results: BulkResult[] }>(`${BASE}/products/bulk`, input).then((r) => r.results);

/** Downloads the live products as CSV (re-importable as is). */
export const exportProducts = () => download(`${BASE}/products/export.csv`, 'produits.csv');

/** Imports products from a CSV; validation failures (422) resolve with the line errors. */
export const importProducts = (file: File, dryRun: boolean) =>
  importCsv<SalesImportReport>(`${BASE}/products/import`, file, dryRun);

// Product assets.

export const listAssets = (productId: string, page: PageParams = {}, signal?: Signal) =>
  listPage<Asset>(`${BASE}/products/${enc(productId)}/assets`, page, signal);

export const createAsset = (productId: string, input: AssetInput) =>
  http.post<Asset>(`${BASE}/products/${enc(productId)}/assets`, input);

export const updateAsset = (productId: string, id: string, input: AssetInput) =>
  http.patch<Asset>(`${BASE}/products/${enc(productId)}/assets/${enc(id)}`, input);

export const deleteAsset = (productId: string, id: string) =>
  http.delete(`${BASE}/products/${enc(productId)}/assets/${enc(id)}`);

/** ARN of a product, owner of its uploaded files. */
export function productArn(id: string): string {
  return `atl:sales:*:product/${id}`;
}

// Promotions.

export const listPromotions = (filters: PromotionFilters & PageParams, signal?: Signal) =>
  listPage<Promotion>(`${BASE}/promotions`, filters, signal);

export const getPromotion = (id: string, signal?: Signal) =>
  http.get<Promotion>(`${BASE}/promotions/${enc(id)}`, signal);

export const createPromotion = (input: PromotionInput) =>
  http.post<Promotion>(`${BASE}/promotions`, input);

export const updatePromotion = (id: string, input: PromotionInput) =>
  http.put<Promotion>(`${BASE}/promotions/${enc(id)}`, input);

export const deletePromotion = (id: string) => http.delete(`${BASE}/promotions/${enc(id)}`);

export const restorePromotion = (id: string) =>
  http.post<Promotion>(`${BASE}/promotions/${enc(id)}/restore`);

// Orders.

export const listOrders = (filters: OrderFilters & PageParams, signal?: Signal) =>
  listPage<Order>(`${BASE}/orders`, filters, signal);

export const getOrder = (id: string, signal?: Signal) =>
  http.get<Order>(`${BASE}/orders/${enc(id)}`, signal);

export const createOrder = (input: OrderInput) => http.post<Order>(`${BASE}/orders`, input);

export const updateOrder = (id: string, input: OrderInput) =>
  http.put<Order>(`${BASE}/orders/${enc(id)}`, input);

export const deleteOrder = (id: string) => http.delete(`${BASE}/orders/${enc(id)}`);

export const changeOrderStatus = (id: string, status: OrderStatus) =>
  http.post<Order>(`${BASE}/orders/${enc(id)}/status`, { status });

/** Lines to produce, with their options and personalisation. */
export const getOrderPlan = (id: string, signal?: Signal) =>
  http.get<OrderPlan>(`${BASE}/orders/${enc(id)}/plan`, signal);

/** Creates the project producing the order, from a preset (default: the sales one). */
export const createOrderProject = (id: string, presetId?: string) =>
  http.post<Order>(`${BASE}/orders/${enc(id)}/project`, presetId ? { preset_id: presetId } : {});

/** ARN of an order, owner of the files of its personalisation. */
export const orderArn = (order: Pick<Order, 'id' | 'site_id'>) =>
  `atl:sales:${order.site_id}:order/${order.id}`;

export const createOrderQuote = (id: string) => http.post<Order>(`${BASE}/orders/${enc(id)}/quote`);

export const createOrderInvoice = (id: string, input: InvoiceRequest) =>
  http.post<Order>(`${BASE}/orders/${enc(id)}/invoices`, input);

export const receiveOrderLine = (id: string, line: string, input: ReceiptInput) =>
  http.post<Order>(`${BASE}/orders/${enc(id)}/lines/${enc(line)}/receipt`, input);

export const listOrderRevisions = (id: string, signal?: Signal) =>
  http
    .get<{ items: OrderRevision[] }>(`${BASE}/orders/${enc(id)}/revisions`, signal)
    .then((r) => r.items);
