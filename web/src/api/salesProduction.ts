import { enc, http, listPage, request, type Signal } from './client';
import type {
  ItemFilters,
  PrintInput,
  ProductionEvent,
  ProductionItem,
  ProductionProgress,
  ProductionTask,
  SyncResult,
  TaskStatus,
} from './salesProductionTypes';
import type { Order } from './salesTypes';
import type { PageParams } from './types';

const BASE = '/v1/sales';

export const createOrderProject = (id: string) =>
  http.post<Order>(`${BASE}/orders/${enc(id)}/project`);

export const syncOrderProduction = (id: string) =>
  http.post<SyncResult>(`${BASE}/orders/${enc(id)}/production/sync`);

export const createItemGroup = (order: string, name: string, itemIds: string[]) =>
  http.post<ProductionItem>(`${BASE}/orders/${enc(order)}/groups`, { name, item_ids: itemIds });

export const printOrderLabels = (order: string, input: PrintInput) =>
  http.post<void>(`${BASE}/orders/${enc(order)}/labels`, input);

export const listItems = (filters: ItemFilters & PageParams, signal?: Signal) =>
  listPage<ProductionItem>(`${BASE}/items`, filters, signal);

export const getItem = (id: string, signal?: Signal) =>
  http.get<ProductionItem>(`${BASE}/items/${enc(id)}`, signal);

export const getItemByCode = (code: string, signal?: Signal) =>
  http.get<ProductionItem>(`${BASE}/items/by-code/${enc(code)}`, signal);

export const updateItem = (id: string, patch: { notes?: string; status?: string }) =>
  http.patch<ProductionItem>(`${BASE}/items/${enc(id)}`, patch);

export const ungroupItem = (id: string) => http.post<void>(`${BASE}/items/${enc(id)}/ungroup`);

export const listItemHistory = (id: string, signal?: Signal) =>
  http
    .get<{ items: ProductionEvent[] }>(`${BASE}/items/${enc(id)}/history`, signal)
    .then((r) => r.items);

export const getProgress = (filters: { order?: string; project?: string }, signal?: Signal) =>
  request<ProductionProgress>(`${BASE}/production/progress`, {
    query: filters,
    signal,
  });

export const setTaskStatus = (id: string, status: TaskStatus, cascade = false) =>
  http.post<ProductionTask>(`${BASE}/tasks/${enc(id)}/status`, { status, cascade });

export const updateTask = (id: string, patch: { assignee_id?: string; text?: string }) =>
  http.patch<ProductionTask>(`${BASE}/tasks/${enc(id)}`, patch);
