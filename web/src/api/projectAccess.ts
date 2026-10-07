import type {
  ApiKey,
  ApiKeyInput,
  Assignment,
  CreatedApiKey,
  Grant,
  Role,
  RoleInput,
  RolePatch,
  Subject,
} from './authzTypes';
import { pageQuery, request } from './client';
import type { Page, PageParams } from './types';

const enc = encodeURIComponent;
type Signal = AbortSignal | undefined;

/** Project of the authz project endpoints (the site lets site-level grants apply). */
export interface ProjectRef {
  id: string;
  site_id: string;
}

const base = (p: ProjectRef) => `/v1/authz/projects/${enc(p.id)}`;
const site = (p: ProjectRef) => ({ site: p.site_id });

export function listProjectRoles(p: ProjectRef, page: PageParams = {}, signal?: Signal) {
  return request<Page<Role>>(`${base(p)}/roles`, {
    query: { ...site(p), ...pageQuery(page) },
    signal,
  });
}

export function createProjectRole(p: ProjectRef, input: RoleInput): Promise<Role> {
  return request(`${base(p)}/roles`, { method: 'POST', query: site(p), body: input });
}

export function updateProjectRole(p: ProjectRef, role: string, patch: RolePatch): Promise<Role> {
  return request(`${base(p)}/roles/${enc(role)}`, {
    method: 'PATCH',
    query: site(p),
    body: patch,
  });
}

export function deleteProjectRole(p: ProjectRef, role: string): Promise<void> {
  return request(`${base(p)}/roles/${enc(role)}`, { method: 'DELETE', query: site(p) });
}

export function replaceProjectRoleGrants(p: ProjectRef, role: string, grants: Grant[]) {
  return request<Role>(`${base(p)}/roles/${enc(role)}/grants`, {
    method: 'PUT',
    query: site(p),
    body: { grants },
  });
}

export function listProjectRoleAssignments(
  p: ProjectRef,
  role: string,
  page: PageParams = {},
  signal?: Signal,
) {
  return request<Page<Assignment>>(`${base(p)}/roles/${enc(role)}/assignments`, {
    query: { ...site(p), ...pageQuery(page) },
    signal,
  });
}

export function assignProjectRole(p: ProjectRef, role: string, subjects: Subject[]) {
  return request<{ items: Assignment[] }>(`${base(p)}/roles/${enc(role)}/assignments`, {
    method: 'POST',
    query: site(p),
    body: { subjects },
  });
}

export function unassignProjectRole(p: ProjectRef, role: string, subjects: Subject[]) {
  return request<{ removed: number }>(`${base(p)}/roles/${enc(role)}/assignments/remove`, {
    method: 'POST',
    query: site(p),
    body: { subjects },
  });
}

export function listProjectApiKeys(p: ProjectRef, page: PageParams = {}, signal?: Signal) {
  return request<Page<ApiKey>>(`${base(p)}/api-keys`, {
    query: { ...site(p), ...pageQuery(page) },
    signal,
  });
}

export function createProjectApiKey(p: ProjectRef, input: ApiKeyInput): Promise<CreatedApiKey> {
  return request(`${base(p)}/api-keys`, { method: 'POST', query: site(p), body: input });
}

export function rotateProjectApiKey(p: ProjectRef, key: string): Promise<CreatedApiKey> {
  return request(`${base(p)}/api-keys/${enc(key)}/rotate`, { method: 'POST', query: site(p) });
}

export function revokeProjectApiKey(p: ProjectRef, key: string): Promise<void> {
  return request(`${base(p)}/api-keys/${enc(key)}`, { method: 'DELETE', query: site(p) });
}
