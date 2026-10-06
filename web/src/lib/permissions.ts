/** Permission names used by the frontend (mirror of `pkg/catalog/permissions.go`). */
export const Permissions = {
  eventsRead: 'events.event.read',
  projectsRead: 'projects.project.read',
  inventoryRead: 'inventory.item.read',
  borrowingRead: 'borrowing.sheet.read',
  membersRead: 'members.member.read',
  membersCreate: 'members.member.create',
  membersUpdate: 'members.member.update',
  membersDelete: 'members.member.delete',
  membersReadPrivate: 'members.member.read_private',
  membersExport: 'members.member.export',
  membersForceDelete: 'members.member.force_delete',
  statusesManage: 'members.status.manage',
  trainingsManage: 'members.training.manage',
  trainingsValidate: 'members.training.validate',
  financeRead: 'finance.invoice.read',
  devicesRead: 'devices.device.read',
  rolesRead: 'authz.role.read',
  rolesCreate: 'authz.role.create',
  rolesUpdate: 'authz.role.update',
  rolesDelete: 'authz.role.delete',
  rolesAssign: 'authz.role.assign',
  apiKeysRead: 'authz.apikey.read',
  apiKeysRevoke: 'authz.apikey.revoke',
  loginsRead: 'authz.login.read',
  auditRead: 'audit.record.read',
  organizationUpdate: 'settings.organization.update',
  sitesManage: 'settings.site.manage',
} as const;

export type Permission = (typeof Permissions)[keyof typeof Permissions];

/** Deny-by-default permission check against the permissions returned by `/v1/auth/me`. */
export function can(
  granted: readonly string[] | undefined | null,
  permission: string | undefined,
): boolean {
  if (!permission) return true;
  return granted?.includes(permission) ?? false;
}

/** Returns a `can(permission)` helper bound to a permission list. */
export function createCan(granted: readonly string[] | undefined | null) {
  const set = new Set(granted ?? []);
  return (permission?: string): boolean => !permission || set.has(permission);
}

/** True when `check` allows at least one of `permissions`. */
export function canAny(check: (p?: string) => boolean, permissions: readonly string[]): boolean {
  return permissions.some((p) => check(p));
}
