import { type Download, download, pageQuery, type QueryValue, request } from './client';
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
import type { Page, PageParams } from './types';

const BASE = '/v1/sales';
const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

export function createOrderProject(id: string): Promise<Order> {
  return request(`${BASE}/orders/${enc(id)}/project`, { method: 'POST' });
}

export function syncOrderProduction(id: string): Promise<SyncResult> {
  return request(`${BASE}/orders/${enc(id)}/production/sync`, { method: 'POST' });
}

export function createItemGroup(order: string, name: string, itemIds: string[]) {
  return request<ProductionItem>(`${BASE}/orders/${enc(order)}/groups`, {
    method: 'POST',
    body: { name, item_ids: itemIds },
  });
}

export function printOrderLabels(order: string, input: PrintInput): Promise<void> {
  return request(`${BASE}/orders/${enc(order)}/labels`, { method: 'POST', body: input });
}

export function listItems(filters: ItemFilters & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<ProductionItem>>(`${BASE}/items`, {
    query: { ...(rest as Record<string, QueryValue>), ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getItem(id: string, signal?: Signal): Promise<ProductionItem> {
  return request(`${BASE}/items/${enc(id)}`, { signal });
}

export function getItemByCode(code: string, signal?: Signal): Promise<ProductionItem> {
  return request(`${BASE}/items/by-code/${enc(code)}`, { signal });
}

export function updateItem(id: string, patch: { notes?: string; status?: string }) {
  return request<ProductionItem>(`${BASE}/items/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function ungroupItem(id: string): Promise<void> {
  return request(`${BASE}/items/${enc(id)}/ungroup`, { method: 'POST' });
}

export async function listItemHistory(id: string, signal?: Signal) {
  const res = await request<{ items: ProductionEvent[] }>(`${BASE}/items/${enc(id)}/history`, {
    signal,
  });
  return res.items;
}

export function getItemLabel(id: string, template: string): Promise<Download> {
  return download(`${BASE}/items/${enc(id)}/label.svg`, `${id}.svg`, { query: { template } });
}

export function getProgress(filters: { order?: string; project?: string }, signal?: Signal) {
  return request<ProductionProgress>(`${BASE}/production/progress`, {
    query: filters,
    signal,
  });
}

export function setTaskStatus(id: string, status: TaskStatus, cascade = false) {
  return request<ProductionTask>(`${BASE}/tasks/${enc(id)}/status`, {
    method: 'POST',
    body: { status, cascade },
  });
}

export function updateTask(id: string, patch: { assignee_id?: string; text?: string }) {
  return request<ProductionTask>(`${BASE}/tasks/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function listOrderTasks(order: string, signal?: Signal) {
  return request<Page<ProductionTask>>(`${BASE}/tasks`, {
    query: { order, order_level: true, ...pageQuery({ limit: 100 }) },
    signal,
  });
}
