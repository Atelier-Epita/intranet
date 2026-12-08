import { download, pageQuery, request } from './client';
import type {
  Article,
  ArticleInput,
  Garment,
  ImportReport,
  ItemInput,
  ItemStatus,
  LinkState,
  OrderEvent,
  OrderItem,
  OrderRow,
  OrderStats,
  OrderSummary,
  PublicOrder,
  Task,
  TaskActionName,
  Technique,
  TechniqueStats,
} from './orderTypes';
import type { Page, PageParams } from './types';

const BASE = '/v1/projects';
const PUBLIC = '/v1/public/orders';
const enc = encodeURIComponent;
const of = (id: string) => `${BASE}/${enc(id)}/order`;

type Signal = AbortSignal | undefined;

export interface GarmentFilters extends PageParams {
  project?: string;
  technique?: Technique;
  q?: string;
}

/** Garments with work left that nobody reserved. */
export function listGarments(filters: GarmentFilters, signal?: Signal) {
  const { project, technique, q, ...rest } = filters;
  return request<Page<Garment>>(`${BASE}/orders/garments`, {
    query: { project, technique, q, ...pageQuery(rest) },
    signal,
  });
}

export function getReservation(signal?: Signal) {
  return request<{ garment: Garment | null }>(`${BASE}/orders/reservation`, { signal });
}

export function getGarment(id: string, itemId: string, signal?: Signal) {
  return request<Garment>(`${of(id)}/items/${enc(itemId)}`, { signal });
}

export function reserveItem(id: string, itemId: string) {
  return request<void>(`${of(id)}/items/${enc(itemId)}/reserve`, { method: 'POST' });
}

export function releaseItem(id: string, itemId: string) {
  return request<void>(`${of(id)}/items/${enc(itemId)}/reserve`, { method: 'DELETE' });
}

export function getStats(id: string, signal?: Signal) {
  return request<OrderStats>(`${of(id)}/stats`, { signal });
}

export function listLog(id: string, page: PageParams, signal?: Signal) {
  return request<Page<OrderEvent>>(`${of(id)}/log`, { query: pageQuery(page), signal });
}

export function getTechniqueStats(signal?: Signal) {
  return request<{ techniques: TechniqueStats[] }>(`${BASE}/orders/stats`, { signal });
}

export function listOrders(page: PageParams & { status?: string }, signal?: Signal) {
  const { status, ...rest } = page;
  return request<Page<OrderRow>>(`${BASE}/orders`, {
    query: { status, ...pageQuery(rest) },
    signal,
  });
}

export function getOrder(id: string, signal?: Signal) {
  return request<OrderSummary>(of(id), { signal });
}

export function saveArticle(id: string, input: ArticleInput, articleId?: string) {
  return request<Article>(`${of(id)}/articles${articleId ? `/${enc(articleId)}` : ''}`, {
    method: articleId ? 'PUT' : 'POST',
    body: input,
  });
}

export function deleteArticle(id: string, articleId: string) {
  return request<void>(`${of(id)}/articles/${enc(articleId)}`, { method: 'DELETE' });
}

export function listItems(
  id: string,
  filters: PageParams & { q?: string; status?: ItemStatus },
  signal?: Signal,
) {
  const { q, status, ...rest } = filters;
  return request<Page<OrderItem>>(`${of(id)}/items`, {
    query: { q, status, ...pageQuery(rest) },
    signal,
  });
}

export function createItems(id: string, items: ItemInput[]) {
  return request<Page<OrderItem>>(`${of(id)}/items`, { method: 'POST', body: { items } });
}

export function deleteItem(id: string, itemId: string) {
  return request<void>(`${of(id)}/items/${enc(itemId)}`, { method: 'DELETE' });
}

export function handoverItem(id: string, itemId: string, given: boolean) {
  return request<OrderItem>(`${of(id)}/items/${enc(itemId)}/handover`, {
    method: 'POST',
    body: { given },
  });
}

export function actOnTask(
  id: string,
  action: TaskActionName,
  taskId: string,
  detail: { reason?: string; comment?: string; minutes?: number } = {},
) {
  return request<Page<Task>>(`${of(id)}/tasks/actions`, {
    method: 'POST',
    body: { action, ids: [taskId], ...detail },
  });
}

/** An empty `fileId` detaches the file. */
export function setTaskFile(id: string, taskId: string, fileId: string) {
  return request<Task>(`${of(id)}/tasks/${enc(taskId)}/file`, {
    method: 'PUT',
    body: { file_id: fileId },
  });
}

export function downloadTemplate(id: string) {
  return download(`${of(id)}/template`, 'commande.xlsx');
}

export function importSheet(id: string, file: File, dryRun: boolean) {
  const body = new FormData();
  body.append('file', file, file.name);
  return request<ImportReport>(`${of(id)}/import`, {
    method: 'POST',
    query: { dry_run: dryRun || undefined },
    body,
  });
}

export function getLink(id: string, signal?: Signal) {
  return request<LinkState>(`${of(id)}/link`, { signal });
}

export function openLink(id: string) {
  return request<LinkState>(`${of(id)}/link`, { method: 'POST', body: {} });
}

export function closeLink(id: string) {
  return request<void>(`${of(id)}/link`, { method: 'DELETE' });
}

/** The token goes in the body so it never appears in a URL. */
export function viewPublicOrder(token: string, signal?: Signal) {
  return request<PublicOrder>(`${PUBLIC}/view`, {
    method: 'POST',
    body: { token },
    signal,
    cache: 'no-store',
  });
}

export function submitPublicOrder(token: string, items: ItemInput[]) {
  return request<PublicOrder>(`${PUBLIC}/submit`, { method: 'POST', body: { token, items } });
}
