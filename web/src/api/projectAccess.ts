import type {
  ApiKey,
  ApiKeyInput,
  Assignment,
  CreatedApiKey,
  Grant,
  Role,
  RoleInput,
  Subject,
} from './authzTypes';
import { enc, http, listPage, type Signal } from './client';
import type { PageParams } from './types';

/** Project of the authz project endpoints (the site lets site-level grants apply). */
export interface ProjectRef {
  id: string;
  site_id: string;
}

const base = (p: ProjectRef) => `/v1/authz/projects/${enc(p.id)}`;
const site = (p: ProjectRef) => ({ site: p.site_id });

export const listProjectRoles = (p: ProjectRef, page: PageParams = {}, signal?: Signal) =>
  listPage<Role>(`${base(p)}/roles`, { ...site(p), ...page }, signal);

export const createProjectRole = (p: ProjectRef, input: RoleInput) =>
  http.post<Role>(`${base(p)}/roles`, input, site(p));

export const deleteProjectRole = (p: ProjectRef, role: string) =>
  http.delete(`${base(p)}/roles/${enc(role)}`, site(p));

export const replaceProjectRoleGrants = (p: ProjectRef, role: string, grants: Grant[]) =>
  http.put<Role>(`${base(p)}/roles/${enc(role)}/grants`, { grants }, site(p));

export const listProjectRoleAssignments = (
  p: ProjectRef,
  role: string,
  page: PageParams = {},
  signal?: Signal,
) =>
  listPage<Assignment>(
    `${base(p)}/roles/${enc(role)}/assignments`,
    { ...site(p), ...page },
    signal,
  );

export const assignProjectRole = (p: ProjectRef, role: string, subjects: Subject[]) =>
  http.post<{ items: Assignment[] }>(
    `${base(p)}/roles/${enc(role)}/assignments`,
    { subjects },
    site(p),
  );

export const unassignProjectRole = (p: ProjectRef, role: string, subjects: Subject[]) =>
  http.post<{ removed: number }>(
    `${base(p)}/roles/${enc(role)}/assignments/remove`,
    { subjects },
    site(p),
  );

export const listProjectApiKeys = (p: ProjectRef, page: PageParams = {}, signal?: Signal) =>
  listPage<ApiKey>(`${base(p)}/api-keys`, { ...site(p), ...page }, signal);

export const createProjectApiKey = (p: ProjectRef, input: ApiKeyInput) =>
  http.post<CreatedApiKey>(`${base(p)}/api-keys`, input, site(p));

export const rotateProjectApiKey = (p: ProjectRef, key: string) =>
  http.post<CreatedApiKey>(`${base(p)}/api-keys/${enc(key)}/rotate`, undefined, site(p));

export const revokeProjectApiKey = (p: ProjectRef, key: string) =>
  http.delete(`${base(p)}/api-keys/${enc(key)}`, site(p));
