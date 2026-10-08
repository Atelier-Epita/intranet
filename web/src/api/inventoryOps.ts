import { pageQuery, request } from './client';
import { INVENTORY_BASE as BASE } from './inventory';
import type {
  Issue,
  IssueInput,
  IssueStatus,
  Location,
  LocationDetail,
  LocationInput,
  LocationType,
  LocationTypeInput,
  Plan,
  PlanInput,
  Task,
} from './inventoryTypes';
import type { Page, PageParams } from './types';

const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

export interface LocationQuery extends PageParams {
  site?: string;
  /** Children of this node; `root` for root nodes. */
  parent?: string;
  /** Whole subtree of this node. */
  under?: string;
  q?: string;
}

export function listLocations(query: LocationQuery, signal?: Signal): Promise<Page<Location>> {
  const { limit, cursor, ...rest } = query;
  return request(`${BASE}/locations`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getLocation(id: string, signal?: Signal): Promise<LocationDetail> {
  return request(`${BASE}/locations/${enc(id)}`, { signal });
}

export function createLocation(input: LocationInput): Promise<Location> {
  return request(`${BASE}/locations`, { method: 'POST', body: input });
}

export function updateLocation(
  id: string,
  patch: Partial<Pick<Location, 'name' | 'type' | 'description'>>,
): Promise<Location> {
  return request(`${BASE}/locations/${enc(id)}`, { method: 'PATCH', body: patch });
}

/** Deletes an empty node (409 `location_not_empty` otherwise). */
export function deleteLocation(id: string): Promise<void> {
  return request(`${BASE}/locations/${enc(id)}`, { method: 'DELETE' });
}

/** Re-parents a node with its subtree; an empty parent moves it to the root. */
export function moveLocation(id: string, parentId: string): Promise<Location> {
  return request(`${BASE}/locations/${enc(id)}/move`, {
    method: 'POST',
    body: { parent_id: parentId },
  });
}

export function listLocationTypes(site: string, signal?: Signal): Promise<Page<LocationType>> {
  return request(`${BASE}/sites/${enc(site)}/location-types`, { signal });
}

export function createLocationType(site: string, input: LocationTypeInput): Promise<LocationType> {
  return request(`${BASE}/sites/${enc(site)}/location-types`, { method: 'POST', body: input });
}

export function updateLocationType(id: string, input: LocationTypeInput): Promise<LocationType> {
  return request(`${BASE}/location-types/${enc(id)}`, { method: 'PATCH', body: input });
}

export function deleteLocationType(id: string): Promise<void> {
  return request(`${BASE}/location-types/${enc(id)}`, { method: 'DELETE' });
}

export interface MaintenanceQuery extends PageParams {
  site?: string;
  item?: string;
  assignee?: string;
}

export function listPlans(query: MaintenanceQuery, signal?: Signal): Promise<Page<Plan>> {
  const { limit, cursor, ...rest } = query;
  return request(`${BASE}/maintenance/plans`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function createPlan(input: PlanInput): Promise<Plan> {
  return request(`${BASE}/maintenance/plans`, { method: 'POST', body: input });
}

export function updatePlan(
  id: string,
  patch: Partial<Omit<PlanInput, 'item_id' | 'start_at'>> & { active?: boolean },
): Promise<Plan> {
  return request(`${BASE}/maintenance/plans/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deletePlan(id: string): Promise<void> {
  return request(`${BASE}/maintenance/plans/${enc(id)}`, { method: 'DELETE' });
}

export function listTasks(query: MaintenanceQuery, signal?: Signal): Promise<Page<Task>> {
  const { limit, cursor, ...rest } = query;
  return request(`${BASE}/maintenance/tasks`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function completeTask(id: string, notes?: string): Promise<Plan> {
  return request(`${BASE}/maintenance/tasks/${enc(id)}/complete`, {
    method: 'POST',
    body: { notes: notes || undefined },
  });
}

export interface IssueQuery extends PageParams {
  site?: string;
  item?: string;
  status?: IssueStatus;
  project?: string;
}

export function listIssues(query: IssueQuery, signal?: Signal): Promise<Page<Issue>> {
  const { limit, cursor, ...rest } = query;
  return request(`${BASE}/issues`, { query: { ...rest, ...pageQuery({ limit, cursor }) }, signal });
}

export function reportIssue(input: IssueInput): Promise<Issue> {
  return request(`${BASE}/issues`, { method: 'POST', body: input });
}

export function updateIssue(
  id: string,
  patch: Partial<Pick<Issue, 'title' | 'description' | 'photos' | 'assignee_id'>>,
): Promise<Issue> {
  return request(`${BASE}/issues/${enc(id)}`, { method: 'PATCH', body: patch });
}

/** Moves an issue through open → in_progress → resolved. */
export function setIssueStatus(id: string, status: IssueStatus, resolution?: string) {
  return request<Issue>(`${BASE}/issues/${enc(id)}/status`, {
    method: 'PUT',
    body: { status, resolution: resolution || undefined },
  });
}
