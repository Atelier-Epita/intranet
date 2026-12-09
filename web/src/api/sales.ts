import { ApiError, type Download, download, pageQuery, type QueryValue, request } from './client';
import type {
  Asset,
  AssetInput,
  BulkInput,
  BulkResult,
  Category,
  CategoryInput,
  Product,
  ProductFilters,
  ProductInput,
  SalesImportReport,
} from './salesTypes';
import type { Page, PageParams } from './types';

export const SALES_BASE = '/v1/sales';
const BASE = SALES_BASE;
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

function listPage<T>(
  path: string,
  filters: object & PageParams,
  signal?: Signal,
): Promise<Page<T>> {
  const { limit, cursor, ...rest } = filters as Record<string, QueryValue> & PageParams;
  return request(`${BASE}${path}`, { query: { ...rest, ...pageQuery({ limit, cursor }) }, signal });
}

// Categories.

export function listCategories(filters: { deleted?: boolean } & PageParams, signal?: Signal) {
  return listPage<Category>('/categories', filters, signal);
}

export function getCategory(id: string, signal?: Signal): Promise<Category> {
  return request(`${BASE}/categories/${enc(id)}`, { signal });
}

export function createCategory(input: CategoryInput): Promise<Category> {
  return request(`${BASE}/categories`, { method: 'POST', body: input });
}

export function updateCategory(id: string, input: CategoryInput): Promise<Category> {
  return request(`${BASE}/categories/${enc(id)}`, { method: 'PUT', body: input });
}

export function deleteCategory(id: string): Promise<void> {
  return request(`${BASE}/categories/${enc(id)}`, { method: 'DELETE' });
}

export function restoreCategory(id: string): Promise<Category> {
  return request(`${BASE}/categories/${enc(id)}/restore`, { method: 'POST' });
}

// Products.

export function listProducts(filters: ProductFilters & PageParams, signal?: Signal) {
  return listPage<Product>('/products', filters, signal);
}

export function getProduct(id: string, signal?: Signal): Promise<Product> {
  return request(`${BASE}/products/${enc(id)}`, { signal });
}

export function createProduct(input: ProductInput): Promise<Product> {
  return request(`${BASE}/products`, { method: 'POST', body: input });
}

export function updateProduct(id: string, input: ProductInput): Promise<Product> {
  return request(`${BASE}/products/${enc(id)}`, { method: 'PUT', body: input });
}

export function deleteProduct(id: string): Promise<void> {
  return request(`${BASE}/products/${enc(id)}`, { method: 'DELETE' });
}

export function restoreProduct(id: string): Promise<Product> {
  return request(`${BASE}/products/${enc(id)}/restore`, { method: 'POST' });
}

export async function bulkProducts(input: BulkInput): Promise<BulkResult[]> {
  const res = await request<{ results: BulkResult[] }>(`${BASE}/products/bulk`, {
    method: 'POST',
    body: input,
  });
  return res.results;
}

/** Downloads the live products as CSV (re-importable as is). */
export function exportProducts(): Promise<Download> {
  return download(`${BASE}/products/export.csv`, 'produits.csv');
}

/** Imports products from a CSV; validation failures (422) resolve with the line errors. */
export async function importProducts(file: File, dryRun: boolean): Promise<SalesImportReport> {
  const body = new FormData();
  body.append('file', file);
  try {
    return await request(`${BASE}/products/import`, {
      method: 'POST',
      query: { dry_run: dryRun || undefined },
      body,
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 422 && 'valid' in err.problem) {
      return err.problem as unknown as SalesImportReport;
    }
    throw err;
  }
}

// Product assets.

export function listAssets(productId: string, page: PageParams = {}, signal?: Signal) {
  return listPage<Asset>(`/products/${enc(productId)}/assets`, page, signal);
}

export function createAsset(productId: string, input: AssetInput): Promise<Asset> {
  return request(`${BASE}/products/${enc(productId)}/assets`, { method: 'POST', body: input });
}

export function updateAsset(productId: string, id: string, input: AssetInput): Promise<Asset> {
  return request(`${BASE}/products/${enc(productId)}/assets/${enc(id)}`, {
    method: 'PATCH',
    body: input,
  });
}

export function deleteAsset(productId: string, id: string): Promise<void> {
  return request(`${BASE}/products/${enc(productId)}/assets/${enc(id)}`, { method: 'DELETE' });
}

/** ARN of a product, owner of its uploaded files. */
export function productArn(id: string): string {
  return `atl:sales:*:product/${id}`;
}
