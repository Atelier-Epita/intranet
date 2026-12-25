/** Hierarchy level a grant applies to. */
export type GrantLevel = 'organization' | 'site' | 'resource';

export interface GrantScope {
  level: GrantLevel;
  site?: string;
  id?: string;
}

const SEGMENT = /^[a-z0-9][a-z0-9_-]{0,63}$/;
/** Server rule: 1 to 128 characters without `:`, `/`, `*` or spaces. */
const ID = /^[^:/*\s]{1,128}$/;

/** Splits `<service>.<resource>.<action>` into its parts. */
export function permissionParts(name: string): {
  service: string;
  resource: string;
  action: string;
} {
  const [service = '', resource = '', action = ''] = name.split('.');
  return { service, resource, action };
}

/** Whether a permission name is a wildcard (`*`, `<service>.*` or `<service>.<resource>.*`). */
export function isWildcard(name: string): boolean {
  return name === '*' || name.endsWith('.*');
}

/** Whether a granted name, a permission or a wildcard, gives the permission `name`. */
export function covers(granted: string, name: string): boolean {
  return granted === name || (isWildcard(granted) && name.startsWith(granted.slice(0, -1)));
}

/**
 * Builds the ARN pattern of a grant: organisation `atl:<svc>:*:<type>/*`,
 * site `atl:<svc>:<site>:<type>/*` or a single resource `atl:<svc>:<site|*>:<type>/<id>`.
 * `*` and `<svc>.*` cover several types: `atl:<svc|*>:<site|*>:<any>`, never a single resource.
 */
export function grantResource(permission: string, scope: GrantScope): string {
  const { service, resource } = permissionParts(permission);
  const site = scope.level === 'organization' ? '*' : scope.site || '*';
  if (permission === '*' || resource === '*') return `atl:${service}:${site}:*/*`;
  const id = scope.level === 'resource' ? scope.id : '*';
  return `atl:${service}:${site}:${resource}/${id}`;
}

/** Parses a grant resource back into a scope (falls back to `resource` for unusual patterns). */
export function parseGrantResource(resource: string): GrantScope {
  const match = /^atl:[^:]+:([^:]+):[^/]+\/(.+)$/.exec(resource);
  if (!match) return { level: 'resource', id: resource };
  const [, site = '*', id = ''] = match;
  if (id === '*') return site === '*' ? { level: 'organization' } : { level: 'site', site };
  return { level: 'resource', site: site === '*' ? undefined : site, id };
}

/** Client-side validation mirroring the server rules; returns an error code or undefined. */
export function validateScope(scope: GrantScope): string | undefined {
  if (scope.level === 'site' && !SEGMENT.test(scope.site ?? '')) return 'site';
  if (scope.level === 'resource') {
    if (scope.site && !SEGMENT.test(scope.site)) return 'site';
    if (!ID.test(scope.id ?? '')) return 'invalid_pattern';
  }
  return undefined;
}
