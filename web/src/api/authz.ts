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
import { enc, http, listPage, type Signal } from './client';
import type { PageParams, Site } from './types';

const BASE = '/v1/authz';

/** Loads the whole permission catalogue (follows every cursor). */
export async function listAllPermissions(signal?: Signal): Promise<CatalogPermission[]> {
  const out: CatalogPermission[] = [];
  let cursor: string | undefined;
  do {
    const filters = { limit: 200, cursor };
    const page = await listPage<CatalogPermission>(`${BASE}/permissions`, filters, signal);
    out.push(...page.items);
    cursor = page.next_cursor;
  } while (cursor);
  return out;
}

export const listRoles = (page: PageParams = {}, signal?: Signal) =>
  listPage<Role>(`${BASE}/roles`, { scope: 'global', ...page }, signal);

/**
 * Role names for pickers, readable by any member: global roles, or the roles of a
 * project the caller can read.
 */
export const listDirectoryRoles = (
  { projectId, ...page }: { projectId?: string } & PageParams = {},
  signal?: Signal,
) =>
  listPage<RoleEntry>(
    `${BASE}/directory/roles`,
    { scope: projectId ? 'project' : 'global', project_id: projectId, ...page },
    signal,
  );

export const getRole = (id: string, signal?: Signal) =>
  http.get<Role>(`${BASE}/roles/${enc(id)}`, signal);

export const createRole = (input: RoleInput) => http.post<Role>(`${BASE}/roles`, input);

export const updateRole = (id: string, patch: RolePatch) =>
  http.patch<Role>(`${BASE}/roles/${enc(id)}`, patch);

export const deleteRole = (id: string) => http.delete(`${BASE}/roles/${enc(id)}`);

export const replaceRoleGrants = (id: string, grants: Grant[]) =>
  http.put<Role>(`${BASE}/roles/${enc(id)}/grants`, { grants });

export const listRoleAssignments = (id: string, page: PageParams, signal?: Signal) =>
  listPage<Assignment>(`${BASE}/roles/${enc(id)}/assignments`, page, signal);

export const assignRole = (id: string, subjects: Subject[]) =>
  http.post<{ items: Assignment[] }>(`${BASE}/roles/${enc(id)}/assignments`, { subjects });

export const unassignRole = (id: string, subjects: Subject[]) =>
  http.post<{ removed: number }>(`${BASE}/roles/${enc(id)}/assignments/remove`, { subjects });

export const listMyApiKeys = (page: PageParams, signal?: Signal) =>
  listPage<ApiKey>(`${BASE}/me/api-keys`, page, signal);

export const createMyApiKey = (input: ApiKeyInput) =>
  http.post<CreatedApiKey>(`${BASE}/me/api-keys`, input);

export const rotateMyApiKey = (id: string) =>
  http.post<CreatedApiKey>(`${BASE}/me/api-keys/${enc(id)}/rotate`);

export const revokeMyApiKey = (id: string) => http.delete(`${BASE}/me/api-keys/${enc(id)}`);

export const listApiKeys = (
  filters: { owner_kind?: string; owner_id?: string } & PageParams,
  signal?: Signal,
) => listPage<ApiKey>(`${BASE}/api-keys`, filters, signal);

export const revokeApiKey = (id: string) => http.delete(`${BASE}/api-keys/${enc(id)}`);

export const listMyMfaFactors = (page: PageParams, signal?: Signal) =>
  listPage<MfaFactor>(`${BASE}/me/mfa`, page, signal);

/** Starts a TOTP enrolment; the factor counts once a code confirms it. */
export const enrolTotp = (name: string) =>
  http.post<TotpEnrolment>(`${BASE}/me/mfa/totp`, { name });

export const confirmTotp = (id: string, code: string) =>
  http.post<MfaFactor>(`${BASE}/me/mfa/totp/${enc(id)}/confirm`, { code });

export const beginPasskey = (name: string) =>
  http.post<PasskeyRegistration>(`${BASE}/me/mfa/webauthn/begin`, { name });

export const finishPasskey = (challengeId: string, credential: RegistrationResponseJSON) =>
  http.post<MfaFactor>(`${BASE}/me/mfa/webauthn/finish`, { challenge_id: challengeId, credential });

export const deleteMyMfaFactor = (id: string) => http.delete(`${BASE}/me/mfa/${enc(id)}`);

export const listMyLogins = (page: PageParams, signal?: Signal) =>
  listPage<Login>(`${BASE}/me/logins`, page, signal);

export const getOrganization = (signal?: Signal) =>
  http.get<Organization>(`${BASE}/settings/organization`, signal);

export const putOrganization = (org: Organization) =>
  http.put<Organization>(`${BASE}/settings/organization`, org);

export const listSites = (page: PageParams = {}, signal?: Signal) =>
  listPage<Site>(`${BASE}/settings/sites`, page, signal);

export const putSite = (site: Site) =>
  http.put<Site>(`${BASE}/settings/sites/${enc(site.id)}`, {
    name: site.name,
    address: site.address,
  });

export const deleteSite = (id: string) => http.delete(`${BASE}/settings/sites/${enc(id)}`);
