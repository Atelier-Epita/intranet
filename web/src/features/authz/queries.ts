import { useQuery } from '@tanstack/react-query';
import { listAllPermissions } from '../../api/authz';
import type { CatalogPermission } from '../../api/authzTypes';
import { permissionParts } from '../../lib/arn';

export const authzKeys = {
  permissions: ['authz', 'permissions'] as const,
  roles: ['authz', 'roles'] as const,
  role: (id: string) => ['authz', 'roles', id] as const,
  roleAssignments: (id: string) => ['authz', 'roles', id, 'assignments'] as const,
  myKeys: ['authz', 'me', 'api-keys'] as const,
  allKeys: ['authz', 'api-keys'] as const,
  myLogins: ['authz', 'me', 'logins'] as const,
  myMfa: ['authz', 'me', 'mfa'] as const,
  organization: ['settings', 'organization'] as const,
};

/** The permission catalogue (cached for the session). */
export function usePermissionCatalogue() {
  return useQuery({
    queryKey: authzKeys.permissions,
    queryFn: ({ signal }) => listAllPermissions(signal),
    staleTime: Number.POSITIVE_INFINITY,
  });
}

/** Groups permissions by service, keeping the catalogue order. */
export function groupByService(perms: CatalogPermission[]): [string, CatalogPermission[]][] {
  const groups = new Map<string, CatalogPermission[]>();
  for (const p of perms) {
    const { service } = permissionParts(p.name);
    groups.set(service, [...(groups.get(service) ?? []), p]);
  }
  return [...groups.entries()];
}
