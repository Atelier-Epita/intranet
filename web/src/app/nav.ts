import { ADMIN_PERMISSIONS } from '../features/admin/sections';
import { FINANCE_PERMISSIONS } from '../features/finance/access';
import { type Permission, Permissions } from '../lib/permissions';

export type ModuleKey =
  | 'dashboard'
  | 'events'
  | 'projects'
  | 'inventory'
  | 'borrowing'
  | 'members'
  | 'finance'
  | 'devices'
  | 'admin';

export interface NavItem {
  key: ModuleKey;
  to: string;
  permission?: Permission;
  /** Visible when the user holds any of these permissions. */
  anyOf?: readonly Permission[];
}

/** Side navigation entries; entries with a permission are hidden from users lacking it. */
export const NAV_ITEMS: readonly NavItem[] = [
  { key: 'dashboard', to: '/app' },
  { key: 'events', to: '/app/evenements', permission: Permissions.eventsRead },
  {
    key: 'projects',
    to: '/app/projets',
    anyOf: [Permissions.projectsRead, Permissions.projectsCreate],
  },
  { key: 'inventory', to: '/app/inventaire', permission: Permissions.inventoryRead },
  {
    key: 'borrowing',
    to: '/app/emprunts',
    anyOf: [Permissions.borrowingRead, Permissions.borrowingCreate, Permissions.borrowingApprove],
  },
  { key: 'members', to: '/app/membres', permission: Permissions.membersRead },
  { key: 'finance', to: '/app/finances', anyOf: FINANCE_PERMISSIONS },
  { key: 'devices', to: '/app/machines', permission: Permissions.devicesRead },
  { key: 'admin', to: '/app/administration', anyOf: ADMIN_PERMISSIONS },
];

/** Returns the navigation entries visible with the given `can` helper. */
export function visibleNavItems(can: (permission?: string) => boolean): NavItem[] {
  return NAV_ITEMS.filter(
    (item) => can(item.permission) && (!item.anyOf || item.anyOf.some((p) => can(p))),
  );
}
