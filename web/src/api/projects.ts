import { enc, http, listPage, type QueryValue, type Signal } from './client';
import type {
  CostEntry,
  CostEntryInput,
  Need,
  NeedInput,
  Product,
  ProductInput,
  Project,
  ProjectCosts,
  ProjectFilters,
  ProjectInput,
  ProjectPatch,
  ProjectPreset,
  ProjectPresetInput,
  ProjectStatus,
} from './projectTypes';
import type { PageParams } from './types';

const BASE = '/v1/projects';

export const listProjects = (filters: ProjectFilters & PageParams, signal?: Signal) =>
  listPage<Project>(BASE, { ...filters, mine: filters.mine || undefined }, signal);

/** A project with the caller's capabilities on it. */
export const getProject = (id: string, signal?: Signal) =>
  http.get<Project>(`${BASE}/${enc(id)}`, signal);

export const createProject = (input: ProjectInput) => http.post<Project>(BASE, input);

export const updateProject = (id: string, patch: ProjectPatch) =>
  http.patch<Project>(`${BASE}/${enc(id)}`, patch);

export const deleteProject = (id: string) => http.delete(`${BASE}/${enc(id)}`);

export const changeProjectStatus = (id: string, status: ProjectStatus) =>
  http.post<Project>(`${BASE}/${enc(id)}/status`, { status });

/** Retries the creation of the default project roles (idempotent). */
export const provisionProject = (id: string) => http.post<Project>(`${BASE}/${enc(id)}/provision`);

// Presets.

export const listProjectPresets = (page: PageParams = {}, signal?: Signal) =>
  listPage<ProjectPreset>(`${BASE}/presets`, page, signal);

export const getProjectPreset = (id: string, signal?: Signal) =>
  http.get<ProjectPreset>(`${BASE}/presets/${enc(id)}`, signal);

export const createProjectPreset = (input: ProjectPresetInput) =>
  http.post<ProjectPreset>(`${BASE}/presets`, input);

/** `version`: the one read, refused (409) when the preset changed since. */
export const updateProjectPreset = (id: string, input: ProjectPresetInput & { version?: number }) =>
  http.put<ProjectPreset>(`${BASE}/presets/${enc(id)}`, input);

export const deleteProjectPreset = (id: string) => http.delete(`${BASE}/presets/${enc(id)}`);

/** CRUD helpers of a project sub-collection (`needs`, `products`, `costs/entries`). */
function subResource<T, I>(path: string) {
  const base = (id: string) => `${BASE}/${enc(id)}/${path}`;
  return {
    list: (id: string, filters: Record<string, QueryValue> & PageParams = {}, signal?: Signal) =>
      listPage<T>(base(id), filters, signal),
    create: (id: string, input: I) => http.post<T>(base(id), input),
    update: (id: string, sub: string, input: I) => http.patch<T>(`${base(id)}/${enc(sub)}`, input),
    remove: (id: string, sub: string) => http.delete(`${base(id)}/${enc(sub)}`),
  };
}

export const needsApi = subResource<Need, NeedInput>('needs');
export const productsApi = subResource<Product, ProductInput>('products');
export const costEntriesApi = subResource<CostEntry, CostEntryInput>('costs/entries');

export const projectCosts = (id: string, signal?: Signal) =>
  http.get<ProjectCosts>(`${BASE}/${enc(id)}/costs`, signal);

/** ARN of a project (files owner, authz parent). */
export function projectArn(project: Pick<Project, 'id' | 'site_id'>): string {
  return `atl:projects:${project.site_id}:project/${project.id}`;
}

/** Grant pattern covering every resource of a project. */
export function projectGrantResource(project: Pick<Project, 'id' | 'site_id'>): string {
  return `${projectArn(project)}/*`;
}
