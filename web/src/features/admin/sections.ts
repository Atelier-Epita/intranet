import { type Permission, Permissions } from '../../lib/permissions';

export interface AdminSection {
  key:
    | 'roles'
    | 'assignments'
    | 'apiKeys'
    | 'organization'
    | 'statuses'
    | 'trainingTypes'
    | 'documents'
    | 'audit'
    | 'notifications'
    | 'discord';
  to: string;
  /** The section is visible when the user holds at least one of these permissions. */
  anyOf: Permission[];
}

export const ADMIN_SECTIONS: readonly AdminSection[] = [
  { key: 'roles', to: '/app/admin/roles', anyOf: [Permissions.rolesRead] },
  { key: 'assignments', to: '/app/admin/assignments', anyOf: [Permissions.rolesRead] },
  { key: 'apiKeys', to: '/app/admin/api-keys', anyOf: [Permissions.apiKeysRead] },
  {
    key: 'organization',
    to: '/app/admin/organization',
    anyOf: [Permissions.organizationUpdate, Permissions.sitesManage],
  },
  { key: 'statuses', to: '/app/admin/statuses', anyOf: [Permissions.statusesManage] },
  {
    key: 'trainingTypes',
    to: '/app/admin/trainings',
    anyOf: [Permissions.trainingsManage],
  },
  { key: 'documents', to: '/app/admin/documents', anyOf: [Permissions.documentsManage] },
  { key: 'audit', to: '/app/admin/audit-log', anyOf: [Permissions.auditRead] },
  {
    key: 'notifications',
    to: '/app/admin/notifications',
    anyOf: [Permissions.webhookManage, Permissions.broadcastSend],
  },
  {
    key: 'discord',
    to: '/app/admin/discord',
    anyOf: [Permissions.discordGuildRead, Permissions.discordGuildAuthorize],
  },
];

/** Every permission giving access to at least one administration section. */
export const ADMIN_PERMISSIONS: Permission[] = [...new Set(ADMIN_SECTIONS.flatMap((s) => s.anyOf))];

export function visibleSections(can: (p?: string) => boolean): AdminSection[] {
  return ADMIN_SECTIONS.filter((s) => s.anyOf.some((p) => can(p)));
}
