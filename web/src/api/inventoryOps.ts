import { download, enc, http, listPage, type Signal } from './client';
import { INVENTORY_BASE as BASE } from './inventory';
import type {
  Issue,
  IssueInput,
  IssueStatus,
  LabelTemplateID,
  Location,
  LocationDetail,
  LocationInput,
  LocationType,
  LocationTypeInput,
  Plan,
  PlanInput,
  PrintJob,
} from './inventoryTypes';
import type { Page, PageParams } from './types';

export interface LocationQuery extends PageParams {
  site?: string;
  /** Children of this node; `root` for root nodes. */
  parent?: string;
  /** Whole subtree of this node. */
  under?: string;
  q?: string;
}

export const listLocations = (query: LocationQuery, signal?: Signal) =>
  listPage<Location>(`${BASE}/locations`, query, signal);

export const getLocation = (id: string, signal?: Signal) =>
  http.get<LocationDetail>(`${BASE}/locations/${enc(id)}`, signal);

/** Location of a label short code (QR scans). */
export const getLocationByCode = (code: string, signal?: Signal) =>
  http.get<LocationDetail>(`${BASE}/locations/by-code/${enc(code)}`, signal);

/** Printable SVG label of a location, fetched with the session. */
export const locationLabel = (id: string, template?: LabelTemplateID, signal?: Signal) =>
  download(
    `${BASE}/locations/${enc(id)}/label.svg`,
    template ? `label-${template}.svg` : 'label.svg',
    { query: { template }, signal },
  );

export const printLocationLabel = (id: string, copies: number, template?: LabelTemplateID) =>
  http.post<PrintJob>(`${BASE}/locations/${enc(id)}/print-label`, { copies, template });

export const createLocation = (input: LocationInput) =>
  http.post<Location>(`${BASE}/locations`, input);

export const updateLocation = (
  id: string,
  patch: Partial<Pick<Location, 'name' | 'type' | 'description'>>,
) => http.patch<Location>(`${BASE}/locations/${enc(id)}`, patch);

/** Deletes an empty node (409 `location_not_empty` otherwise). */
export const deleteLocation = (id: string) => http.delete(`${BASE}/locations/${enc(id)}`);

/** Re-parents a node with its subtree; an empty parent moves it to the root. */
export const moveLocation = (id: string, parentId: string) =>
  http.post<Location>(`${BASE}/locations/${enc(id)}/move`, { parent_id: parentId });

export const listLocationTypes = (site: string, signal?: Signal) =>
  http.get<Page<LocationType>>(`${BASE}/sites/${enc(site)}/location-types`, signal);

export const createLocationType = (site: string, input: LocationTypeInput) =>
  http.post<LocationType>(`${BASE}/sites/${enc(site)}/location-types`, input);

export const updateLocationType = (id: string, input: LocationTypeInput) =>
  http.patch<LocationType>(`${BASE}/location-types/${enc(id)}`, input);

export const deleteLocationType = (id: string) => http.delete(`${BASE}/location-types/${enc(id)}`);

export interface MaintenanceQuery extends PageParams {
  site?: string;
  item?: string;
  assignee?: string;
}

export const listPlans = (query: MaintenanceQuery, signal?: Signal) =>
  listPage<Plan>(`${BASE}/maintenance/plans`, query, signal);

export const createPlan = (input: PlanInput) => http.post<Plan>(`${BASE}/maintenance/plans`, input);

export const updatePlan = (
  id: string,
  patch: Partial<Omit<PlanInput, 'item_id' | 'start_at'>> & { active?: boolean },
) => http.patch<Plan>(`${BASE}/maintenance/plans/${enc(id)}`, patch);

export const deletePlan = (id: string) => http.delete(`${BASE}/maintenance/plans/${enc(id)}`);

export const completeTask = (id: string, notes?: string) =>
  http.post<Plan>(`${BASE}/maintenance/tasks/${enc(id)}/complete`, { notes: notes || undefined });

export interface IssueQuery extends PageParams {
  site?: string;
  item?: string;
  status?: IssueStatus;
  project?: string;
}

export const listIssues = (query: IssueQuery, signal?: Signal) =>
  listPage<Issue>(`${BASE}/issues`, query, signal);

export const reportIssue = (input: IssueInput) => http.post<Issue>(`${BASE}/issues`, input);

export const updateIssue = (
  id: string,
  patch: Partial<Pick<Issue, 'title' | 'description' | 'photos' | 'assignee_id'>>,
) => http.patch<Issue>(`${BASE}/issues/${enc(id)}`, patch);

/** Moves an issue through open → in_progress → resolved. */
export const setIssueStatus = (id: string, status: IssueStatus, resolution?: string) =>
  http.put<Issue>(`${BASE}/issues/${enc(id)}/status`, {
    status,
    resolution: resolution || undefined,
  });
