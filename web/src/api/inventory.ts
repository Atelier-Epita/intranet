import { download, enc, http, importCsv, listPage, type Signal } from './client';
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
import type { PageParams } from './types';

export const INVENTORY_BASE = '/v1/inventory';
const BASE = INVENTORY_BASE;

export const listItems = (filters: ItemFilters & PageParams, signal?: Signal) =>
  listPage<Item>(`${BASE}/items`, filters, signal);

export const getItem = (id: string, signal?: Signal) =>
  http.get<Item>(`${BASE}/items/${enc(id)}`, signal);

export const createItem = (input: ItemInput) => http.post<Item>(`${BASE}/items`, input);

export const updateItem = (id: string, patch: ItemPatch) =>
  http.patch<Item>(`${BASE}/items/${enc(id)}`, patch);

/** Soft delete, or immediate purge with `force` (admin mode; resolves undefined). */
export const deleteItem = (id: string, force = false) =>
  http.delete<Item | undefined>(`${BASE}/items/${enc(id)}`, { force: force || undefined });

export const restoreItem = (id: string) => http.post<Item>(`${BASE}/items/${enc(id)}/restore`);

export const setItemStatus = (id: string, status: ItemStatus, reason?: string) =>
  http.put<Item>(`${BASE}/items/${enc(id)}/status`, { status, reason: reason || undefined });

/** Moves an item; an empty `location_id` detaches it from any location. */
export const moveItem = (id: string, siteId: string, locationId: string) =>
  http.post<Item>(`${BASE}/items/${enc(id)}/move`, { site_id: siteId, location_id: locationId });

export const bulkItems = (input: ItemBulkInput) =>
  http.post<ItemBulkResult>(`${BASE}/items/bulk`, input);

export const itemHistory = (id: string, page: PageParams, signal?: Signal) =>
  listPage<ItemHistoryEntry>(`${BASE}/items/${enc(id)}/history`, page, signal);

export const listMovements = (id: string, page: PageParams, signal?: Signal) =>
  listPage<Movement>(`${BASE}/items/${enc(id)}/movements`, page, signal);

export const addMovement = (id: string, input: MovementInput) =>
  http.post<{ item: Item; movement: Movement }>(`${BASE}/items/${enc(id)}/movements`, input);

/** Printable SVG label of an item, fetched with the session. */
export const itemLabel = (id: string, template?: LabelTemplateID, signal?: Signal) =>
  download(`${BASE}/items/${enc(id)}/label.svg`, template ? `label-${template}.svg` : 'label.svg', {
    query: { template },
    signal,
  });

export const printLabel = (id: string, copies: number, template?: LabelTemplateID) =>
  http.post<PrintJob>(`${BASE}/items/${enc(id)}/print-label`, { copies, template });

export const listLabelTemplates = (params: PageParams = {}, signal?: Signal) =>
  listPage<LabelTemplate>(`${BASE}/label-templates`, params, signal);

/** Item of a label short code (QR scans). */
export const resolveCode = (code: string, signal?: Signal) =>
  http.get<Item>(`${BASE}/resolve/${enc(code)}`, signal);

export const getSiteSettings = (site: string, signal?: Signal) =>
  http.get<SiteSettings>(`${BASE}/sites/${enc(site)}/settings`, signal);

export const putSiteSettings = (site: string, lowStockAlerts: boolean) =>
  http.put<SiteSettings>(`${BASE}/sites/${enc(site)}/settings`, {
    low_stock_alerts: lowStockAlerts,
  });

/** Exports a dataset as CSV; the list filters apply. */
export const exportInventoryCsv = (
  dataset: CsvDataset,
  filters: Record<string, string | boolean | undefined> = {},
) =>
  download(`${BASE}/${dataset}/export.csv`, `${dataset}.csv`, {
    query: filters,
  });

/** Imports a CSV (all-or-nothing); validation failures (422) resolve with the line errors. */
export const importInventoryCsv = (dataset: CsvDataset, file: File, dryRun: boolean) =>
  importCsv<InventoryImportReport>(`${BASE}/${dataset}/import`, file, dryRun);
