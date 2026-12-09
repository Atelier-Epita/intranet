import {
  Calendar,
  CurrencyEuro,
  Folder,
  HomeLine,
  Package,
  Printer,
  Settings01,
  ShoppingBag01,
  SwitchHorizontal01,
  Users01,
} from '@untitledui/icons';
import type { FC, SVGProps } from 'react';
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
  | 'sales'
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
  { key: 'events', to: '/app/events', permission: Permissions.eventsRead },
  {
    key: 'projects',
    to: '/app/projects',
    anyOf: [Permissions.projectsRead, Permissions.projectsCreate],
  },
  { key: 'inventory', to: '/app/inventory', permission: Permissions.inventoryRead },
  {
    key: 'borrowing',
    to: '/app/borrowing',
    anyOf: [Permissions.borrowingRead, Permissions.borrowingCreate, Permissions.borrowingApprove],
  },
  { key: 'members', to: '/app/members', permission: Permissions.membersRead },
  { key: 'finance', to: '/app/finance', anyOf: FINANCE_PERMISSIONS },
  {
    key: 'sales',
    to: '/app/sales',
    anyOf: [
      Permissions.salesProductRead,
      Permissions.salesOrderRead,
      Permissions.salesPromotionRead,
    ],
  },
  { key: 'devices', to: '/app/devices', permission: Permissions.devicesRead },
  { key: 'admin', to: '/app/admin', anyOf: ADMIN_PERMISSIONS },
];

/** Icon of each module in the side navigation. */
export const NAV_ICONS: Record<ModuleKey, FC<SVGProps<SVGSVGElement>>> = {
  dashboard: HomeLine,
  events: Calendar,
  projects: Folder,
  inventory: Package,
  borrowing: SwitchHorizontal01,
  members: Users01,
  finance: CurrencyEuro,
  sales: ShoppingBag01,
  devices: Printer,
  admin: Settings01,
};

/** Returns the navigation entries visible with the given `can` helper. */
export function visibleNavItems(can: (permission?: string) => boolean): NavItem[] {
  return NAV_ITEMS.filter(
    (item) => can(item.permission) && (!item.anyOf || item.anyOf.some((p) => can(p))),
  );
}
