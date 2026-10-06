import { type Permission, Permissions } from '../../lib/permissions';

export interface AdminSection {
  key:
    | 'roles'
    | 'assignments'
    | 'apiKeys'
    | 'organization'
    | 'statuses'
    | 'trainingTypes'
    | 'audit';
  to: string;
  /** The section is visible when the user holds at least one of these permissions. */
  anyOf: Permission[];
}

export const ADMIN_SECTIONS: readonly AdminSection[] = [
  { key: 'roles', to: '/app/administration/roles', anyOf: [Permissions.rolesRead] },
  { key: 'assignments', to: '/app/administration/affectations', anyOf: [Permissions.rolesRead] },
  { key: 'apiKeys', to: '/app/administration/cles-api', anyOf: [Permissions.apiKeysRead] },
  {
    key: 'organization',
    to: '/app/administration/organisation',
    anyOf: [Permissions.organizationUpdate, Permissions.sitesManage],
  },
  { key: 'statuses', to: '/app/administration/statuts', anyOf: [Permissions.statusesManage] },
  {
    key: 'trainingTypes',
    to: '/app/administration/formations',
    anyOf: [Permissions.trainingsManage],
  },
  { key: 'audit', to: '/app/administration/journal', anyOf: [Permissions.auditRead] },
];

/** Every permission giving access to at least one administration section. */
export const ADMIN_PERMISSIONS: Permission[] = [...new Set(ADMIN_SECTIONS.flatMap((s) => s.anyOf))];

export function visibleSections(can: (p?: string) => boolean): AdminSection[] {
  return ADMIN_SECTIONS.filter((s) => s.anyOf.some((p) => can(p)));
}
