import { download, enc, http, listPage, type Signal } from './client';
import type {
  Design,
  DesignInput,
  DesignPatch,
  Failure,
  FailureInput,
  ItemFilters,
  ItemPatch,
  ItemStatusInput,
  PrintInput,
  ProductionEvent,
  ProductionItem,
  ProductionTask,
  ProjectProduction,
  SyncResult,
  TaskFilters,
  TaskInput,
  TaskStatus,
} from './projectProductionTypes';
import type { PageParams } from './types';

const BASE = '/v1/projects';
const production = (project: string) => `${BASE}/${enc(project)}/production`;
const item = (id: string) => `${BASE}/items/${enc(id)}`;

// Production of a project.

/** Dashboard: order, progress, lines with their counts, workload and activity. */
export const getProduction = (project: string, signal?: Signal) =>
  http.get<ProjectProduction>(production(project), signal);

/** Creates, keeps or cancels items to match the current lines of the order. */
export const syncProduction = (project: string) =>
  http.post<SyncResult>(`${production(project)}/sync`);

export const listItems = (project: string, filters: ItemFilters & PageParams, signal?: Signal) =>
  listPage<ProductionItem>(`${production(project)}/items`, filters, signal);

/** Changes the status of several items, or of a whole line; returns how many changed. */
export const setItemsStatus = (project: string, input: ItemStatusInput) =>
  http.post<{ changed: number }>(`${production(project)}/status`, input).then((r) => r.changed);

export const createItemGroup = (project: string, name: string, itemIds: string[]) =>
  http.post<ProductionItem>(`${production(project)}/groups`, { name, item_ids: itemIds });

/** Sends labels to a printer. */
export const printItemLabels = (project: string, input: PrintInput) =>
  http.post<void>(`${production(project)}/labels`, input);

export const listProductionTasks = (
  project: string,
  filters: TaskFilters & PageParams = {},
  signal?: Signal,
) => listPage<ProductionTask>(`${production(project)}/tasks`, filters, signal);

// Designs.

export const listDesigns = (project: string, signal?: Signal) =>
  http.get<{ items: Design[] }>(`${production(project)}/designs`, signal).then((r) => r.items);

export const attachDesigns = (project: string, input: DesignInput) =>
  http.post<{ items: Design[] }>(`${production(project)}/designs`, input).then((r) => r.items);

export const rescopeDesign = (project: string, id: string, patch: DesignPatch) =>
  http.patch<Design>(`${production(project)}/designs/${enc(id)}`, patch);

export const deleteDesign = (project: string, id: string) =>
  http.delete(`${production(project)}/designs/${enc(id)}`);

// Items.

export const getItem = (id: string, signal?: Signal) => http.get<ProductionItem>(item(id), signal);

/** Item of a printed label (`P-XXXXXXXX`). */
export const getItemByCode = (code: string, signal?: Signal) =>
  http.get<ProductionItem>(`${BASE}/items/by-code/${enc(code)}`, signal);

export const updateItem = (id: string, patch: ItemPatch) =>
  http.patch<ProductionItem>(item(id), patch);

/** Label as an SVG picture; without a template, the one that suits the item. */
export const itemLabel = (id: string, template?: string, signal?: Signal) =>
  download(`${item(id)}/label.svg`, `label-${id}.svg`, { query: { template }, signal });

export const listItemHistory = (id: string, signal?: Signal) =>
  http.get<{ items: ProductionEvent[] }>(`${item(id)}/history`, signal).then((r) => r.items);

export const reportItemFailure = (id: string, input: FailureInput) =>
  http.post<Failure>(`${item(id)}/failure`, input);

/** Takes an item out of its group, or breaks up a group. */
export const ungroupItem = (id: string) => http.post<void>(`${item(id)}/ungroup`);

export const addItemTask = (id: string, input: TaskInput) =>
  http.post<ProductionTask>(`${item(id)}/tasks`, input);

// Tasks.

/** `cascade` also changes the same task of the members of a group; answers what changed. */
export const setTaskStatus = (id: string, status: TaskStatus, cascade = false) =>
  http
    .post<{ items: ProductionTask[] }>(`${BASE}/tasks/${enc(id)}/status`, { status, cascade })
    .then((r) => r.items);

export const updateTask = (id: string, patch: { assignee_id?: string; text?: string }) =>
  http.patch<ProductionTask>(`${BASE}/tasks/${enc(id)}`, patch);
