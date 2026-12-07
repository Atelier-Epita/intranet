import type {
  ApiKey,
  ApiKeyInput,
  Assignment,
  CatalogPermission,
  CreatedApiKey,
  Grant,
  Login,
  MfaFactor,
  Organization,
  PasskeyRegistration,
  Role,
  RoleEntry,
  RoleInput,
  RolePatch,
  Subject,
  TotpEnrolment,
} from './authzTypes';
import { pageQuery, request } from './client';
import type { Page, PageParams, Site } from './types';

const BASE = '/v1/authz';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

/** Loads the whole permission catalogue (follows every cursor). */
export async function listAllPermissions(signal?: Signal): Promise<CatalogPermission[]> {
  const out: CatalogPermission[] = [];
  let cursor: string | undefined;
  do {
    const page: Page<CatalogPermission> = await request(`${BASE}/permissions`, {
      query: pageQuery({ limit: 200, cursor }),
      signal,
    });
    out.push(...page.items);
    cursor = page.next_cursor;
  } while (cursor);
  return out;
}

export function listRoles(page: PageParams = {}, signal?: Signal) {
  return request<Page<Role>>(`${BASE}/roles`, {
    query: { scope: 'global', ...pageQuery(page) },
    signal,
  });
}

/**
 * Role names for pickers, readable by any member: global roles, or the roles of a
 * project the caller can read.
 */
export function listDirectoryRoles(
  filter: { projectId?: string } & PageParams = {},
  signal?: Signal,
): Promise<Page<RoleEntry>> {
  const { projectId, ...page } = filter;
  return request(`${BASE}/directory/roles`, {
    query: projectId
      ? { scope: 'project', project_id: projectId, ...pageQuery(page) }
      : { scope: 'global', ...pageQuery(page) },
    signal,
  });
}

export function getRole(id: string, signal?: Signal): Promise<Role> {
  return request(`${BASE}/roles/${enc(id)}`, { signal });
}

export function createRole(input: RoleInput): Promise<Role> {
  return request(`${BASE}/roles`, { method: 'POST', body: input });
}

export function updateRole(id: string, patch: RolePatch): Promise<Role> {
  return request(`${BASE}/roles/${enc(id)}`, { method: 'PATCH', body: patch });
}

export function deleteRole(id: string): Promise<void> {
  return request(`${BASE}/roles/${enc(id)}`, { method: 'DELETE' });
}

export function replaceRoleGrants(id: string, grants: Grant[]): Promise<Role> {
  return request(`${BASE}/roles/${enc(id)}/grants`, { method: 'PUT', body: { grants } });
}

export function listRoleAssignments(id: string, page: PageParams, signal?: Signal) {
  return request<Page<Assignment>>(`${BASE}/roles/${enc(id)}/assignments`, {
    query: pageQuery(page),
    signal,
  });
}

export function assignRole(id: string, subjects: Subject[]) {
  return request<{ items: Assignment[] }>(`${BASE}/roles/${enc(id)}/assignments`, {
    method: 'POST',
    body: { subjects },
  });
}

export function unassignRole(id: string, subjects: Subject[]) {
  return request<{ removed: number }>(`${BASE}/roles/${enc(id)}/assignments/remove`, {
    method: 'POST',
    body: { subjects },
  });
}

export function listMyApiKeys(page: PageParams, signal?: Signal) {
  return request<Page<ApiKey>>(`${BASE}/me/api-keys`, { query: pageQuery(page), signal });
}

export function createMyApiKey(input: ApiKeyInput): Promise<CreatedApiKey> {
  return request(`${BASE}/me/api-keys`, { method: 'POST', body: input });
}

export function rotateMyApiKey(id: string): Promise<CreatedApiKey> {
  return request(`${BASE}/me/api-keys/${enc(id)}/rotate`, { method: 'POST' });
}

export function revokeMyApiKey(id: string): Promise<void> {
  return request(`${BASE}/me/api-keys/${enc(id)}`, { method: 'DELETE' });
}

export function listApiKeys(
  filters: { owner_kind?: string; owner_id?: string } & PageParams,
  signal?: Signal,
) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<ApiKey>>(`${BASE}/api-keys`, {
    query: { ...rest, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function revokeApiKey(id: string): Promise<void> {
  return request(`${BASE}/api-keys/${enc(id)}`, { method: 'DELETE' });
}

export function listMyMfaFactors(page: PageParams, signal?: Signal) {
  return request<Page<MfaFactor>>(`${BASE}/me/mfa`, { query: pageQuery(page), signal });
}

/** Starts a TOTP enrolment; the factor counts once a code confirms it. */
export function enrolTotp(name: string): Promise<TotpEnrolment> {
  return request(`${BASE}/me/mfa/totp`, { method: 'POST', body: { name } });
}

export function confirmTotp(id: string, code: string): Promise<MfaFactor> {
  return request(`${BASE}/me/mfa/totp/${enc(id)}/confirm`, { method: 'POST', body: { code } });
}

export function beginPasskey(name: string): Promise<PasskeyRegistration> {
  return request(`${BASE}/me/mfa/webauthn/begin`, { method: 'POST', body: { name } });
}

export function finishPasskey(
  challengeId: string,
  credential: RegistrationResponseJSON,
): Promise<MfaFactor> {
  return request(`${BASE}/me/mfa/webauthn/finish`, {
    method: 'POST',
    body: { challenge_id: challengeId, credential },
  });
}

export function deleteMyMfaFactor(id: string): Promise<void> {
  return request(`${BASE}/me/mfa/${enc(id)}`, { method: 'DELETE' });
}

export function listMyLogins(page: PageParams, signal?: Signal) {
  return request<Page<Login>>(`${BASE}/me/logins`, { query: pageQuery(page), signal });
}

export function getOrganization(signal?: Signal): Promise<Organization> {
  return request(`${BASE}/settings/organization`, { signal });
}

export function putOrganization(org: Organization): Promise<Organization> {
  return request(`${BASE}/settings/organization`, { method: 'PUT', body: org });
}

export function listSites(page: PageParams = {}, signal?: Signal) {
  return request<Page<Site>>(`${BASE}/settings/sites`, { query: pageQuery(page), signal });
}

export function putSite(site: Site): Promise<Site> {
  return request(`${BASE}/settings/sites/${enc(site.id)}`, {
    method: 'PUT',
    body: { name: site.name, address: site.address },
  });
}

export function deleteSite(id: string): Promise<void> {
  return request(`${BASE}/settings/sites/${enc(id)}`, { method: 'DELETE' });
}
