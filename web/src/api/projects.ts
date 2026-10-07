import { pageQuery, type QueryValue, request } from './client';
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
  ProjectStatus,
} from './projectTypes';
import type { Page, PageParams } from './types';

const BASE = '/v1/projects';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

export function listProjects(filters: ProjectFilters & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<Project>>(BASE, {
    query: { ...rest, mine: rest.mine || undefined, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

/** A project with the caller's capabilities on it. */
export function getProject(id: string, signal?: Signal): Promise<Project> {
  return request(`${BASE}/${enc(id)}`, { signal });
}

export function createProject(input: ProjectInput): Promise<Project> {
  return request(BASE, { method: 'POST', body: input });
}

export function updateProject(id: string, patch: ProjectPatch): Promise<Project> {
  return request(`${BASE}/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteProject(id: string): Promise<void> {
  return request(`${BASE}/${enc(id)}`, { method: 'DELETE' });
}

export function changeProjectStatus(id: string, status: ProjectStatus): Promise<Project> {
  return request(`${BASE}/${enc(id)}/status`, { method: 'POST', body: { status } });
}

/** Retries the creation of the default project roles (idempotent). */
export function provisionProject(id: string): Promise<Project> {
  return request(`${BASE}/${enc(id)}/provision`, { method: 'POST' });
}

/** CRUD helpers of a project sub-collection (`needs`, `products`, `costs/entries`). */
function subResource<T, I>(path: string) {
  const base = (id: string) => `${BASE}/${enc(id)}/${path}`;
  return {
    list: (id: string, filters: Record<string, QueryValue> & PageParams = {}, signal?: Signal) => {
      const { limit, cursor, ...rest } = filters;
      return request<Page<T>>(base(id), {
        query: { ...rest, ...pageQuery({ limit, cursor }) },
        signal,
      });
    },
    create: (id: string, input: I) => request<T>(base(id), { method: 'POST', body: input }),
    update: (id: string, sub: string, input: I) =>
      request<T>(`${base(id)}/${enc(sub)}`, { method: 'PATCH', body: input }),
    remove: (id: string, sub: string) =>
      request<void>(`${base(id)}/${enc(sub)}`, { method: 'DELETE' }),
  };
}

export const needsApi = subResource<Need, NeedInput>('needs');
export const productsApi = subResource<Product, ProductInput>('products');
export const costEntriesApi = subResource<CostEntry, CostEntryInput>('costs/entries');

export function projectCosts(id: string, signal?: Signal): Promise<ProjectCosts> {
  return request(`${BASE}/${enc(id)}/costs`, { signal });
}

/** ARN of a project (files owner, authz parent). */
export function projectArn(project: Pick<Project, 'id' | 'site_id'>): string {
  return `atl:projects:${project.site_id}:project/${project.id}`;
}

/** Grant pattern covering every resource of a project. */
export function projectGrantResource(project: Pick<Project, 'id' | 'site_id'>): string {
  return `${projectArn(project)}/*`;
}
