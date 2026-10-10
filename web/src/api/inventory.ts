import { ApiError, type Download, download, pageQuery, request } from './client';
import type {
  CsvDataset,
  InventoryImportReport,
  Item,
  ItemBulkInput,
  ItemBulkResult,
  ItemFilters,
  ItemHistoryEntry,
  ItemInput,
  ItemPatch,
  ItemStatus,
  LabelTemplate,
  LabelTemplateID,
  Movement,
  MovementInput,
  PrintJob,
  SiteSettings,
} from './inventoryTypes';
import type { Page, PageParams } from './types';

export const INVENTORY_BASE = '/v1/inventory';
const BASE = INVENTORY_BASE;
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

export function listItems(filters: ItemFilters & PageParams, signal?: Signal): Promise<Page<Item>> {
  const { limit, cursor, ...rest } = filters;
  return request(`${BASE}/items`, { query: { ...rest, ...pageQuery({ limit, cursor }) }, signal });
}

export function getItem(id: string, signal?: Signal): Promise<Item> {
  return request(`${BASE}/items/${enc(id)}`, { signal });
}

export function createItem(input: ItemInput): Promise<Item> {
  return request(`${BASE}/items`, { method: 'POST', body: input });
}

export function updateItem(id: string, patch: ItemPatch): Promise<Item> {
  return request(`${BASE}/items/${enc(id)}`, { method: 'PATCH', body: patch });
}

/** Soft delete, or immediate purge with `force` (admin mode; resolves undefined). */
export function deleteItem(id: string, force = false): Promise<Item | undefined> {
  return request(`${BASE}/items/${enc(id)}`, {
    method: 'DELETE',
    query: { force: force || undefined },
  });
}

export function restoreItem(id: string): Promise<Item> {
  return request(`${BASE}/items/${enc(id)}/restore`, { method: 'POST' });
}

export function setItemStatus(id: string, status: ItemStatus, reason?: string): Promise<Item> {
  return request(`${BASE}/items/${enc(id)}/status`, {
    method: 'PUT',
    body: { status, reason: reason || undefined },
  });
}

/** Moves an item; an empty `location_id` detaches it from any location. */
export function moveItem(id: string, siteId: string, locationId: string): Promise<Item> {
  return request(`${BASE}/items/${enc(id)}/move`, {
    method: 'POST',
    body: { site_id: siteId, location_id: locationId },
  });
}

export function bulkItems(input: ItemBulkInput): Promise<ItemBulkResult> {
  return request(`${BASE}/items/bulk`, { method: 'POST', body: input });
}

export function itemHistory(id: string, page: PageParams, signal?: Signal) {
  return request<Page<ItemHistoryEntry>>(`${BASE}/items/${enc(id)}/history`, {
    query: pageQuery(page),
    signal,
  });
}

export function listMovements(id: string, page: PageParams, signal?: Signal) {
  return request<Page<Movement>>(`${BASE}/items/${enc(id)}/movements`, {
    query: pageQuery(page),
    signal,
  });
}

export function addMovement(
  id: string,
  input: MovementInput,
): Promise<{ item: Item; movement: Movement }> {
  return request(`${BASE}/items/${enc(id)}/movements`, { method: 'POST', body: input });
}

/** Printable SVG label of an item, fetched with the session. */
export function itemLabel(
  id: string,
  template?: LabelTemplateID,
  signal?: Signal,
): Promise<Download> {
  return download(
    `${BASE}/items/${enc(id)}/label.svg`,
    template ? `label-${template}.svg` : 'label.svg',
    { query: { template }, signal },
  );
}

export function printLabel(
  id: string,
  copies: number,
  template?: LabelTemplateID,
): Promise<PrintJob> {
  return request(`${BASE}/items/${enc(id)}/print-label`, {
    method: 'POST',
    body: { copies, template },
  });
}

export function listLabelTemplates(
  params: PageParams = {},
  signal?: Signal,
): Promise<Page<LabelTemplate>> {
  return request(`${BASE}/label-templates`, { query: pageQuery(params), signal });
}

/** Item of a label short code (QR scans). */
export function resolveCode(code: string, signal?: Signal): Promise<Item> {
  return request(`${BASE}/resolve/${enc(code)}`, { signal });
}

export function getSiteSettings(site: string, signal?: Signal): Promise<SiteSettings> {
  return request(`${BASE}/sites/${enc(site)}/settings`, { signal });
}

export function putSiteSettings(site: string, lowStockAlerts: boolean): Promise<SiteSettings> {
  return request(`${BASE}/sites/${enc(site)}/settings`, {
    method: 'PUT',
    body: { low_stock_alerts: lowStockAlerts },
  });
}

const CSV_PATHS: Record<CsvDataset, string> = {
  items: 'items',
  consumables: 'consumables',
  locations: 'locations',
};

/** Exports a dataset as CSV; the list filters apply. */
export function exportInventoryCsv(
  dataset: CsvDataset,
  filters: Record<string, string | boolean | undefined> = {},
): Promise<Download> {
  return download(`${BASE}/${CSV_PATHS[dataset]}/export.csv`, `${dataset}.csv`, {
    query: filters,
  });
}

/** Imports a CSV (all-or-nothing); validation failures (422) resolve with the line errors. */
export async function importInventoryCsv(
  dataset: CsvDataset,
  file: File,
  dryRun: boolean,
): Promise<InventoryImportReport> {
  const body = new FormData();
  body.append('file', file);
  try {
    return await request(`${BASE}/${CSV_PATHS[dataset]}/import`, {
      method: 'POST',
      query: { dry_run: dryRun || undefined },
      body,
    });
  } catch (err) {
    if (err instanceof ApiError && err.status === 422 && 'valid' in err.problem) {
      return err.problem as unknown as InventoryImportReport;
    }
    throw err;
  }
}
