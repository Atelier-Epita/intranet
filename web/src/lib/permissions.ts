/** Permission names used by the frontend (mirror of the backend catalogue). */
export const Permissions = {
  eventsRead: 'events.event.read',
  projectsRead: 'projects.project.read',
  inventoryRead: 'inventory.item.read',
  borrowingRead: 'borrowing.sheet.read',
  membersRead: 'members.member.read',
  financeRead: 'finance.invoice.read',
  devicesRead: 'devices.device.read',
  rolesRead: 'authz.role.read',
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
